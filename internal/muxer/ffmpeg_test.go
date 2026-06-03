package muxer

import (
	"errors"
	"os/exec"
	"testing"
)

func TestCheckFFmpeg(t *testing.T) {
	// Success case
	oldLookup := LookupPath
	defer func() { LookupPath = oldLookup }()

	LookupPath = func(file string) (string, error) {
		return "/usr/bin/ffmpeg", nil
	}

	err := CheckFFmpeg()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestCheckFFmpeg_Error(t *testing.T) {
	oldLookup := LookupPath
	defer func() { LookupPath = oldLookup }()

	LookupPath = func(file string) (string, error) {
		return "", errors.New("not found")
	}

	err := CheckFFmpeg()
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

func TestConcatSegments(t *testing.T) {
	segments := []string{
		"/path/to/seg0.ts",
		"/path/to/seg1.ts",
	}
	outputFile := "/path/to/output.mkv"

	// Mock execCommand
	var lastArgs []string
	ExecCommand = func(name string, arg ...string) *exec.Cmd {
		lastArgs = append([]string{name}, arg...)
		return exec.Command("true")
	}
	defer func() { ExecCommand = exec.Command }()

	err := ConcatSegments(segments, outputFile, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	foundConcat := false
	for _, arg := range lastArgs {
		if arg == "concat" {
			foundConcat = true
			break
		}
	}
	if !foundConcat {
		t.Errorf("Expected ffmpeg concat command, got %v", lastArgs)
	}
}

func TestMergeStreams(t *testing.T) {
	videoFile := "/path/to/video.ts"
	audioFile := "/path/to/audio.m4a"
	outputFile := "/path/to/output.mkv"

	// Mock execCommand
	var lastArgs []string
	ExecCommand = func(name string, arg ...string) *exec.Cmd {
		lastArgs = append([]string{name}, arg...)
		return exec.Command("true")
	}
	defer func() { ExecCommand = exec.Command }()

	err := MergeStreams(videoFile, audioFile, outputFile, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	hasVideo := false
	hasAudio := false
	for _, arg := range lastArgs {
		if arg == videoFile {
			hasVideo = true
		}
		if arg == audioFile {
			hasAudio = true
		}
	}
	if !hasVideo || !hasAudio {
		t.Errorf("Expected both input files in ffmpeg command, got %v", lastArgs)
	}
}

func TestConcatSegments_Error(t *testing.T) {
	segments := []string{"/path/to/seg0.ts"}
	outputFile := "/path/to/output.mkv"

	ExecCommand = func(name string, arg ...string) *exec.Cmd {
		return exec.Command("false") // "false" command fails with non-zero exit code
	}
	defer func() { ExecCommand = exec.Command }()

	err := ConcatSegments(segments, outputFile, nil)
	var ffmpegErr *FFmpegError
	if !errors.As(err, &ffmpegErr) {
		t.Fatalf("Expected FFmpegError, got %T: %v", err, err)
	}
}

func TestMergeStreams_Error(t *testing.T) {
	ExecCommand = func(name string, arg ...string) *exec.Cmd {
		return exec.Command("false")
	}
	defer func() { ExecCommand = exec.Command }()


	err := MergeStreams("/path/to/video.ts", "/path/to/audio.m4a", "/path/to/output.mkv", nil)
	var ffmpegErr *FFmpegError
	if !errors.As(err, &ffmpegErr) {
		t.Fatalf("Expected FFmpegError, got %T: %v", err, err)
	}
}
