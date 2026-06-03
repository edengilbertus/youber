package client

import (
	"net/url"
	"strconv"
	"strings"
)

// SelectBestDASHBaseURL picks the highest-quality video-only adaptive format
// and returns its base URL with the &sq= param stripped (DASHStream will add it).
func SelectBestDASHBaseURL(formats []Format, preferredQuality string) string {
	if len(formats) == 0 {
		return ""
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

	if preferredQuality != "" {
		for _, f := range videoFormats {
			if f.QualityLabel == preferredQuality && f.URL != "" {
				return stripSQParam(f.URL)
			}
		}
	}

	best := videoFormats[0]
	for _, f := range videoFormats[1:] {
		if f.Bitrate > best.Bitrate && f.URL != "" {
			best = f
		}
	}

	if best.URL == "" {
		return ""
	}
	return stripSQParam(best.URL)
}

// ExtractSequenceNumber reads the &sq=N query parameter from a YouTube
// videoplayback URL and returns N. Returns 0 if the param is absent or malformed.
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

// stripSQParam removes &sq=N from a URL so DASHStream can inject its own values.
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
