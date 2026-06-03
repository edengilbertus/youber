package tui

import (
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type ProgressBridge struct {
	program    *tea.Program
	count      int
	bytes      int64
	startTime  time.Time
	startMutex sync.Once
	mu         sync.Mutex
}

func NewProgressBridge(p *tea.Program) *ProgressBridge {
	return &ProgressBridge{
		program: p,
	}
}

func (b *ProgressBridge) OnProgress(id int, bytesWritten int64) {
	b.startMutex.Do(func() {
		b.startTime = time.Now()
	})

	b.mu.Lock()
	b.count++
	b.bytes += bytesWritten
	currentCount := b.count
	currentBytes := b.bytes
	b.mu.Unlock()

	elapsed := time.Since(b.startTime).Seconds()
	var speed float64
	if elapsed > 0 {
		speed = float64(currentBytes) / elapsed
	}

	b.program.Send(ProgressMsg{
		Segments: currentCount,
		Bytes:    currentBytes,
		SpeedBps: speed,
	})
}
