package muxer

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// lookupPath is a variable so it can be mocked in tests
var lookupPath = exec.LookPath

// execCommand is a variable so it can be mocked in tests
var execCommand = exec.Command

type FFmpegError struct {
	Err    error
	Output string
}

func (e *FFmpegError) Error() string {
	return fmt.Sprintf("ffmpeg failed: %v\nOutput: %s", e.Err, e.Output)
}

func (e *FFmpegError) Unwrap() error {
	return e.Err
}

func CheckFFmpeg() error {

	path, err := lookupPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("ffmpeg not found in system path: %w", err)
	}
	fmt.Printf("FFmpeg found at: %s\n", path)
	return nil
}

func ConcatSegments(segments []string, outputFile string) error {
	listFile, err := os.CreateTemp("", "youber-concat-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(listFile.Name())

	var sb strings.Builder
	for _, s := range segments {
		sb.WriteString(fmt.Sprintf("file '%s'\n", s))
	}

	if _, err := listFile.WriteString(sb.String()); err != nil {
		return err
	}
	listFile.Close()

	args := []string{
		"-f", "concat",
		"-safe", "0",
		"-i", listFile.Name(),
		"-c", "copy",
		"-y", // overwrite output
		outputFile,
	}

	cmd := execCommand("ffmpeg", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return &FFmpegError{Err: err, Output: string(out)}
	}

	return nil
}

func MergeStreams(videoFile, audioFile, outputFile string) error {
	args := []string{
		"-i", videoFile,
		"-i", audioFile,
		"-c", "copy",
		"-y",
		outputFile,
	}

	cmd := execCommand("ffmpeg", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return &FFmpegError{Err: err, Output: string(out)}
	}

	return nil
}
