package downloader

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadSegments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("segment data"))
	}))
	defer server.Close()

	tempDir, err := os.MkdirTemp("", "downloader_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	urls := []string{
		server.URL + "/seg0",
		server.URL + "/seg1",
		server.URL + "/seg2",
	}

	d := NewDownloader(2) // 2 workers
	err = d.DownloadSegments(urls, tempDir)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	for i := 0; i < len(urls); i++ {
		filename := filepath.Join(tempDir, fmt.Sprintf("seg%d.ts", i))
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			t.Errorf("Expected file %s to exist", filename)
		}
	}
}
