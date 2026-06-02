package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type Downloader struct {
	Workers    int
	OnProgress func(id int)
}

func NewDownloader(workers int) *Downloader {
	return &Downloader{
		Workers: workers,
	}
}

func (d *Downloader) DownloadSegments(urls []string, outputDir string) error {
	var wg sync.WaitGroup
	urlChan := make(chan struct {
		id  int
		url string
	}, len(urls))
	errChan := make(chan error, len(urls))

	// Start workers
	for i := 0; i < d.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range urlChan {
				err := d.downloadSegment(item.url, outputDir, item.id)
				if err != nil {
					errChan <- err
				}
			}
		}()
	}

	// Send URLs
	for i, url := range urls {
		urlChan <- struct {
			id  int
			url string
		}{i, url}
	}
	close(urlChan)

	wg.Wait()
	close(errChan)

	if len(errChan) > 0 {
		return <-errChan
	}

	return nil
}

func (d *Downloader) downloadSegment(url, outputDir string, id int) error {
	resp, err := http.Get(url)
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

	_, err = io.Copy(file, resp.Body)
	if err == nil && d.OnProgress != nil {
		d.OnProgress(id)
	}
	return err
}
