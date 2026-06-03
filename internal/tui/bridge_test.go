package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestProgressBridge(t *testing.T) {
	// Run the program headlessly so prog.Send() has a reader for its channel.
	program := tea.NewProgram(NewModel(), tea.WithInput(nil), tea.WithoutRenderer())

	done := make(chan struct{})
	go func() {
		defer close(done)
		program.Run() //nolint:errcheck
	}()

	bridge := NewProgressBridge(program)
	bridge.OnProgress(1, 1024) // must not block or panic

	if bridge == nil {
		t.Fatal("Expected bridge to not be nil")
	}

	program.Quit()
	<-done
}
