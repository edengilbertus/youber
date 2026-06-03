package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetPlayerResponse(t *testing.T) {
	mockResponse := `{"playabilityStatus": {"status": "OK"}, "streamingData": {"hlsManifestUrl": "http://example.com/manifest.m3u8"}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/youtubei/v1/player" {
			t.Errorf("Expected path /youtubei/v1/player, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	c := NewPlayerClient(server.URL)
	resp, err := c.GetPlayerResponse(context.Background(), "test_video_id")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp.StreamingData.HlsManifestUrl != "http://example.com/manifest.m3u8" {
		t.Errorf("Expected manifest URL http://example.com/manifest.m3u8, got %s", resp.StreamingData.HlsManifestUrl)
	}
}

func TestGetPlayerResponse_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()

	c := NewPlayerClient(server.URL)
	_, err := c.GetPlayerResponse(context.Background(), "test_video_id")
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

func TestNewPlayerClient(t *testing.T) {
	c := NewPlayerClient("")
	if c.BaseURL != InnertubeAPIURL {
		t.Errorf("Expected BaseURL %s, got %s", InnertubeAPIURL, c.BaseURL)
	}

	customURL := "http://custom.com"
	c2 := NewPlayerClient(customURL)
	if c2.BaseURL != customURL {
		t.Errorf("Expected BaseURL %s, got %s", customURL, c2.BaseURL)
	}
}
