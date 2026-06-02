package muxer

import (
	"fmt"
	"os/exec"
)

// lookupPath is a variable so it can be mocked in tests
var lookupPath = exec.LookPath

func CheckFFmpeg() error {
	path, err := lookupPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("ffmpeg not found in system path: %w", err)
	}
	fmt.Printf("FFmpeg found at: %s\n", path)
	return nil
}
