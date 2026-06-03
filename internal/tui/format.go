package tui

import (
	"fmt"
	"time"
)

func formatProgress(msg ProgressMsg) string {
	mb := float64(msg.Bytes) / (1024 * 1024)
	mbps := msg.SpeedBps / (1024 * 1024)
	
	// YouTube live DASH segments are typically exactly 2.0 seconds long.
	dur := time.Duration(msg.Segments * 2) * time.Second
	durStr := fmt.Sprintf("%02d:%02d:%02d", int(dur.Hours()), int(dur.Minutes())%60, int(dur.Seconds())%60)
	
	return dimStyle.Render(fmt.Sprintf("  Downloaded %d segments [%s] (%.2f MB) @ %.2f MB/s", msg.Segments, durStr, mb, mbps))
}
