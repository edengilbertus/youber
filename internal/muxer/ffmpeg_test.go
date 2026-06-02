package muxer

import (
	"errors"
	"os/exec"
	"testing"
)

func TestCheckFFmpeg(t *testing.T) {
	// Success case
	oldLookup := lookupPath
	defer func() { lookupPath = oldLookup }()
	
	lookupPath = func(file string) (string, error) {
		return "/usr/bin/ffmpeg", nil
	}

	err := CheckFFmpeg()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestCheckFFmpeg_Error(t *testing.T) {
	oldLookup := lookupPath
	defer func() { lookupPath = oldLookup }()
	
	lookupPath = func(file string) (string, error) {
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
	execCommand = func(name string, arg ...string) *exec.Cmd {
		lastArgs = append([]string{name}, arg...)
		return exec.Command("true") // just return a command that succeeds
	}
	defer func() { execCommand = exec.Command }()

	err := ConcatSegments(segments, outputFile)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify ffmpeg arguments
	// Expected: ffmpeg -f concat -safe 0 -i <listfile> -c copy <output>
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
