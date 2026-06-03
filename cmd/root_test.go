package cmd

import (
	"bytes"
	"testing"
)

func TestRootCommand_Flags(t *testing.T) {
	rootCmd := NewRootCmd()
	b := bytes.NewBufferString("")
	rootCmd.SetOut(b)
	rootCmd.SetErr(b)

	cases := []struct {
		args     []string
		expected string
	}{
		{[]string{"--output", "test.mkv", "https://youtube.com/watch?v=123"}, ""},
	}

	for _, c := range cases {
		rootCmd.SetArgs(c.args)
		err := rootCmd.Execute()
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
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
