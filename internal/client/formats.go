package client

import "strings"

func SelectBestFormat(formats []Format) Format {
	if len(formats) == 0 {
		return Format{}
	}

	best := formats[0]
	for _, f := range formats[1:] {
		if f.Height > best.Height {
			best = f
		} else if f.Height == best.Height && f.Bitrate > best.Bitrate {
			best = f
		}
	}
	return best
}

func SelectFormatByQuality(formats []Format, quality string) Format {
	if len(formats) == 0 {
		return Format{}
	}

	for _, f := range formats {
		if strings.Contains(strings.ToLower(f.QualityLabel), strings.ToLower(quality)) {
			return f
		}
	}

	// Fallback to best if not found
	return SelectBestFormat(formats)
}
