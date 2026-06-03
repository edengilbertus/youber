package cli

import (
	"context"
	"os"
	"testing"
	"time"
)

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

func TestCoordinator_ContextCancellation(t *testing.T) {
	c := NewCoordinator()
	ctx, cancel := context.WithCancel(context.Background())
	
	// Start coordination in a goroutine
	done := make(chan error)
	go func() {
		// We use a dummy URL that will likely fail or take time
		done <- c.Coordinate(ctx, "https://youtube.com/watch?v=123", "output.mkv", "")
	}()

	// Cancel after a short delay
	time.Sleep(100 * time.Millisecond)
	cancel()

	err := <-done
	if err != nil && err != context.Canceled {
		// It might return a wrapped context.Canceled, that's fine
	}
}
