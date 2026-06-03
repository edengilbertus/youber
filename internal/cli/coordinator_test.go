package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/edengilbert/youber/internal/client"
	"github.com/edengilbert/youber/internal/muxer"
)

func init() {
	muxer.LookupPath = func(file string) (string, error) {
		return "/usr/bin/ffmpeg", nil
	}
	muxer.ConcatSegments = func(segments []string, outputFile string) error {
		return nil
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
	if resp == nil {
		m.index++
		return nil, fmt.Errorf("transient network error")
	}
	m.index++
	return resp, nil
}

func TestCoordinator_Cleanup(t *testing.T) {
	c := NewCoordinator()
	c.WorkspaceBaseDir = t.TempDir()

	tempDir, err := c.setupWorkspace()
	if err != nil {
		t.Fatalf("Failed to setup workspace: %v", err)
	}

	// Verify tempDir is inside WorkspaceBaseDir and has the expected prefix.
	if tempDir == "" || filepath.Base(tempDir)[:11] != "youber-tmp-" {
		t.Errorf("Temp dir %s does not match expected prefix", tempDir)
	}

	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		t.Errorf("Temp dir was not created: %s", tempDir)
	}

	err = c.cleanup(tempDir, true) // success=true should delete
	if err != nil {
		t.Fatalf("Failed to cleanup workspace: %v", err)
	}

	if _, err := os.Stat(tempDir); !os.IsNotExist(err) {
		t.Errorf("Temp dir still exists after successful cleanup: %s", tempDir)
	}
}

func TestCoordinator_Cleanup_Conditional(t *testing.T) {
	c := NewCoordinator()
	c.WorkspaceBaseDir = t.TempDir()

	tempDir, err := c.setupWorkspace()
	if err != nil {
		t.Fatalf("Failed to setup workspace: %v", err)
	}

	err = c.cleanup(tempDir, false) // success=false should keep
	if err != nil {
		t.Fatalf("Failed to cleanup workspace: %v", err)
	}

	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		t.Errorf("Temp dir was deleted after failed cleanup: %s", tempDir)
	}
	// t.TempDir() cleans up automatically; no explicit RemoveAll needed.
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
	c.SkipDownload = true
	c.PollInterval = 1 * time.Millisecond
	c.WorkspaceBaseDir = t.TempDir()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	url := "https://youtube.com/watch?v=scheduled"

	// We'll run and it should complete fast since PollInterval is 1ms
	err := c.Coordinate(ctx, url, "output.mkv", "")
	if err != nil {
		t.Errorf("Expected coordinator to complete, got %v", err)
	}

	if mock.index != 2 {
		t.Errorf("Expected 2 polls, got %d", mock.index)
	}
}

func TestCoordinator_ErrorResilience(t *testing.T) {
	mock := &mockPlayer{
		responses: []*client.PlayerResponse{
			nil, // Error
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
	c.SkipDownload = true
	c.RetryInterval = 1 * time.Millisecond
	c.WorkspaceBaseDir = t.TempDir()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := c.Coordinate(ctx, "https://youtube.com/watch?v=resilient", "output.mkv", "")
	if err != nil {
		t.Errorf("Expected coordinator to recover from error, got %v", err)
	}

	if mock.index != 2 {
		t.Errorf("Expected 2 polls, got %d", mock.index)
	}
}

func TestCoordinator_TerminalStatus(t *testing.T) {
	mock := &mockPlayer{
		responses: []*client.PlayerResponse{
			{
				PlayabilityStatus: struct {
					Status string `json:"status"`
					Reason string `json:"reason"`
				}{
					Status: "ERROR",
					Reason: "This video is private",
				},
			},
		},
	}

	c := NewCoordinator()
	c.Player = mock
	c.SkipDownload = true
	c.WorkspaceBaseDir = t.TempDir()

	err := c.Coordinate(context.Background(), "https://youtube.com/watch?v=terminal", "output.mkv", "")
	if err == nil {
		t.Error("Expected error for terminal status, got nil")
	}
}

func TestCoordinator_Muxing(t *testing.T) {
	mock := &mockPlayer{
		responses: []*client.PlayerResponse{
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
	c.SkipDownload = true
	c.WorkspaceBaseDir = t.TempDir()

	// Override the global mock for this test.
	muxerCalled := false
	originalConcat := muxer.ConcatSegments
	defer func() { muxer.ConcatSegments = originalConcat }()
	muxer.ConcatSegments = func(segments []string, outputFile string) error {
		muxerCalled = true
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := c.Coordinate(ctx, "https://youtube.com/watch?v=mux", "output.mkv", "")
	if err != nil {
		t.Errorf("Expected coordinator to complete, got %v", err)
	}

	if !muxerCalled {
		t.Error("Expected muxer.ConcatSegments to be called")
	}
}

func TestCoordinator_DownloadSync(t *testing.T) {
	mock := &mockPlayer{
		responses: []*client.PlayerResponse{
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
	c.SkipDownload = true
	c.WorkspaceBaseDir = t.TempDir()

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error)
	go func() {
		// This should block until ctx is cancelled.
		done <- c.Coordinate(ctx, "https://youtube.com/watch?v=sync", "output.mkv", "")
	}()

	select {
	case <-done:
		t.Error("Coordinator returned immediately, expected it to wait for context cancellation or stream end")
		cancel()
	case <-time.After(50 * time.Millisecond):
		// It blocked correctly. Now cancel.
		cancel()
		err := <-done
		if err != nil && err != context.Canceled {
			t.Errorf("Expected context.Canceled or nil, got %v", err)
		}
	}
}
