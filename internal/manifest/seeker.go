package manifest

import (
	"context"
	"net/http"
)

// SeekFromStart probes for historical HLS segments that preceded the current
// sliding window. It performs a binary search to efficiently locate the
// earliest segment still available on the CDN, then returns the full ordered
// list of segment URLs from that point up to (but not including) firstSeq.
//
// This implements the "download from absolute beginning" feature: even when
// joining a live stream mid-way, the tool retrieves every available segment
// from the earliest point in the CDN's history.
//
// urlTemplate is any segment URL from the manifest — the sq=N parameter is
// rewritten by GenerateSegmentURL for each probe. firstSeq is the sequence
// number of the first segment currently visible in the live manifest.
// Returns nil if no historical segments are available.
func SeekFromStart(ctx context.Context, client *http.Client, urlTemplate string, firstSeq int) []string {
	if firstSeq <= 0 || urlTemplate == "" {
		return nil
	}

	earliest := binarySearchEarliest(ctx, client, urlTemplate, 0, firstSeq-1)
	if earliest < 0 {
		return nil
	}

	urls := make([]string, 0, firstSeq-earliest)
	for i := earliest; i < firstSeq; i++ {
		urls = append(urls, GenerateSegmentURL(urlTemplate, i))
	}
	return urls
}

// binarySearchEarliest returns the lowest sequence number in [low, high] for
// which the CDN returns a successful response, or -1 if none are reachable.
// It assumes CDN availability is monotone: if sq=X is unavailable, sq<X is
// also unavailable (oldest segments are evicted first).
func binarySearchEarliest(ctx context.Context, client *http.Client, template string, low, high int) int {
	result := -1
	for low <= high {
		mid := (low + high) / 2
		if probeSegment(ctx, client, GenerateSegmentURL(template, mid)) {
			result = mid
			high = mid - 1 // try to find an even earlier segment
		} else {
			low = mid + 1 // this one is gone; try later
		}
	}
	return result
}

// probeSegment checks whether a segment exists on the CDN by requesting only
// the first byte (Range: bytes=0-0). This avoids downloading the full segment
// body during the seek phase. Returns true for HTTP 200 or 206.
func probeSegment(ctx context.Context, client *http.Client, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Range", "bytes=0-0")
	req.Header.Set("User-Agent", "com.google.android.youtube/19.44.34 (Linux; U; Android 14; en_US; Pixel 8 Pro)")
	req.Header.Set("Origin", "https://www.youtube.com")

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusPartialContent
}
