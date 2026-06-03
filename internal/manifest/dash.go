package manifest

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// GenerateDASHSegmentURL appends the sq=N parameter to the base URL
func GenerateDASHSegmentURL(baseURL string, sequence int) string {
	sep := "&"
	if !strings.Contains(baseURL, "?") {
		sep = "?"
	}
	return fmt.Sprintf("%s%ssq=%d", baseURL, sep, sequence)
}

// DASHSeekFromStart probes for historical DASH segments that preceded the current live edge.
func DASHSeekFromStart(ctx context.Context, client *http.Client, baseURL string, firstSeq int) []string {
	if firstSeq <= 0 || baseURL == "" {
		return nil
	}

	earliest := dashBinarySearchEarliest(ctx, client, baseURL, 0, firstSeq-1)
	if earliest < 0 {
		return nil
	}

	urls := make([]string, 0, firstSeq-earliest)
	for i := earliest; i < firstSeq; i++ {
		urls = append(urls, GenerateDASHSegmentURL(baseURL, i))
	}
	return urls
}

func dashBinarySearchEarliest(ctx context.Context, client *http.Client, baseURL string, low, high int) int {
	result := -1
	for low <= high {
		mid := (low + high) / 2
		if probeSegment(ctx, client, GenerateDASHSegmentURL(baseURL, mid)) {
			result = mid
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return result
}

// DASHPoller polls for new segments by incrementing sq=N instead of fetching a manifest.
type DASHPoller struct {
	BaseURL     string
	Interval    time.Duration
	OnUpdate    func(segmentURL string)
	client      *http.Client
	currentSeq  int
	missCount   int
	maxMisses   int
	done        chan struct{}
	doneOnce    sync.Once
	mu          sync.RWMutex
}

// NewDASHPoller creates a new poller that probes for DASH segments starting at startSeq.
// It fires onUpdate for every successfully discovered segment, and closes its Done
// channel when it encounters maxMisses consecutive HTTP errors.
func NewDASHPoller(baseURL string, startSeq int, interval time.Duration, onUpdate func(url string)) *DASHPoller {
	return &DASHPoller{
		BaseURL:    baseURL,
		Interval:   interval,
		OnUpdate:   onUpdate,
		client:     &http.Client{Timeout: 10 * time.Second},
		currentSeq: startSeq,
		maxMisses:  60, // Wait up to 2 minutes (60 * 2s interval) at the live edge before giving up
		done:       make(chan struct{}),
	}
}

func (p *DASHPoller) Done() <-chan struct{} {
	return p.done
}

func (p *DASHPoller) Start() func() {
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(p.Interval)
		defer ticker.Stop()

		p.poll()
		for {
			select {
			case <-ticker.C:
				p.poll()
			case <-stop:
				return
			}
		}
	}()

	return func() {
		close(stop)
	}
}

func (p *DASHPoller) poll() {
	if p.missCount >= p.maxMisses {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for {
		p.mu.RLock()
		url := GenerateDASHSegmentURL(p.BaseURL, p.currentSeq)
		p.mu.RUnlock()
		
		if probeSegment(ctx, p.client, url) {
			p.missCount = 0
			if p.OnUpdate != nil {
				p.OnUpdate(url)
			}
			p.currentSeq++
		} else {
			p.missCount++
			if p.missCount >= p.maxMisses {
				p.doneOnce.Do(func() { close(p.done) })
			}
			break
		}
	}
}

// UpdateBaseURL dynamically updates the poller's base URL (e.g., when a live stream's manifest URL rotates or expires).
func (p *DASHPoller) UpdateBaseURL(newURL string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.BaseURL = newURL
}
