package downloader

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestDownloadStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("segment data"))
	}))
	defer server.Close()

	tempDir, err := os.MkdirTemp("", "stream_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	d := NewDownloader(2, nil)
	urlChan := make(chan Segment)
	
	ctx, cancel := context.WithCancel(context.Background())
	errChan := make(chan error, 1)

	go func() {
		errChan <- d.DownloadStream(ctx, urlChan, tempDir)
	}()

	urlChan <- Segment{ID: 0, URL: server.URL + "/seg0"}
	urlChan <- Segment{ID: 1, URL: server.URL + "/seg1"}
	
	// Give it a moment to download
	time.Sleep(100 * time.Millisecond)
	
	cancel()
	
	err = <-errChan
	if err != nil && err != context.Canceled {
		t.Fatalf("Expected no error or canceled, got %v", err)
	}

	for i := 0; i < 2; i++ {
		filename := fmt.Sprintf("%s/seg%d.ts", tempDir, i)
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			t.Errorf("Expected file %s to exist", filename)
		}
	}
}
