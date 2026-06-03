package cli

import (
	"os"
	"testing"
)

func TestCoordinator_Cleanup(t *testing.T) {
	c := NewCoordinator()
	
	// Run a minimal coordination (we'll need to mock dependencies later)
	// For now, testing the temp dir lifecycle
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
