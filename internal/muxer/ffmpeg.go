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

// ConcatAndMergeDASH creates local HLS (.m3u8) playlists for the video and audio segments.
// By using HLS, we can leverage FFmpeg's native gap handling (#EXT-X-GAP) for dropped segments.
// This preserves the exact Presentation Time Stamps (PTS) of the segments and completely
// prevents video/audio desynchronization, even if video and audio chunks have different lengths.
func ConcatAndMergeDASH(videoSegments, audioSegments []string, outputFile string, metadata map[string]string) error {
	writeM3U8 := func(segments []string, prefix string) (string, error) {
		f, err := os.CreateTemp("", prefix)
		if err != nil {
			return "", err
		}
		
		var sb strings.Builder
		sb.WriteString("#EXTM3U\n")
		sb.WriteString("#EXT-X-VERSION:7\n")
		sb.WriteString("#EXT-X-TARGETDURATION:5\n") // Overestimate slightly to be safe
		sb.WriteString("#EXT-X-PLAYLIST-TYPE:VOD\n")
		
		for _, s := range segments {
			sb.WriteString("#EXTINF:2.000,\n") // Approximate chunk duration
			if _, err := os.Stat(s); err != nil {
				// The file is missing (dropped chunk).
				// We inject a GAP tag so FFmpeg advances the PTS and keeps tracks in sync!
				sb.WriteString("#EXT-X-GAP\n")
				sb.WriteString("missing.mp4\n") // Dummy filename required by HLS spec
			} else {
				absPath, _ := filepath.Abs(s)
				sb.WriteString(absPath + "\n")
			}
		}
		sb.WriteString("#EXT-X-ENDLIST\n")
		
		if _, err := f.WriteString(sb.String()); err != nil {
			f.Close()
			return "", err
		}
		f.Close()
		return f.Name(), nil
	}

	vidList, err := writeM3U8(videoSegments, "youber-vid-*.m3u8")
	if err != nil {
		return err
	}
	defer os.Remove(vidList)

	audList, err := writeM3U8(audioSegments, "youber-aud-*.m3u8")
	if err != nil {
		return err
	}
	defer os.Remove(audList)

	args := []string{
		"-allowed_extensions", "ALL",
		"-i", vidList,
		"-allowed_extensions", "ALL",
		"-i", audList,
		"-c", "copy",
		"-copyts",
		"-avoid_negative_ts", "make_zero",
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
