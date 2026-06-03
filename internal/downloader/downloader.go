package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Downloader struct {
	Workers    int
	HTTPClient *http.Client
	OnProgress func(id int, bytesWritten int64)
}

// NewDownloader creates a Downloader that uses the given HTTP client for all
// segment fetches. If httpClient is nil a default client is created.
// The caller is responsible for configuring transport-level timeouts on the
// client; per-segment context timeouts (30s) are applied in downloadSegment.
func NewDownloader(workers int, httpClient *http.Client) *Downloader {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &Downloader{
		Workers:    workers,
		HTTPClient: httpClient,
	}
}

type Segment struct {
	ID  int
	URL string
}

func (d *Downloader) DownloadSegments(urls []string, outputDir string) error {
	segments := make(chan Segment, len(urls))
	for i, url := range urls {
		segments <- Segment{ID: i, URL: url}
	}
	close(segments)
	return d.DownloadStream(context.Background(), segments, outputDir)
}

func (d *Downloader) DownloadStream(ctx context.Context, segments <-chan Segment, outputDir string) error {
	var wg sync.WaitGroup
	errChan := make(chan error, d.Workers)

	for i := 0; i < d.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case s, ok := <-segments:
					if !ok {
						return
					}
					if err := d.downloadSegment(ctx, s.URL, outputDir, s.ID); err != nil {
						select {
						case errChan <- err:
						default:
						}
					}
				}
			}
		}()
	}

	wg.Wait()
	close(errChan)

	if len(errChan) > 0 {
		return <-errChan
	}
	return ctx.Err()
}

func (d *Downloader) downloadSegment(ctx context.Context, url, outputDir string, id int) error {
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		// Exponential backoff: 0, 1s, 2s, 4s, 8s
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		// Per-segment timeout: 30s is generous for a single DASH segment
		// while still preventing permanent hangs if the CDN trickles data.
		segCtx, segCancel := context.WithTimeout(ctx, 30*time.Second)

		req, err := http.NewRequestWithContext(segCtx, "GET", url, nil)
		if err != nil {
			segCancel()
			return err
		}
		req.Header.Set("User-Agent", "com.google.android.youtube/19.44.34 (Linux; U; Android 14; en_US; Pixel 8 Pro)")

		resp, err := d.HTTPClient.Do(req)
		if err != nil {
			segCancel()
			lastErr = err
			continue // retry on network error or timeout
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			segCancel()
			lastErr = fmt.Errorf("failed to download segment %d: status %d", id, resp.StatusCode)
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				// 4xx are usually fatal (segment evicted), but still retry
				// in case it's a transient CDN throttle (403)
				continue
			}
			continue
		}

		filename := filepath.Join(outputDir, fmt.Sprintf("seg%d.ts", id))
		file, err := os.Create(filename)
		if err != nil {
			resp.Body.Close()
			segCancel()
			return err
		}

		bytesWritten, err := io.Copy(file, resp.Body)
		resp.Body.Close()
		segCancel()

		if err != nil {
			file.Close()
			lastErr = err
			continue // retry on partial download/copy error
		}

		file.Close()
		if d.OnProgress != nil {
			d.OnProgress(id, bytesWritten)
		}
		return nil
	}
	return lastErr
}
