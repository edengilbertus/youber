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

func stripSQParam(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	q := u.Query()
	q.Del("sq")
	u.RawQuery = q.Encode()
	return u.String()
}
