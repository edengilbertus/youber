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

func TestGetPlayerResponse_WithFormats(t *testing.T) {
	mockResponse := `{
		"playabilityStatus": {"status": "OK"},
		"streamingData": {
			"hlsManifestUrl": "http://example.com/manifest.m3u8",
			"adaptiveFormats": [
				{
					"itag": 137,
					"mimeType": "video/mp4; codecs=\"avc1.640028\"",
					"bitrate": 4500000,
					"width": 1920,
					"height": 1080,
					"qualityLabel": "1080p",
					"fps": 30
				},
				{
					"itag": 136,
					"mimeType": "video/mp4; codecs=\"avc1.4d401f\"",
					"bitrate": 2500000,
					"width": 1280,
					"height": 720,
					"qualityLabel": "720p",
					"fps": 30
				}
			]
		}
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	c := NewPlayerClient(server.URL)
	resp, err := c.GetPlayerResponse(context.Background(), "test_video_id")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(resp.StreamingData.AdaptiveFormats) != 2 {
		t.Errorf("Expected 2 adaptive formats, got %d", len(resp.StreamingData.AdaptiveFormats))
	}

	f := resp.StreamingData.AdaptiveFormats[0]
	if f.QualityLabel != "1080p" {
		t.Errorf("Expected quality label 1080p, got %s", f.QualityLabel)
	}
	if f.Height != 1080 {
		t.Errorf("Expected height 1080, got %d", f.Height)
	}
}

func TestGetPlayerResponse_Scheduled(t *testing.T) {
	mockResponse := `{
		"playabilityStatus": {
			"status": "LIVE_STREAM_OFFLINE",
			"reason": "This live stream will begin in 2 hours."
		},
		"videoDetails": {
			"videoId": "test_video_id",
			"title": "Scheduled Stream",
			"isLive": true
		}
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	c := NewPlayerClient(server.URL)
	resp, err := c.GetPlayerResponse(context.Background(), "test_video_id")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp.PlayabilityStatus.Status != "LIVE_STREAM_OFFLINE" {
		t.Errorf("Expected status LIVE_STREAM_OFFLINE, got %s", resp.PlayabilityStatus.Status)
	}

	if resp.VideoDetails.Title != "Scheduled Stream" {
		t.Errorf("Expected title 'Scheduled Stream', got %s", resp.VideoDetails.Title)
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
