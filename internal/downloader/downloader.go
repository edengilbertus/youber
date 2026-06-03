package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type Downloader struct {
	Workers    int
	OnProgress func(id int, bytesWritten int64)
}

func NewDownloader(workers int) *Downloader {
	return &Downloader{
		Workers: workers,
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
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download segment %d: status %d", id, resp.StatusCode)
	}

	filename := filepath.Join(outputDir, fmt.Sprintf("seg%d.ts", id))
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	bytesWritten, err := io.Copy(file, resp.Body)
	if err == nil && d.OnProgress != nil {
		d.OnProgress(id, bytesWritten)
	}
	return err
}
