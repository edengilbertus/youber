package cli

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/edengilbert/youber/internal/client"
	"github.com/edengilbert/youber/internal/downloader"
	"github.com/edengilbert/youber/internal/manifest"
	"github.com/edengilbert/youber/internal/muxer"
	"github.com/edengilbert/youber/internal/tui"
)

// Coordinator manages the end-to-end download pipeline for a YouTube stream.
// It initializes the player client, orchestrates manifest fetching and polling,
// manages the downloader worker pools, handles Bubble Tea TUI state, and
// invokes FFmpeg to mux the final media files.
type Coordinator struct {
	Player           client.InnertubeClient
	HTTPClient       *http.Client
	PollInterval     time.Duration
	RetryInterval    time.Duration
	SkipDownload     bool
	SkipSeek         bool
	WorkspaceBaseDir string
}

// NewCoordinator creates a Coordinator with default polling intervals and a default HTTP client.
func NewCoordinator() *Coordinator {
	return &Coordinator{
		Player:        client.NewPlayerClient(""),
		HTTPClient:    &http.Client{Timeout: 10 * time.Second},
		PollInterval:  30 * time.Second,
		RetryInterval: 10 * time.Second,
	}
}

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

func isTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

// Coordinate starts the pipeline for the given URL.
// It dynamically chooses between HLS and DASH downloading strategies based on
// the stream's available formats, boots up the Bubble Tea TUI, and blocks
// until the stream ends or is aborted, writing the muxed output to outputFile.
func (c *Coordinator) Coordinate(ctx context.Context, url string, outputFile string, preferredQuality string) error {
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
			case <-time.After(time.Second):
			}
		}()
	}

	sendState := func(state tui.AppState) {
		if prog != nil {
			prog.Send(tui.StateMsg(state))
		}
	}
	sendStatus := func(msg string) {
		if prog != nil {
			prog.Send(tui.StatusMsg(msg))
		}
	}
	logf := func(format string, args ...any) {
		if prog == nil {
			fmt.Printf(format, args...)
		}
	}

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
			return fmt.Errorf("stream is not playable: %s (%s)", resp.PlayabilityStatus.Status, resp.PlayabilityStatus.Reason)
		}
		break
	}

	if outputFile == "" {
		safeTitle := strings.Map(func(r rune) rune {
			if strings.ContainsRune(`\/:*?"<>|`, r) {
				return '_'
			}
			return r
		}, resp.VideoDetails.Title)
		
		if safeTitle == "" {
			outputFile = "output.mkv"
		} else {
			outputFile = fmt.Sprintf("%s.mkv", safeTitle)
		}
	}

	manifestURL := resp.StreamingData.HlsManifestUrl
	isDASH := manifestURL == ""

	var dashVideoBaseURL, dashAudioBaseURL string
	var firstVideoSeq, firstAudioSeq int

	if isDASH {
		dashVideoBaseURL, firstVideoSeq = client.SelectBestDASHVideo(resp.StreamingData.AdaptiveFormats, preferredQuality)
		dashAudioBaseURL, firstAudioSeq = client.SelectBestDASHAudio(resp.StreamingData.AdaptiveFormats)
		if dashVideoBaseURL == "" || dashAudioBaseURL == "" {
			return fmt.Errorf("could not find DASH video/audio formats for %s", videoID)
		}
	} else {
		selectedFormat := client.SelectFormatByQuality(resp.StreamingData.AdaptiveFormats, preferredQuality)
		if selectedFormat.URL == "" {
			selectedFormat = client.SelectBestFormat(resp.StreamingData.AdaptiveFormats)
		}
		if selectedFormat.QualityLabel != "" {
			qMsg := fmt.Sprintf("Quality: %s (%dx%d)", selectedFormat.QualityLabel, selectedFormat.Width, selectedFormat.Height)
			sendStatus(qMsg)
			logf("%s\n", qMsg)
		}
	}

	if !resp.VideoDetails.IsLive {
		sendState(tui.StateDownloading)
		logf("Downloading VOD streams…\n")
		
		downloadFile := func(url, dest string) error {
			f, err := os.Create(dest)
			if err != nil {
				return err
			}
			defer f.Close()

			// 1. Get total file size using bytes=0-0 to prevent out-of-bounds 403s
			sizeReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
			if err != nil {
				return err
			}
			sizeReq.Header.Set("User-Agent", "com.google.android.youtube/19.44.34 (Linux; U; Android 14; en_US; Pixel 8 Pro)")
			sizeReq.Header.Set("Range", "bytes=0-0")
			
			sizeResp, err := http.DefaultClient.Do(sizeReq)
			if err != nil {
				return err
			}
			sizeResp.Body.Close()
			if sizeResp.StatusCode != http.StatusPartialContent {
				return fmt.Errorf("size probe failed: HTTP %d", sizeResp.StatusCode)
			}
			
			cr := sizeResp.Header.Get("Content-Range")
			if cr == "" {
				log.Printf("size probe failed: missing Content-Range header")
				return fmt.Errorf("missing Content-Range header")
			}
			parts := strings.Split(cr, "/")
			if len(parts) != 2 {
				return fmt.Errorf("malformed Content-Range: %s", cr)
			}
			
			var totalBytes int64
			if _, err := fmt.Sscanf(parts[1], "%d", &totalBytes); err != nil {
				return err
			}

			// 2. Download in strictly bounded chunks
			offset := int64(0)
			chunkSize := int64(5 * 1024 * 1024) // 5MB chunks to respect Google CDN limits on high-bitrate tracks

			for offset < totalBytes {
				end := offset + chunkSize - 1
				if end >= totalBytes {
					end = totalBytes - 1
				}

				req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
				if err != nil {
					return err
				}
				req.Header.Set("User-Agent", "com.google.android.youtube/19.44.34 (Linux; U; Android 14; en_US; Pixel 8 Pro)")
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", offset, end))

				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					return err
				}

				if resp.StatusCode != http.StatusPartialContent {
					resp.Body.Close()
					log.Printf("Chunk failed: Range bytes=%d-%d, Status: %d", offset, end, resp.StatusCode)
					return fmt.Errorf("HTTP %d", resp.StatusCode)
				}

				n, err := io.Copy(f, resp.Body)
				resp.Body.Close()
				if err != nil {
					return err
				}

				offset += n
			}
			return nil
		}

		metadata := map[string]string{
			"title":       resp.VideoDetails.Title,
			"artist":      resp.VideoDetails.Author,
			"description": resp.VideoDetails.ShortDescription,
		}
		
		var err error
		if isDASH {
			vFile := filepath.Join(tempDir, "vod_video.mp4")
			aFile := filepath.Join(tempDir, "vod_audio.mp4")
			
			logf("Downloading video track…\n")
			if err = downloadFile(dashVideoBaseURL, vFile); err != nil {
				return fmt.Errorf("video download failed: %w", err)
			}
			
			logf("Downloading audio track…\n")
			if err = downloadFile(dashAudioBaseURL, aFile); err != nil {
				return fmt.Errorf("audio download failed: %w", err)
			}
			
			sendState(tui.StateMuxing)
			err = muxer.MergeStreams(vFile, aFile, outputFile, metadata)
		} else {
			file := filepath.Join(tempDir, "vod_combined.mp4")
			if err = downloadFile(manifestURL, file); err != nil {
				return fmt.Errorf("stream download failed: %w", err)
			}
			sendState(tui.StateMuxing)
			err = muxer.MergeStreams(file, file, outputFile, metadata) 
		}
		
		if err != nil {
			return fmt.Errorf("failed to process VOD: %w", err)
		}
		
		sendState(tui.StateDone)
		sendStatus(fmt.Sprintf("Saved → %s", outputFile))
		if prog != nil {
			time.Sleep(500 * time.Millisecond)
		}
		logf("Saved to %s\n", outputFile)
		success = true
		return nil
	}

	var (
		mu                sync.Mutex
		videoSegmentsList []string
		audioSegmentsList []string
	)
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	videoChan := make(chan downloader.Segment, 256)
	var audioChan chan downloader.Segment
	if isDASH {
		audioChan = make(chan downloader.Segment, 256)
	}

	var videoInitialSegments []string
	var audioInitialSegments []string

	if isDASH {
		if firstVideoSeq >= 0 { // Sequence can be 0
			videoInitialSegments = []string{manifest.GenerateDASHSegmentURL(dashVideoBaseURL, firstVideoSeq)}
		}
		if firstAudioSeq >= 0 {
			audioInitialSegments = []string{manifest.GenerateDASHSegmentURL(dashAudioBaseURL, firstAudioSeq)}
		}
	} else if !c.SkipSeek {
		fetchCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if firstManifest, fetchErr := manifest.Fetch(fetchCtx, httpClient, manifestURL); fetchErr == nil {
			firstVideoSeq = firstManifest.Sequence
			videoInitialSegments = firstManifest.Segments
		}
	}

	var videoHist, audioHist []string
	if !c.SkipSeek {
		if isDASH || firstVideoSeq > 0 {
			sendStatus("Seeking from stream beginning (sq=0)…")
			logf("Seeking historical segments…\n")
			seekCtx, seekCancel := context.WithTimeout(ctx, 30*time.Second)
			defer seekCancel()
	
			if isDASH {
				if firstVideoSeq > 0 {
					videoHist = manifest.DASHSeekFromStart(seekCtx, httpClient, dashVideoBaseURL, firstVideoSeq)
				}
				if firstAudioSeq > 0 {
					audioHist = manifest.DASHSeekFromStart(seekCtx, httpClient, dashAudioBaseURL, firstAudioSeq)
				}
			} else {
				videoHist = manifest.SeekFromStart(seekCtx, httpClient, videoInitialSegments[0], firstVideoSeq)
			}
		}
	}

	videoTemp := filepath.Join(tempDir, "video")
	audioTemp := filepath.Join(tempDir, "audio")
	os.Mkdir(videoTemp, 0755)
	os.Mkdir(audioTemp, 0755)

	mu.Lock()
	for i := range videoHist {
		videoSegmentsList = append(videoSegmentsList, filepath.Join(videoTemp, fmt.Sprintf("seg%d.ts", i)))
	}
	videoOffset := len(videoHist)
	for i := range videoInitialSegments {
		videoSegmentsList = append(videoSegmentsList, filepath.Join(videoTemp, fmt.Sprintf("seg%d.ts", videoOffset+i)))
	}

	if isDASH {
		for i := range audioHist {
			audioSegmentsList = append(audioSegmentsList, filepath.Join(audioTemp, fmt.Sprintf("seg%d.ts", i)))
		}
		audioOffset := len(audioHist)
		for i := range audioInitialSegments {
			audioSegmentsList = append(audioSegmentsList, filepath.Join(audioTemp, fmt.Sprintf("seg%d.ts", audioOffset+i)))
		}
	}
	mu.Unlock()

	go func() {
		for i, u := range videoHist {
			videoChan <- downloader.Segment{ID: i, URL: u}
		}
		for i, u := range videoInitialSegments {
			videoChan <- downloader.Segment{ID: videoOffset + i, URL: u}
		}
	}()

	if isDASH {
		go func() {
			for i, u := range audioHist {
				audioChan <- downloader.Segment{ID: i, URL: u}
			}
			audioOffset := len(audioHist)
			for i, u := range audioInitialSegments {
				audioChan <- downloader.Segment{ID: audioOffset + i, URL: u}
			}
		}()
	}

	var stopPoller func()
	pollerDone := make(chan struct{})

	if isDASH {
		vidPoller := manifest.NewDASHPoller(dashVideoBaseURL, firstVideoSeq+1, 2*time.Second, func(sURL string) {
			mu.Lock()
			defer mu.Unlock()
			id := len(videoSegmentsList)
			videoChan <- downloader.Segment{ID: id, URL: sURL}
			videoSegmentsList = append(videoSegmentsList, filepath.Join(videoTemp, fmt.Sprintf("seg%d.ts", id)))
		})
		audPoller := manifest.NewDASHPoller(dashAudioBaseURL, firstAudioSeq+1, 2*time.Second, func(sURL string) {
			mu.Lock()
			defer mu.Unlock()
			id := len(audioSegmentsList)
			audioChan <- downloader.Segment{ID: id, URL: sURL}
			audioSegmentsList = append(audioSegmentsList, filepath.Join(audioTemp, fmt.Sprintf("seg%d.ts", id)))
		})

		vidStop := vidPoller.Start()
		audStop := audPoller.Start()

		urlRefresherCtx, cancelURLRefresher := context.WithCancel(ctx)
		go func() {
			ticker := time.NewTicker(3 * time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					respRefreshed, err := c.Player.GetPlayerResponse(urlRefresherCtx, videoID)
					if err == nil {
						vBase, _ := client.SelectBestDASHVideo(respRefreshed.StreamingData.AdaptiveFormats, preferredQuality)
						aBase, _ := client.SelectBestDASHAudio(respRefreshed.StreamingData.AdaptiveFormats)
						if vBase != "" && aBase != "" {
							vidPoller.UpdateBaseURL(vBase)
							audPoller.UpdateBaseURL(aBase)
						}
					}
				case <-urlRefresherCtx.Done():
					return
				}
			}
		}()

		stopPoller = func() {
			cancelURLRefresher()
			vidStop()
			audStop()
		}

		go func() {
			<-vidPoller.Done()
			<-audPoller.Done()
			close(pollerDone)
		}()
	} else {
		poller := manifest.NewPoller(manifestURL, 2*time.Second, func(m *manifest.Manifest) {
			mu.Lock()
			defer mu.Unlock()
			for _, sURL := range m.Segments {
				id := len(videoSegmentsList)
				videoChan <- downloader.Segment{ID: id, URL: sURL}
				videoSegmentsList = append(videoSegmentsList, filepath.Join(videoTemp, fmt.Sprintf("seg%d.ts", id)))
			}
		})
		poller.SeedSegments(videoInitialSegments)
		s := poller.Start()
		stopPoller = s
		go func() {
			<-poller.Done()
			close(pollerDone)
		}()
	}
	defer stopPoller()

	dVideo := downloader.NewDownloader(4, c.HTTPClient)
	var dAudio *downloader.Downloader
	if isDASH {
		dAudio = downloader.NewDownloader(4, c.HTTPClient)
	}

	if prog != nil {
		bridge := tui.NewProgressBridge(prog)
		dVideo.OnProgress = bridge.OnProgress
		if dAudio != nil {
			dAudio.OnProgress = bridge.OnProgress
		}
	}

	var downloadWg sync.WaitGroup
	if !c.SkipDownload {
		downloadWg.Add(1)
		go func() {
			defer downloadWg.Done()
			_ = dVideo.DownloadStream(ctx, videoChan, videoTemp)
		}()
		if isDASH {
			downloadWg.Add(1)
			go func() {
				defer downloadWg.Done()
				_ = dAudio.DownloadStream(ctx, audioChan, audioTemp)
			}()
		}
	}

	sendState(tui.StateDownloading)

	select {
	case <-ctx.Done():
		logf("\nDownload interrupted.\n")
	case <-pollerDone:
		logf("\nStream ended naturally.\n")
	}

	close(videoChan)
	if isDASH {
		close(audioChan)
	}
	
	if !c.SkipDownload {
		downloadWg.Wait()
	}

	sendState(tui.StateMuxing)
	logf("Muxing segments…\n")

	mu.Lock()
	// For DASH, we pass the raw, unfiltered segments to the muxer so it can generate
	// an HLS playlist that injects `#EXT-X-GAP` tags precisely where chunks dropped,
	// preserving absolute timestamps for perfect A/V sync.
	var vList, aList []string
	if isDASH {
		vList = videoSegmentsList
		aList = audioSegmentsList
	} else {
		for _, s := range videoSegmentsList {
			if _, err := os.Stat(s); err == nil {
				vList = append(vList, s)
			}
		}
	}
	mu.Unlock()

	if len(vList) == 0 {
		return fmt.Errorf("no video segments were successfully downloaded")
	}

	metadata := map[string]string{
		"title":       resp.VideoDetails.Title,
		"artist":      resp.VideoDetails.Author,
		"description": resp.VideoDetails.ShortDescription,
	}

	if isDASH {
		if err := muxer.ConcatAndMergeDASH(vList, aList, outputFile, metadata); err != nil {
			return fmt.Errorf("DASH multiplexing failed: %w", err)
		}
	} else {
		if err := muxer.ConcatSegments(vList, outputFile, metadata); err != nil {
			return fmt.Errorf("muxing failed: %w", err)
		}
	}

	sendState(tui.StateDone)
	sendStatus(fmt.Sprintf("Saved → %s", outputFile))
	if prog != nil {
		time.Sleep(500 * time.Millisecond)
	}

	success = true
	logf("Saved to %s\n", outputFile)
	return nil
}
