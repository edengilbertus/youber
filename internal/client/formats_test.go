package client

import "testing"

func TestSelectBestFormat(t *testing.T) {
	formats := []Format{
		{Height: 720, Bitrate: 2500000, QualityLabel: "720p"},
		{Height: 1080, Bitrate: 4500000, QualityLabel: "1080p"},
		{Height: 480, Bitrate: 1000000, QualityLabel: "480p"},
	}

	best := SelectBestFormat(formats)
	if best.Height != 1080 {
		t.Errorf("Expected height 1080, got %d", best.Height)
	}
}

func TestSelectFormatByQuality(t *testing.T) {
	formats := []Format{
		{Height: 720, Bitrate: 2500000, QualityLabel: "720p"},
		{Height: 1080, Bitrate: 4500000, QualityLabel: "1080p"},
	}

	cases := []struct {
		quality  string
		expected int
	}{
		{"720p", 720},
		{"1080p", 1080},
		{"4k", 1080}, // Fallback to best if not found
	}

	for _, c := range cases {
		selected := SelectFormatByQuality(formats, c.quality)
		if selected.Height != c.expected {
			t.Errorf("For quality %s, expected height %d, got %d", c.quality, c.expected, selected.Height)
		}
	}
}
