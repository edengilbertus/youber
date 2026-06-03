package muxer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var LookupPath = exec.LookPath

// ExecCommand is a variable so it can be mocked in tests
var ExecCommand = exec.Command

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
	_, err := LookupPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("ffmpeg not found in system path: %w", err)
	}
	return nil
}

var ConcatSegments = func(segments []string, outputFile string, metadata map[string]string) error {
	listFile, err := os.CreateTemp("", "youber-concat-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(listFile.Name())

	var sb strings.Builder
	for _, s := range segments {
		absPath, err := filepath.Abs(s)
		if err != nil {
			absPath = s
		}
		sb.WriteString(fmt.Sprintf("file '%s'\n", absPath))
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
	}

	for k, v := range metadata {
		args = append(args, "-metadata", fmt.Sprintf("%s=%s", k, v))
	}

	args = append(args, "-y", outputFile)

	cmd := ExecCommand("ffmpeg", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return &FFmpegError{Err: err, Output: string(out)}
	}

	return nil
}

func MergeStreams(videoFile, audioFile, outputFile string, metadata map[string]string) error {
	userAgent := "com.google.ios.youtube/20.03.02 (iPhone16,2; U; CPU iOS 18_2_1 like Mac OS X;)"
	args := []string{
		"-user_agent", userAgent,
		"-i", videoFile,
		"-user_agent", userAgent,
		"-i", audioFile,
		"-c", "copy",
	}

	for k, v := range metadata {
		args = append(args, "-metadata", fmt.Sprintf("%s=%s", k, v))
	}

	args = append(args, "-y", outputFile)

	cmd := ExecCommand("ffmpeg", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return &FFmpegError{Err: err, Output: string(out)}
	}

	return nil
}

// ConcatAndMergeDASH concatenates video segments and audio segments in a single FFmpeg pass.
// This is critical for DASH live streams: if a video segment is dropped but the corresponding
// audio segment exists (or vice versa), concatenating them independently first will rewrite
// their presentation timestamps (PTS) and cause a permanent desync. Doing it in one command
// multiplexes them simultaneously, preserving original timestamps so dropped segments just
// result in a brief freeze rather than a desync skip.
func ConcatAndMergeDASH(videoSegments, audioSegments []string, outputFile string, metadata map[string]string) error {
	writeList := func(segments []string, prefix string) (string, error) {
		f, err := os.CreateTemp("", prefix)
		if err != nil {
			return "", err
		}
		var sb strings.Builder
		for _, s := range segments {
			absPath, _ := filepath.Abs(s)
			sb.WriteString(fmt.Sprintf("file '%s'\n", absPath))
		}
		if _, err := f.WriteString(sb.String()); err != nil {
			f.Close()
			return "", err
		}
		f.Close()
		return f.Name(), nil
	}

	vidList, err := writeList(videoSegments, "youber-vid-concat-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(vidList)

	audList, err := writeList(audioSegments, "youber-aud-concat-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(audList)

	args := []string{
		"-f", "concat", "-safe", "0", "-i", vidList,
		"-f", "concat", "-safe", "0", "-i", audList,
		"-c", "copy",
	}

	for k, v := range metadata {
		args = append(args, "-metadata", fmt.Sprintf("%s=%s", k, v))
	}
	args = append(args, "-y", outputFile)

	cmd := ExecCommand("ffmpeg", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return &FFmpegError{Err: err, Output: string(out)}
	}
	return nil
}
