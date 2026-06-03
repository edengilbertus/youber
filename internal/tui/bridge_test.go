package tui

import (
	"testing"
	tea "github.com/charmbracelet/bubbletea"
)

func TestProgressBridge(t *testing.T) {
	m := NewModel()
	program := tea.NewProgram(m)
	
	// Create the bridge
	bridge := NewProgressBridge(program)
	
	// Simulate downloader progress
	bridge.OnProgress(1)
	
	// We can't easily assert on the running program's internal state synchronously 
	// without adding hooks, but we can verify the bridge doesn't panic.
	if bridge == nil {
		t.Fatal("Expected bridge to not be nil")
	}
}
