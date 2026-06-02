package muxer

import (
	"errors"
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
