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
	muxer.ConcatSegments = func(segments []string, outputFile string, metadata map[string]string) error {
		return nil
	}
}

// mockPlayer implements client.InnertubeClient for testing.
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

// okResp is a convenience helper for a playable-stream player response.
func okResp(manifestURL string) *client.PlayerResponse {
	return &client.PlayerResponse{
		PlayabilityStatus: struct {
			Status string `json:"status"`
			Reason string `json:"reason"`
		}{Status: "OK"},
		StreamingData: struct {
			HlsManifestUrl  string          `json:"hlsManifestUrl"`
			AdaptiveFormats []client.Format `json:"adaptiveFormats"`
		}{HlsManifestUrl: manifestURL},
		VideoDetails: struct {
			VideoID          string `json:"videoId"`
			Title            string `json:"title"`
			IsLive           bool   `json:"isLive"`
			Author           string `json:"author"`
			ShortDescription string `json:"shortDescription"`
		}{IsLive: true, Title: "Test Stream"},
	}
}

// newTestCoordinator returns a Coordinator wired for unit tests:
// no actual downloads, no sq=0 seek, temp dirs isolated to t.TempDir().
func newTestCoordinator(t *testing.T, player *mockPlayer) *Coordinator {
	t.Helper()
	return &Coordinator{
		Player:           player,
		PollInterval:     time.Millisecond,
		RetryInterval:    time.Millisecond,
		SkipDownload:     true,
		SkipSeek:         true,
		WorkspaceBaseDir: t.TempDir(),
	}
}

// ── Workspace ──────────────────────────────────────────────────────────────

func TestCoordinator_Cleanup(t *testing.T) {
	c := &Coordinator{WorkspaceBaseDir: t.TempDir()}

	tempDir, err := c.setupWorkspace()
	if err != nil {
		t.Fatalf("setupWorkspace: %v", err)
	}
	if filepath.Base(tempDir)[:11] != "youber-tmp-" {
		t.Errorf("unexpected temp dir name: %s", tempDir)
	}

	if err := c.cleanup(tempDir, true); err != nil {
		t.Fatalf("cleanup(success=true): %v", err)
	}
	if _, err := os.Stat(tempDir); !os.IsNotExist(err) {
		t.Error("temp dir still exists after successful cleanup")
	}
}

func TestCoordinator_Cleanup_PreservesOnFailure(t *testing.T) {
	c := &Coordinator{WorkspaceBaseDir: t.TempDir()}

	tempDir, err := c.setupWorkspace()
	if err != nil {
		t.Fatalf("setupWorkspace: %v", err)
	}

	if err := c.cleanup(tempDir, false); err != nil {
		t.Fatalf("cleanup(success=false): %v", err)
	}
	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		t.Error("temp dir was deleted despite failure — expected it to be preserved")
	}
}

// ── API Polling loop ────────────────────────────────────────────────────────

func TestCoordinator_WaitingLoop(t *testing.T) {
	mock := &mockPlayer{responses: []*client.PlayerResponse{
		{
			PlayabilityStatus: struct {
				Status string `json:"status"`
				Reason string `json:"reason"`
			}{Status: "LIVE_STREAM_OFFLINE", Reason: "Starts soon"},
		},
		okResp("http://example.com/live.m3u8"),
	}}

	c := newTestCoordinator(t, mock)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	err := c.Coordinate(ctx, "https://youtube.com/watch?v=waiting", "out.mkv", "")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if mock.index != 2 {
		t.Errorf("expected 2 player polls, got %d", mock.index)
	}
}

func TestCoordinator_ErrorResilience(t *testing.T) {
	mock := &mockPlayer{responses: []*client.PlayerResponse{
		nil, // transient network error
		okResp("http://example.com/live.m3u8"),
	}}

	c := newTestCoordinator(t, mock)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	if err := c.Coordinate(ctx, "https://youtube.com/watch?v=resilient", "out.mkv", ""); err != nil {
		t.Errorf("expected recovery from transient error, got: %v", err)
	}
	if mock.index != 2 {
		t.Errorf("expected 2 player polls, got %d", mock.index)
	}
}

func TestCoordinator_TerminalStatus(t *testing.T) {
	mock := &mockPlayer{responses: []*client.PlayerResponse{{
		PlayabilityStatus: struct {
			Status string `json:"status"`
			Reason string `json:"reason"`
		}{Status: "ERROR", Reason: "This video is private"},
	}}}

	c := newTestCoordinator(t, mock)

	err := c.Coordinate(context.Background(), "https://youtube.com/watch?v=private", "out.mkv", "")
	if err == nil {
		t.Error("expected error for terminal status, got nil")
	}
}

// ── Muxing ─────────────────────────────────────────────────────────────────

func TestCoordinator_MuxerCalled(t *testing.T) {
	mock := &mockPlayer{responses: []*client.PlayerResponse{
		okResp("http://example.com/live.m3u8"),
	}}

	muxerCalled := false
	orig := muxer.ConcatSegments
	defer func() { muxer.ConcatSegments = orig }()
	muxer.ConcatSegments = func(segments []string, outputFile string, metadata map[string]string) error {
		muxerCalled = true
		return nil
	}

	c := newTestCoordinator(t, mock)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	if err := c.Coordinate(ctx, "https://youtube.com/watch?v=mux", "out.mkv", ""); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !muxerCalled {
		t.Error("expected muxer.ConcatSegments to be called")
	}
}

// ── Blocking behaviour ──────────────────────────────────────────────────────

func TestCoordinator_BlocksUntilCancelled(t *testing.T) {
	mock := &mockPlayer{responses: []*client.PlayerResponse{
		okResp("http://example.com/live.m3u8"),
	}}

	c := newTestCoordinator(t, mock)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- c.Coordinate(ctx, "https://youtube.com/watch?v=block", "out.mkv", "") }()

	select {
	case <-done:
		t.Error("coordinator returned immediately — expected it to block until cancelled")
		cancel()
	case <-time.After(60 * time.Millisecond):
		cancel()
		err := <-done
		if err != nil && err != context.Canceled {
			t.Errorf("expected nil or context.Canceled, got: %v", err)
		}
	}
}
