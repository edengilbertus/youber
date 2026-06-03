package tui

import "fmt"

func formatProgress(segments int) string {
	return fmt.Sprintf("Downloaded %d segments", segments)
}
