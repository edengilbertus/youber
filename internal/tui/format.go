package tui

import "fmt"

func formatProgress(msg ProgressMsg) string {
	mb := float64(msg.Bytes) / (1024 * 1024)
	mbps := msg.SpeedBps / (1024 * 1024)
	return fmt.Sprintf("Downloaded %d segments (%.2f MB) @ %.2f MB/s", msg.Segments, mb, mbps)
}
