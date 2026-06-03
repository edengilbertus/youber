package tui

import (
	"fmt"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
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
type ProgressMsg int // Number of segments downloaded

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
	state    AppState
	err      error
	spinner  spinner.Model
	progress progress.Model
	segments int
}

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

func (m Model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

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
	case ProgressMsg:
		m.segments = int(msg)
	case ErrorMsg:
		m.err = msg.Err
		m.state = StateError
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	s := titleStyle.Render("YOUBER") + "\n"

	if m.err != nil {
		s += errorStyle.Render(fmt.Sprintf("Error: %v", m.err)) + "\n"
		return s
	}

	switch m.state {
	case StateInitializing:
		s += fmt.Sprintf("%s %s", m.spinner.View(), statusStyle.Render("Resolving Stream..."))
	case StateDownloading:
		s += statusStyle.Render("Downloading...") + "\n"
		s += formatProgress(m.segments)
	case StateMuxing:
		s += fmt.Sprintf("%s %s", m.spinner.View(), statusStyle.Render("Muxing Video and Audio..."))
	case StateDone:
		s += statusStyle.Render("Download Complete!")
	}
	s += "\n"

	return s
}
