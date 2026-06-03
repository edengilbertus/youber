package manifest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetch_OK(t *testing.T) {
	body := "#EXTM3U\n#EXT-X-MEDIA-SEQUENCE:5\nhttp://example.com/seg5.ts\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(body)) //nolint:errcheck
	}))
	defer server.Close()

	m, err := Fetch(context.Background(), &http.Client{}, server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Sequence != 5 {
		t.Errorf("expected sequence 5, got %d", m.Sequence)
	}
	if len(m.Segments) != 1 {
		t.Errorf("expected 1 segment, got %d", len(m.Segments))
	}
}

func TestFetch_NonOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, err := Fetch(context.Background(), &http.Client{}, server.URL)
	if err == nil {
		t.Error("expected an error for non-200 response, got nil")
	}
}
