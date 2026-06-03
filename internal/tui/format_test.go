package tui

import "testing"

func TestFormatProgress(t *testing.T) {
	expected := "Downloaded 5 segments"
	got := formatProgress(5)
	if got != expected {
		t.Errorf("Expected %q, got %q", expected, got)
	}
}
