package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

type ProgressBridge struct {
	program *tea.Program
	count   int
}

func NewProgressBridge(p *tea.Program) *ProgressBridge {
	return &ProgressBridge{
		program: p,
	}
}

func (b *ProgressBridge) OnProgress(id int) {
	b.count++
	b.program.Send(ProgressMsg(b.count))
}
