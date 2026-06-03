package tui

import (
	"testing"
	tea "github.com/charmbracelet/bubbletea"
)

func TestModelStateTransitions(t *testing.T) {
	m := NewModel()
	
	if m.state != StateInitializing {
		t.Errorf("Expected initial state to be StateInitializing, got %v", m.state)
	}

	var next tea.Model
	next, _ = m.Update(StateMsg(StateDownloading))
	m = next.(Model)
	if m.state != StateDownloading {
		t.Errorf("Expected state to be StateDownloading, got %v", m.state)
	}

	next, _ = m.Update(ProgressMsg(5))
	m = next.(Model)
	if m.segments != 5 {
		t.Errorf("Expected 5 segments downloaded, got %d", m.segments)
	}

	next, _ = m.Update(StateMsg(StateMuxing))
	m = next.(Model)
	if m.state != StateMuxing {
		t.Errorf("Expected state to be StateMuxing, got %v", m.state)
	}
	
	next, _ = m.Update(StateMsg(StateDone))
	m = next.(Model)
	if m.state != StateDone {
		t.Errorf("Expected state to be StateDone, got %v", m.state)
	}
}
