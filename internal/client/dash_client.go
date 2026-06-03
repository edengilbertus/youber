package client

import (
	"net/url"
	"strconv"
	"strings"
)

// SelectBestDASHVideo picks the highest-quality video-only adaptive format
// and returns its base URL (with &sq= stripped) and its current sequence number.
func SelectBestDASHVideo(formats []Format, preferredQuality string) (string, int) {
	if len(formats) == 0 {
		return "", 0
	}

	var videoFormats []Format
	for _, f := range formats {
		if strings.HasPrefix(f.MimeType, "video/") {
			videoFormats = append(videoFormats, f)
		}
	}
	if len(videoFormats) == 0 {
		videoFormats = formats
	}

	var bestURL string
	if preferredQuality != "" {
		for _, f := range videoFormats {
			if f.QualityLabel == preferredQuality && f.URL != "" {
				bestURL = f.URL
				break
			}
		}
	}

	if bestURL == "" {
		best := videoFormats[0]
		for _, f := range videoFormats[1:] {
			if f.Bitrate > best.Bitrate && f.URL != "" {
				best = f
			}
		}
		bestURL = best.URL
	}

	if bestURL == "" {
		return "", 0
	}
	
	seq := ExtractSequenceNumber(bestURL)
	return stripSQParam(bestURL), seq
}

// SelectBestDASHAudio picks the highest-quality audio-only adaptive format
// and returns its base URL (with &sq= stripped) and its current sequence number.
func SelectBestDASHAudio(formats []Format) (string, int) {
	if len(formats) == 0 {
		return "", 0
	}

	var audioFormats []Format
	for _, f := range formats {
		if strings.HasPrefix(f.MimeType, "audio/") {
			audioFormats = append(audioFormats, f)
		}
	}
	if len(audioFormats) == 0 {
		return "", 0
	}

	best := audioFormats[0]
	for _, f := range audioFormats[1:] {
		if f.Bitrate > best.Bitrate && f.URL != "" {
			best = f
		}
	}

	if best.URL == "" {
		return "", 0
	}
	
	seq := ExtractSequenceNumber(best.URL)
	return stripSQParam(best.URL), seq
}

func ExtractSequenceNumber(rawURL string) int {
	u, err := url.Parse(rawURL)
	if err != nil {
		return 0
	}
	sq := u.Query().Get("sq")
	if sq == "" {
		return 0
	}
	n, err := strconv.Atoi(sq)
	if err != nil {
		return 0
	}
	return n
}

// stripSQParam removes the &sq=N (or ?sq=N) parameter from a YouTube URL
// using string manipulation. We MUST NOT use url.Parse/Encode here because
// Go's url.Values.Encode() re-orders query parameters alphabetically,
// which invalidates YouTube's cryptographic URL signature → instant 403.
func stripSQParam(rawURL string) string {
	// Case 1: &sq=N (parameter in middle or at end)
	if idx := strings.Index(rawURL, "&sq="); idx >= 0 {
		// Find where this parameter ends (next & or end of string)
		rest := rawURL[idx+4:] // skip "&sq="
		if end := strings.Index(rest, "&"); end >= 0 {
			return rawURL[:idx] + rest[end:]
		}
		return rawURL[:idx] // sq was the last parameter
	}

	// Case 2: ?sq=N (first/only parameter)
	if idx := strings.Index(rawURL, "?sq="); idx >= 0 {
		rest := rawURL[idx+4:] // skip "?sq="
		if end := strings.Index(rest, "&"); end >= 0 {
			return rawURL[:idx] + "?" + rest[end+1:]
		}
		return rawURL[:idx] // sq was the only parameter
	}

	return rawURL // no sq param, return untouched
}
