package cli

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/edengilbert/youber/internal/client"
	"github.com/edengilbert/youber/internal/muxer"
)

func init() {
	muxer.LookupPath = func(file string) (string, error) {
		return "/usr/bin/ffmpeg", nil
	}
}

type mockPlayer struct {
	responses []*client.PlayerResponse
	index     int
}

func (m *mockPlayer) GetPlayerResponse(ctx context.Context, videoID string) (*client.PlayerResponse, error) {
	if m.index >= len(m.responses) {
		return m.responses[len(m.responses)-1], nil
	}
	resp := m.responses[m.index]
	m.index++
	return resp, nil
}

func TestCoordinator_Cleanup(t *testing.T) {
	c := NewCoordinator()
	
	tempDir, err := c.setupWorkspace()
	if err != nil {
		t.Fatalf("Failed to setup workspace: %v", err)
	}

	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		t.Errorf("Temp dir was not created: %s", tempDir)
	}

	err = c.cleanup(tempDir)
	if err != nil {
		t.Fatalf("Failed to cleanup workspace: %v", err)
	}

	if _, err := os.Stat(tempDir); !os.IsNotExist(err) {
		t.Errorf("Temp dir still exists after cleanup: %s", tempDir)
	}
}

func TestCoordinator_WaitingLoop(t *testing.T) {
	mock := &mockPlayer{
		responses: []*client.PlayerResponse{
			{
				PlayabilityStatus: struct {
					Status string `json:"status"`
					Reason string `json:"reason"`
				}{
					Status: "LIVE_STREAM_OFFLINE",
					Reason: "Starts soon",
				},
			},
			{
				PlayabilityStatus: struct {
					Status string `json:"status"`
					Reason string `json:"reason"`
				}{
					Status: "OK",
				},
				StreamingData: struct {
					HlsManifestUrl  string          `json:"hlsManifestUrl"`
					AdaptiveFormats []client.Format `json:"adaptiveFormats"`
				}{
					HlsManifestUrl: "http://example.com/live.m3u8",
				},
			},
		},
	}

	c := NewCoordinator()
	c.Player = mock
	
	// We need to use a shorter interval for testing or just mock time.After.
	// For now, I'll just check if it enters the loop.
	// Actually, the 30s delay is hardcoded. I should probably make it configurable.
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Use a dummy URL that won't fail ExtractVideoID
	url := "https://youtube.com/watch?v=scheduled"
	
	// We'll run in a goroutine and cancel after it hits the first response
	done := make(chan error)
	go func() {
		done <- c.Coordinate(ctx, url, "output.mkv", "")
	}()

	// Wait a bit for it to poll the first response
	time.Sleep(100 * time.Millisecond)
	cancel() // Interrupt the 30s wait

	err := <-done
	if err != nil && err != context.Canceled {
		t.Errorf("Expected context.Canceled, got %v", err)
	}

	if mock.index == 0 {
		t.Error("Expected coordinator to poll at least once")
	}
}
