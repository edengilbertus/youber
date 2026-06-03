package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestModelStateTransitions(t *testing.T) {
	m := NewModel()

	if m.state != StateInitializing {
		t.Errorf("expected initial state StateInitializing, got %v", m.state)
	}

	var next tea.Model
	next, _ = m.Update(StateMsg(StateDownloading))
	m = next.(Model)
	if m.state != StateDownloading {
		t.Errorf("expected StateDownloading, got %v", m.state)
	}

	next, _ = m.Update(ProgressMsg{Segments: 5, Bytes: 1024, SpeedBps: 100})
	m = next.(Model)
	if m.progressInfo.Segments != 5 {
		t.Errorf("expected 5 segments, got %d", m.progressInfo.Segments)
	}

	next, _ = m.Update(StateMsg(StateMuxing))
	m = next.(Model)
	if m.state != StateMuxing {
		t.Errorf("expected StateMuxing, got %v", m.state)
	}

	next, _ = m.Update(StateMsg(StateDone))
	m = next.(Model)
	if m.state != StateDone {
		t.Errorf("expected StateDone, got %v", m.state)
	}
}

func TestModelWaitingState(t *testing.T) {
	m := NewModel()

	// Transition to waiting with a status message.
	var next tea.Model
	next, _ = m.Update(StateMsg(StateWaiting))
	m = next.(Model)
	if m.state != StateWaiting {
		t.Errorf("expected StateWaiting, got %v", m.state)
	}

	next, _ = m.Update(StatusMsg("Stream offline. Starting soon."))
	m = next.(Model)
	if m.status != "Stream offline. Starting soon." {
		t.Errorf("expected status to be set, got %q", m.status)
	}

	view := m.View()
	if !strings.Contains(view, "Waiting") {
		t.Errorf("expected View() to contain 'Waiting', got: %s", view)
	}
	if !strings.Contains(view, "Starting soon") {
		t.Errorf("expected View() to contain status text, got: %s", view)
	}

	// Transitioning state should clear status.
	next, _ = m.Update(StateMsg(StateDownloading))
	m = next.(Model)
	if m.status != "" {
		t.Errorf("expected status to be cleared on state transition, got %q", m.status)
	}
}

func TestModelStatusMsg(t *testing.T) {
	m := NewModel()

	var next tea.Model
	next, _ = m.Update(StatusMsg("Retrying after network error…"))
	m = next.(Model)
	if m.status != "Retrying after network error…" {
		t.Errorf("expected status to be set, got %q", m.status)
	}

	view := m.View()
	if !strings.Contains(view, "Retrying") {
		t.Errorf("expected View() to show status subtitle, got: %s", view)
	}
}

func TestModelErrorMsg(t *testing.T) {
	m := NewModel()
	err := errors.New("ffmpeg not found")

	var next tea.Model
	next, _ = m.Update(ErrorMsg{Err: err})
	m = next.(Model)
	if m.state != StateError {
		t.Errorf("expected StateError, got %v", m.state)
	}

	view := m.View()
	if !strings.Contains(view, "ffmpeg not found") {
		t.Errorf("expected View() to show error, got: %s", view)
	}
}
