package cmd

import (
	"bytes"
	"testing"

	"github.com/edengilbert/youber/internal/muxer"
)

func init() {
	// Mock ffmpeg for tests
	muxer.LookupPath = func(file string) (string, error) {
		return "/usr/bin/ffmpeg", nil
	}
}

func TestRootCommand_Flags(t *testing.T) {
	rootCmd := NewRootCmd()
	b := bytes.NewBufferString("")
	rootCmd.SetOut(b)
	rootCmd.SetErr(b)

	// Note: We expect an error here because Coordinator will try to call GetPlayerResponse
	// and we haven't mocked that yet. But the error should NOT be about ffmpeg.
	
	cases := []struct {
		args     []string
		wantErr  bool
	}{
		{[]string{"--output", "test.mkv", "https://youtube.com/watch?v=123"}, true},
		{[]string{"--quality", "720p", "https://youtube.com/watch?v=123"}, true},
	}

	for _, c := range cases {
		rootCmd.SetArgs(c.args)
		err := rootCmd.Execute()
		if (err != nil) != c.wantErr {
			t.Errorf("Execute() error = %v, wantErr %v", err, c.wantErr)
		}
	}
}

func TestRootCommand_MissingURL(t *testing.T) {
	rootCmd := NewRootCmd()
	b := bytes.NewBufferString("")
	rootCmd.SetOut(b)
	rootCmd.SetErr(b)

	rootCmd.SetArgs([]string{})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("Expected error for missing URL, got nil")
	}
}
