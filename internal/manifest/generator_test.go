package manifest

import "testing"

func TestGenerateSegmentURL(t *testing.T) {
	template := "http://example.com/videoplayback?id=123&sq=0&other=val"
	
	expected := "http://example.com/videoplayback?id=123&sq=5&other=val"
	got := GenerateSegmentURL(template, 5)
	
	if got != expected {
		t.Errorf("Expected %s, got %s", expected, got)
	}
}
