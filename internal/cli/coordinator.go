package cli

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/edengilbert/youber/internal/client"
	"github.com/edengilbert/youber/internal/downloader"
	"github.com/edengilbert/youber/internal/manifest"
	"github.com/edengilbert/youber/internal/muxer"
	"github.com/edengilbert/youber/internal/tui"
)

// Coordinator orchestrates the full YouTube live-stream download-and-mux pipeline.
type Coordinator struct {
	Player           client.InnertubeClient
	HTTPClient       *http.Client  // used for manifest fetching and sq=0 seeking
	PollInterval     time.Duration
	RetryInterval    time.Duration
	SkipDownload     bool   // skips actual HTTP segment downloads (for testing)
	SkipSeek         bool   // skips sq=0 historical seek (for testing / CI)
	WorkspaceBaseDir string // base directory for temp files; defaults to "." if empty
}

// NewCoordinator returns a Coordinator with production defaults.
func NewCoordinator() *Coordinator {
	return &Coordinator{
		Player:        client.NewPlayerClient(""),
		HTTPClient:    &http.Client{Timeout: 10 * time.Second},
		PollInterval:  30 * time.Second,
		RetryInterval: 10 * time.Second,
	}
}

// setupWorkspace creates a temporary directory under WorkspaceBaseDir (or ".")
// for storing downloaded segments.
func (c *Coordinator) setupWorkspace() (string, error) {
	base := c.WorkspaceBaseDir
	if base == "" {
		base = "."
	}
	tempDir, err := os.MkdirTemp(base, "youber-tmp-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir in %s: %w", base, err)
	}
	return tempDir, nil
}

// cleanup removes the temporary workspace on success, or preserves it on failure
// so the user can attempt manual FFmpeg recovery.
func (c *Coordinator) cleanup(tempDir string, success bool) error {
	if tempDir == "" {
		return nil
	}
	if success {
		return os.RemoveAll(tempDir)
	}
	fmt.Printf("Muxing failed or was incomplete. Temporary files preserved at: %s\n", tempDir)
	return nil
}

// isTTY reports whether stdout is connected to an interactive terminal.
func isTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

