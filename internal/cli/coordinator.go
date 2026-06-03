package cli

import (
	"context"
	"fmt"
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
	PollInterval     time.Duration
	RetryInterval    time.Duration
	SkipDownload     bool   // For testing: skips actual HTTP segment downloads.
	WorkspaceBaseDir string // Base directory for temp files; defaults to "." (CWD) if empty.
}

// NewCoordinator returns a Coordinator with production defaults.
func NewCoordinator() *Coordinator {
	return &Coordinator{
		Player:        client.NewPlayerClient(""),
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
	fmt.Printf("Muxing failed or incomplete. Temporary files preserved at: %s\n", tempDir)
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
func (c *Coordinator) Coordinate(ctx context.Context, url string, outputFile string, preferredQuality string) error {
	// 1. Fail fast if FFmpeg is not available.
	if err := muxer.CheckFFmpeg(); err != nil {
		return err
	}

	// 2. Create the temporary workspace for segment files.
	tempDir, err := c.setupWorkspace()
	if err != nil {
		return err
	}
	success := false
	defer func() { _ = c.cleanup(tempDir, success) }()

	// 3. Extract the video ID from the provided URL.
	videoID, err := client.ExtractVideoID(url)
	if err != nil {
		return err
	}

	// 4. Poll the Innertube API until the stream becomes playable.
	//    These messages appear before the TUI starts, so plain fmt output is safe here.
	var resp *client.PlayerResponse
	for {
		resp, err = c.Player.GetPlayerResponse(ctx, videoID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Network error: %v. Retrying in %v...\n", err, c.RetryInterval)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.RetryInterval):
				continue
			}
		}

		if resp.PlayabilityStatus.Status == "OK" {
			break
		}

		if resp.PlayabilityStatus.Status == "LIVE_STREAM_OFFLINE" {
			fmt.Printf("Stream is offline: %s. Waiting...\n", resp.PlayabilityStatus.Reason)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.PollInterval):
				continue
			}
			continue
		}

		return fmt.Errorf("stream is not playable: %s (%s)",
			resp.PlayabilityStatus.Status, resp.PlayabilityStatus.Reason)
	}

	// 5. Select the best matching video format.
	var selectedFormat client.Format
	if preferredQuality != "" {
		selectedFormat = client.SelectFormatByQuality(resp.StreamingData.AdaptiveFormats, preferredQuality)
	} else {
		selectedFormat = client.SelectBestFormat(resp.StreamingData.AdaptiveFormats)
	}

	manifestURL := resp.StreamingData.HlsManifestUrl
	if manifestURL == "" {
		return fmt.Errorf("no HLS manifest URL found for video %s", videoID)
	}
	if selectedFormat.QualityLabel != "" {
		fmt.Printf("Selected Quality: %s (%dx%d)\n",
			selectedFormat.QualityLabel, selectedFormat.Width, selectedFormat.Height)
	}

	// 6. Start the TUI if stdout is an interactive terminal.
	//    The TUI owns the display for the downloading and muxing phases.
	//    The coordinator is the sole owner of the program lifecycle: it calls
	//    prog.Quit() when done, so the model itself never issues tea.Quit.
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

	// sendState delivers a TUI state message when the TUI is active.
	sendState := func(state tui.AppState) {
		if prog != nil {
			prog.Send(tui.StateMsg(state))
		}
	}

	// logf prints to stdout only when the TUI is not running, to avoid
	// corrupting the TUI's rendering.
	logf := func(format string, args ...any) {
		if prog == nil {
			fmt.Printf(format, args...)
		}
	}

	// 7. Create the concurrent segment downloader and wire up the progress bridge.
	d := downloader.NewDownloader(4)
	if prog != nil {
		bridge := tui.NewProgressBridge(prog)
		d.OnProgress = bridge.OnProgress
	}

	// 8. Set up the manifest poller.
	//    mu guards segmentsList, which is written from the poller goroutine and
	//    read from the main goroutine after the download phase completes.
	var (
		mu           sync.Mutex
		segmentsList []string
	)
	segmentsChan := make(chan downloader.Segment, 100)

	poller := manifest.NewPoller(manifestURL, 2*time.Second, func(m *manifest.Manifest) {
		mu.Lock()
		defer mu.Unlock()
		for _, sURL := range m.Segments {
			id := len(segmentsList)
			segmentsChan <- downloader.Segment{ID: id, URL: sURL}
			filename := filepath.Join(tempDir, fmt.Sprintf("seg%d.ts", id))
			segmentsList = append(segmentsList, filename)
		}
	})

	stopPoller := poller.Start()
	defer stopPoller()

	// 9. Start the segment downloader in the background.
	if !c.SkipDownload {
		go func() {
			if err := d.DownloadStream(ctx, segmentsChan, tempDir); err != nil {
				logf("Download error: %v\n", err)
			}
		}()
	}

	// 10. Signal TUI that downloading has begun, then block until the stream
	//     ends naturally (poller sees #EXT-X-ENDLIST) or the user interrupts.
	sendState(tui.StateDownloading)

	select {
	case <-ctx.Done():
		logf("\nDownload interrupted by user.\n")
	case <-poller.Done():
		logf("\nStream ended naturally.\n")
	}

	// 11. Mux the collected segments into the output file.
	sendState(tui.StateMuxing)
	logf("Muxing segments...\n")

	mu.Lock()
	list := make([]string, len(segmentsList))
	copy(list, segmentsList)
	mu.Unlock()

	if err := muxer.ConcatSegments(list, outputFile); err != nil {
		if prog != nil {
			prog.Send(tui.ErrorMsg{Err: err})
			// Give the TUI a moment to render the error before we quit it.
			time.Sleep(500 * time.Millisecond)
		}
		return fmt.Errorf("muxing failed: %w", err)
	}

	sendState(tui.StateDone)
	// Give the TUI a moment to render the completion screen before we quit it.
	if prog != nil {
		time.Sleep(500 * time.Millisecond)
	}

	success = true
	logf("Successfully saved to %s\n", outputFile)
	return nil
}
