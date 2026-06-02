package manifest

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPoller_Poll(t *testing.T) {
	manifest1 := `#EXTM3U
#EXT-X-MEDIA-SEQUENCE:0
http://example.com/seg0.ts
http://example.com/seg1.ts`

	manifest2 := `#EXTM3U
#EXT-X-MEDIA-SEQUENCE:0
http://example.com/seg0.ts
http://example.com/seg1.ts
http://example.com/seg2.ts`

	count := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if count == 0 {
			w.Write([]byte(manifest1))
		} else {
			w.Write([]byte(manifest2))
		}
		count++
	}))
	defer server.Close()

	foundSegments := make(chan string, 10)
	p := NewPoller(server.URL, 10*time.Millisecond, func(m *Manifest) {
		for _, s := range m.Segments {
			foundSegments <- s
		}
	})

	stop := p.Start()
	
	// Should find 2 segments immediately
	select {
	case <-foundSegments:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Timeout waiting for first segment")
	}
	select {
	case <-foundSegments:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Timeout waiting for second segment")
	}

	// Wait for next poll
	select {
	case s := <-foundSegments:
		if s != "http://example.com/seg2.ts" {
			t.Errorf("Expected seg2, got %s", s)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Timeout waiting for new segment from poll")
	}

	stop()
}
