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

func TestPoller_Done(t *testing.T) {
	endManifest := `#EXTM3U
#EXT-X-MEDIA-SEQUENCE:0
http://example.com/seg0.ts
#EXT-X-ENDLIST`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(endManifest))
	}))
	defer server.Close()

	p := NewPoller(server.URL, 10*time.Millisecond, nil)
	stop := p.Start()
	defer stop()

	select {
	case <-p.Done():
		// Correct: Done closed when #EXT-X-ENDLIST detected.
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Timeout waiting for poller to signal stream end via Done()")
	}
}

func TestPoller_SeedSegments(t *testing.T) {
	// Manifest always returns the same two segments.
	body := `#EXTM3U
#EXT-X-MEDIA-SEQUENCE:0
http://example.com/seg0.ts
http://example.com/seg1.ts`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(body))
	}))
	defer server.Close()

	delivered := make(chan string, 10)
	p := NewPoller(server.URL, 10*time.Millisecond, func(m *Manifest) {
		for _, s := range m.Segments {
			delivered <- s
		}
	})

	// Pre-seed with both segments — the poller must not report them again.
	p.SeedSegments([]string{
		"http://example.com/seg0.ts",
		"http://example.com/seg1.ts",
	})

	stop := p.Start()
	defer stop()

	// Give the poller two poll intervals to fire; no segment should arrive.
	select {
	case seg := <-delivered:
		t.Errorf("poller delivered seeded segment %q — expected no delivery", seg)
	case <-time.After(100 * time.Millisecond):
		// Correct: nothing delivered.
	}
}
