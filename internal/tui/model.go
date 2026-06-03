package tui

import (
	"fmt"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// AppState represents the current phase of the download pipeline.
type AppState int

const (
	StateInitializing AppState = iota // Resolving stream & API polling
	StateWaiting                      // Stream offline; waiting for it to go live
	StateDownloading                  // Actively downloading segments
	StateMuxing                       // FFmpeg mux phase
	StateDone                         // Finished successfully
	StateError                        // Unrecoverable error
)

// StateMsg transitions the model to a new AppState.
// Transitioning also clears any transient status subtitle.
type StateMsg AppState

// StatusMsg updates the status subtitle displayed under the current spinner.
// It does not change the AppState.
type StatusMsg string

// ErrorMsg signals that an unrecoverable error has occurred.
type ErrorMsg struct{ Err error }

// ProgressMsg carries the running count of downloaded segments, bytes, and speed.
type ProgressMsg struct {
	Segments int
	Bytes    int64
	SpeedBps float64
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#FF0000")).
			Padding(0, 1).
			MarginBottom(1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575"))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF4444"))
)

// Model is the Bubbletea model for the YOUBER TUI.
type Model struct {
	state    AppState
	status   string // transient subtitle shown under spinner
	err      error
	spinner  spinner.Model
	progress     progress.Model
	progressInfo ProgressMsg
}

// NewModel returns a Model in the StateInitializing state.
func NewModel() Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return Model{
		state:    StateInitializing,
		spinner:  s,
		progress: progress.New(progress.WithDefaultGradient()),
	}
}

// Init starts the spinner ticker.
func (m Model) Init() tea.Cmd {
	return m.spinner.Tick
}

// Update handles incoming messages and returns the updated model.
// The program lifecycle is controlled entirely by the Coordinator via
// tea.Program.Quit(), so no message type here issues tea.Quit on its own.
// This prevents send-to-stopped-program races.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case StateMsg:
		m.state = AppState(msg)
		m.status = "" // clear subtitle on state transition
	case StatusMsg:
		m.status = string(msg)
	case ProgressMsg:
		m.progressInfo = msg
	case ErrorMsg:
		m.err = msg.Err
		m.state = StateError
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}


// View renders the current TUI state to a string.
func (m Model) View() string {
	s := titleStyle.Render("YOUBER") + "\n"

	if m.err != nil {
		s += errorStyle.Render(fmt.Sprintf("Error: %v", m.err)) + "\n"
		return s
	}

	switch m.state {
	case StateInitializing:
		s += fmt.Sprintf("%s %s\n", m.spinner.View(), statusStyle.Render("Resolving stream…"))
		if m.status != "" {
			s += dimStyle.Render("  "+m.status) + "\n"
		}
	case StateWaiting:
		s += fmt.Sprintf("%s %s\n", m.spinner.View(), statusStyle.Render("Waiting for stream to begin…"))
		if m.status != "" {
			s += dimStyle.Render("  "+m.status) + "\n"
		}
	case StateDownloading:
		s += statusStyle.Render("Downloading…") + "\n"
		s += formatProgress(m.progressInfo)
	case StateMuxing:
		s += fmt.Sprintf("%s %s\n", m.spinner.View(), statusStyle.Render("Muxing…"))
	case StateDone:
		s += statusStyle.Render("✓ Download complete!") + "\n"
		if m.status != "" {
			s += dimStyle.Render("  "+m.status) + "\n"
		}
	case StateError:
		s += errorStyle.Render("Download failed.") + "\n"
	}

	return s
}
