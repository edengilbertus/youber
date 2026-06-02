package manifest

import "testing"

func TestParseHLS(t *testing.T) {
	content := `#EXTM3U
#EXT-X-VERSION:3
#EXT-X-TARGETDURATION:5
#EXT-X-MEDIA-SEQUENCE:0
#EXTINF:5.000,
http://example.com/seg0.ts
#EXTINF:5.000,
http://example.com/seg1.ts`

	m, err := Parse(content)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if m.Sequence != 0 {
		t.Errorf("Expected sequence 0, got %d", m.Sequence)
	}

	if len(m.Segments) != 2 {
		t.Errorf("Expected 2 segments, got %d", len(m.Segments))
	}

	if m.Segments[0] != "http://example.com/seg0.ts" {
		t.Errorf("Expected segment 0 URL http://example.com/seg0.ts, got %s", m.Segments[0])
	}
}

func TestParseHLS_EndList(t *testing.T) {
	content := `#EXTM3U
#EXT-X-MEDIA-SEQUENCE:0
http://example.com/seg0.ts
#EXT-X-ENDLIST`

	m, err := Parse(content)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !m.IsEnd {
		t.Error("Expected IsEnd to be true")
	}
}
