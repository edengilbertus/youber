package tui

import "testing"

func TestFormatProgress(t *testing.T) {
	msg := ProgressMsg{
		Segments: 15,
		Bytes:    1048576 * 10,       // 10 MB
		SpeedBps: 1048576 * 2.5, // 2.5 MB/s
	}

	result := formatProgress(msg)
	expected := "  Downloaded 15 segments [00:00:30] (10.00 MB) @ 2.50 MB/s"

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}