// Coordinate runs the full download-and-mux pipeline for the given YouTube URL.
//
// Pipeline stages:
//  1. FFmpeg presence check (fast fail).
//  2. Workspace setup.
//  3. TUI starts (StateInitializing spinner visible from here on).
//  4. Innertube API polling loop until stream is playable.
//  5. Initial manifest fetch → sq=0 historical seek → seed poller.
//  6. Concurrent segment download (StateDownloading).
//  7. Block until stream ends naturally or user cancels.
//  8. FFmpeg mux (StateMuxing).
//  9. Cleanup on success.
func (c *Coordinator) Coordinate(ctx context.Context, url string, outputFile string, preferredQuality string) error {
	// ── 1. Fast-fail checks ────────────────────────────────────────────────
	if err := muxer.CheckFFmpeg(); err != nil {
		return err
	}

	videoID, err := client.ExtractVideoID(url)
	if err != nil {
		return err
	}

	tempDir, err := c.setupWorkspace()
	if err != nil {
		return err
	}
	success := false
	defer func() { _ = c.cleanup(tempDir, success) }()

	// ── 2. TUI — start immediately so all subsequent phases are visible ────
	var (
		prog    *tea.Program
		tuiDone chan struct{}
	)
	if isTTY() {
		prog = tea.NewProgram(tui.NewModel(), tea.WithoutSignalHandler())
		tuiDone = make(chan struct{})
		go func() {
			defer close(tuiDone)
			prog.Run() //nolint:errcheck
		}()
		defer func() {
			prog.Quit()
			select {
			case <-tuiDone:
			case <-time.After(time.Second): // safety timeout
			}
		}()
	}

	// sendState transitions the TUI to a new phase.
	sendState := func(state tui.AppState) {
		if prog != nil {
			prog.Send(tui.StateMsg(state))
		}
	}
	// sendStatus updates the subtitle shown under the current spinner.
	sendStatus := func(msg string) {
		if prog != nil {
			prog.Send(tui.StatusMsg(msg))
		}
	}
	// logf prints to stdout only when the TUI is not running, to avoid
	// corrupting the TUI's rendering.
	logf := func(format string, args ...any) {
		if prog == nil {
			fmt.Printf(format, args...)
		}
	}

	// ── 3. API polling loop — show spinner while waiting ──────────────────
	sendState(tui.StateInitializing)

	var resp *client.PlayerResponse
	for {
		resp, err = c.Player.GetPlayerResponse(ctx, videoID)
		if err != nil {
			msg := fmt.Sprintf("Network error: %v. Retrying in %v…", err, c.RetryInterval)
			sendStatus(msg)
			logf("%s\n", msg)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.RetryInterval):
				continue
			}
		}

		switch resp.PlayabilityStatus.Status {
		case "OK":
			// Stream is live and ready — exit the loop.
		case "LIVE_STREAM_OFFLINE":
			reason := resp.PlayabilityStatus.Reason
			sendState(tui.StateWaiting)
			sendStatus(reason)
			logf("Stream offline: %s. Retrying in %v…\n", reason, c.PollInterval)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.PollInterval):
				sendState(tui.StateInitializing)
				continue
			}
		default:
			return fmt.Errorf("stream is not playable: %s (%s)",
				resp.PlayabilityStatus.Status, resp.PlayabilityStatus.Reason)
		}
		break
	}

	// ── 4. Format selection ───────────────────────────────────────────────
	var selectedFormat client.Format
	if preferredQuality != "" {
		selectedFormat = client.SelectFormatByQuality(resp.StreamingData.AdaptiveFormats, preferredQuality)
	} else {
		selectedFormat = client.SelectBestFormat(resp.StreamingData.AdaptiveFormats)
	}

	manifestURL := resp.StreamingData.HlsManifestUrl
	var isDASH bool
	var dashBaseURL string
	if manifestURL == "" {
		if selectedFormat.URL == "" {
			return fmt.Errorf("no HLS manifest URL and no DASH URL found for video %s", videoID)
		}
		isDASH = true
		dashBaseURL = client.SelectBestDASHBaseURL(resp.StreamingData.AdaptiveFormats, preferredQuality)
		if dashBaseURL == "" {
			dashBaseURL = selectedFormat.URL // fallback
		}
	}

	if selectedFormat.QualityLabel != "" {
		qMsg := fmt.Sprintf("Quality: %s (%dx%d)", selectedFormat.QualityLabel, selectedFormat.Width, selectedFormat.Height)
		sendStatus(qMsg)
		logf("%s\n", qMsg)
	}

	// ── 5. Segment list (protected by mu) and downloader channel ──────────
	//
	// The segment list is written from two goroutines: the initial-feed goroutine
	// (historical + first-manifest segments) and the poller callback.  mu guards
	// both writers and the reader in the mux phase.
	var (
		mu           sync.Mutex
		segmentsList []string
	)
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	// segmentsChan has a generous buffer; the initial-feed goroutine respects
	// ctx so it won't block forever if the user cancels early.
	segmentsChan := make(chan downloader.Segment, 256)

	// ── 5a. Initial manifest fetch (needed for sq=0 seeker) ───────────────
	var initialSegments []string
	var firstSeq int

	if isDASH {
		// For DASH, the starting sequence is typically in the selectedFormat URL.
		// If it's missing, ExtractSequenceNumber returns 0 and we start at 0.
		firstSeq = client.ExtractSequenceNumber(selectedFormat.URL)
		// We seed initialSegments with the current DASH segment so it gets downloaded
		if firstSeq > 0 {
			initialSegments = []string{manifest.GenerateDASHSegmentURL(dashBaseURL, firstSeq)}
		}
	} else if !c.SkipSeek {
		fetchCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		if firstManifest, fetchErr := manifest.Fetch(fetchCtx, httpClient, manifestURL); fetchErr == nil {
			firstSeq = firstManifest.Sequence
			initialSegments = firstManifest.Segments
		}
	}

	// ── 5b. sq=0 historical seek ──────────────────────────────────────────
	var historicalURLs []string
	if !c.SkipSeek && len(initialSegments) > 0 && firstSeq > 0 {
		sendStatus("Seeking from stream beginning (sq=0)…")
		logf("Seeking historical segments from sq=0 to sq=%d…\n", firstSeq-1)

		seekCtx, seekCancel := context.WithTimeout(ctx, 30*time.Second)
		defer seekCancel()

		if isDASH {
			historicalURLs = manifest.DASHSeekFromStart(seekCtx, httpClient, dashBaseURL, firstSeq)
		} else {
			historicalURLs = manifest.SeekFromStart(seekCtx, httpClient, initialSegments[0], firstSeq)
		}
		if len(historicalURLs) > 0 {
			logf("Found %d historical segments before live window.\n", len(historicalURLs))
		}
	}

	// ── 5c. Pre-populate segmentsList with all known segment paths ─────────
	//
	// Ordering: historical (0…H-1) → initial manifest (H…H+I-1) → live (H+I…)
	// We pre-populate here under the mutex so the poller callback always sees
	// the correct next ID via len(segmentsList).
	mu.Lock()
	for i := range historicalURLs {
		id := i
		segmentsList = append(segmentsList, filepath.Join(tempDir, fmt.Sprintf("seg%d.ts", id)))
	}
	offset := len(historicalURLs)
	for i := range initialSegments {
		id := offset + i
		segmentsList = append(segmentsList, filepath.Join(tempDir, fmt.Sprintf("seg%d.ts", id)))
	}
	mu.Unlock()

	// ── 5d. Feed historical + initial segments to the downloader (async) ───
	go func() {
		for i, u := range historicalURLs {
			select {
			case <-ctx.Done():
				return
			case segmentsChan <- downloader.Segment{ID: i, URL: u}:
			}
		}
		for i, u := range initialSegments {
			id := offset + i
			select {
			case <-ctx.Done():
				return
			case segmentsChan <- downloader.Segment{ID: id, URL: u}:
			}
		}
	}()

	// ── 5e. Start the poller — seeded so it won't re-report initial segs ──
	var stopPoller func()
	var pollerDone <-chan struct{}

	if isDASH {
		poller := manifest.NewDASHPoller(dashBaseURL, firstSeq+1, 2*time.Second, func(sURL string) {
			mu.Lock()
			defer mu.Unlock()
			id := len(segmentsList)
			segmentsChan <- downloader.Segment{ID: id, URL: sURL}
			segmentsList = append(segmentsList, filepath.Join(tempDir, fmt.Sprintf("seg%d.ts", id)))
		})
		stopPoller = poller.Start()
		pollerDone = poller.Done()
	} else {
		poller := manifest.NewPoller(manifestURL, 2*time.Second, func(m *manifest.Manifest) {
			mu.Lock()
			defer mu.Unlock()
			for _, sURL := range m.Segments {
				id := len(segmentsList)
				segmentsChan <- downloader.Segment{ID: id, URL: sURL}
				segmentsList = append(segmentsList, filepath.Join(tempDir, fmt.Sprintf("seg%d.ts", id)))
			}
		})
		poller.SeedSegments(initialSegments)
		stopPoller = poller.Start()
		pollerDone = poller.Done()
	}
	defer stopPoller()

	// ── 6. Concurrent segment downloader ──────────────────────────────────
	d := downloader.NewDownloader(4)
	if prog != nil {
		bridge := tui.NewProgressBridge(prog)
		d.OnProgress = bridge.OnProgress
	}

	if !c.SkipDownload {
		go func() {
			if err := d.DownloadStream(ctx, segmentsChan, tempDir); err != nil {
				logf("Download error: %v\n", err)
			}
		}()
	}

	// ── 7. Wait for stream end or user cancellation ───────────────────────
	sendState(tui.StateDownloading)

	select {
	case <-ctx.Done():
		logf("\nDownload interrupted.\n")
	case <-pollerDone:
		logf("\nStream ended naturally.\n")
	}

	// ── 8. Mux ────────────────────────────────────────────────────────────
	sendState(tui.StateMuxing)
	logf("Muxing segments…\n")

	mu.Lock()
	list := make([]string, len(segmentsList))
	copy(list, segmentsList)
	mu.Unlock()

	if err := muxer.ConcatSegments(list, outputFile); err != nil {
		if prog != nil {
			prog.Send(tui.ErrorMsg{Err: err})
			time.Sleep(500 * time.Millisecond) // let TUI render the error
		}
		return fmt.Errorf("muxing failed: %w", err)
	}

	sendState(tui.StateDone)
	sendStatus(fmt.Sprintf("Saved → %s", outputFile))
	if prog != nil {
		time.Sleep(500 * time.Millisecond) // let TUI render completion
	}

	success = true
	logf("Saved to %s\n", outputFile)
	return nil
}
