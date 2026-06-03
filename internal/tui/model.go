package tui

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type AppState int

const (
	StateInitializing AppState = iota
	StateDownloading
	StateMuxing
	StateDone
	StateError
)

type StateMsg AppState
type ErrorMsg struct{ Err error }

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#FF0000")).
			Padding(0, 1).
			MarginBottom(1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575")).
			MarginBottom(1)
			
	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			MarginBottom(1)
)

type Model struct {
	state AppState
	err   error
}

func NewModel() Model {
	return Model{
		state: StateInitializing,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	case StateMsg:
		m.state = AppState(msg)
		if m.state == StateDone {
			return m, tea.Quit
		}
	case ErrorMsg:
		m.err = msg.Err
		m.state = StateError
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) View() string {
	s := titleStyle.Render("YOUBER") + "\n"

	if m.err != nil {
		s += errorStyle.Render(fmt.Sprintf("Error: %v", m.err)) + "\n"
		return s
	}

	switch m.state {
	case StateInitializing:
		s += statusStyle.Render("Resolving Stream...")
	case StateDownloading:
		s += statusStyle.Render("Downloading...")
	case StateMuxing:
		s += statusStyle.Render("Muxing Video and Audio...")
	case StateDone:
		s += statusStyle.Render("Download Complete!")
	}
	s += "\n"

	return s
}
