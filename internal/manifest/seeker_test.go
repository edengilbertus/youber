package manifest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// extractSQParam parses the sq=N value from a raw query string.
func extractSQParam(query string) int {
	for _, part := range strings.Split(query, "&") {
		if strings.HasPrefix(part, "sq=") {
			n, err := strconv.Atoi(strings.TrimPrefix(part, "sq="))
			if err == nil {
				return n
			}
		}
	}
	return -1
}

// TestSeekFromStart_AllAvailable verifies that when all segments exist on the
// CDN, SeekFromStart returns URLs for sq=0 through sq=firstSeq-1.
func TestSeekFromStart_AllAvailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPartialContent)
	}))
	defer server.Close()

	template := server.URL + "/videoplayback?sq=999&other=val"
	urls := SeekFromStart(context.Background(), &http.Client{}, template, 5)

	if len(urls) != 5 {
		t.Fatalf("expected 5 URLs (sq=0..4), got %d", len(urls))
	}
	for i, u := range urls {
		sq := extractSQParam(u[strings.Index(u, "?"):][1:])
		if sq != i {
			t.Errorf("url[%d]: expected sq=%d, got sq=%d in %s", i, i, sq, u)
		}
	}
}

// TestSeekFromStart_NoneAvailable verifies that when the CDN returns 404 for
// all probes, SeekFromStart returns nil.
func TestSeekFromStart_NoneAvailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	urls := SeekFromStart(context.Background(), &http.Client{}, server.URL+"/seg?sq=0", 10)
	if len(urls) != 0 {
		t.Errorf("expected 0 URLs, got %d", len(urls))
	}
}

// TestSeekFromStart_PartiallyAvailable verifies the binary search correctly
// identifies the earliest available segment when only a suffix is available.
func TestSeekFromStart_PartiallyAvailable(t *testing.T) {
	// Segments sq=0,1,2 are gone; sq=3..7 are still on CDN.
	const earliest = 3
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sq := extractSQParam(r.URL.RawQuery)
		if sq >= earliest {
			w.WriteHeader(http.StatusPartialContent)
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	urls := SeekFromStart(context.Background(), &http.Client{}, server.URL+"/seg?sq=0", 8)
	// Expected: sq=3,4,5,6,7 → 5 URLs.
	if len(urls) != 5 {
		t.Fatalf("expected 5 URLs (sq=3..7), got %d", len(urls))
	}
	if sq := extractSQParam(urls[0][strings.Index(urls[0], "?"):][1:]); sq != earliest {
		t.Errorf("first URL: expected sq=%d, got sq=%d", earliest, sq)
	}
}

// TestSeekFromStart_ZeroFirstSeq verifies that no probes are made when
// firstSeq is 0 (there is no history to seek).
func TestSeekFromStart_ZeroFirstSeq(t *testing.T) {
	urls := SeekFromStart(context.Background(), &http.Client{}, "http://example.com/seg?sq=0", 0)
	if len(urls) != 0 {
		t.Errorf("expected 0 URLs for firstSeq=0, got %d", len(urls))
	}
}

// TestSeekFromStart_EmptyTemplate verifies nil is returned for an empty template.
func TestSeekFromStart_EmptyTemplate(t *testing.T) {
	urls := SeekFromStart(context.Background(), &http.Client{}, "", 10)
	if len(urls) != 0 {
		t.Errorf("expected 0 URLs for empty template, got %d", len(urls))
	}
}
