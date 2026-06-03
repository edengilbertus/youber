package manifest

import (
	"io"
	"net/http"
	"sync"
	"time"
)

// Poller repeatedly fetches an HLS manifest and calls OnUpdate with any newly
// seen segments. It closes its Done() channel when #EXT-X-ENDLIST is detected.
type Poller struct {
	URL          string
	Interval     time.Duration
	OnUpdate     func(m *Manifest)
	client       *http.Client
	seenSegments map[string]bool
	done         chan struct{}
	doneOnce     sync.Once
}

// NewPoller creates a Poller that fetches the manifest at the given URL every
// interval and calls onUpdate with a manifest containing only new segments.
func NewPoller(url string, interval time.Duration, onUpdate func(m *Manifest)) *Poller {
	return &Poller{
		URL:          url,
		Interval:     interval,
		OnUpdate:     onUpdate,
		client:       &http.Client{Timeout: 10 * time.Second},
		seenSegments: make(map[string]bool),
		done:         make(chan struct{}),
	}
}

// Done returns a channel that is closed when the stream's #EXT-X-ENDLIST tag
// is received, signalling that no more segments will be added.
func (p *Poller) Done() <-chan struct{} {
	return p.done
}

// Start begins the polling loop in a background goroutine and returns a stop
// function. Call the returned function to stop the poller.
func (p *Poller) Start() func() {
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(p.Interval)
		defer ticker.Stop()

		// Initial poll so we don't wait a full interval before first fetch.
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

// poll fetches the manifest once, calls OnUpdate with any new segments, and
// closes the Done channel if the stream has ended.
func (p *Poller) poll() {
	resp, err := p.client.Get(p.URL)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	m, err := Parse(string(body))
	if err != nil {
		return
	}

	newManifest := &Manifest{
		Sequence: m.Sequence,
		IsEnd:    m.IsEnd,
	}

	for _, s := range m.Segments {
		if !p.seenSegments[s] {
			p.seenSegments[s] = true
			newManifest.Segments = append(newManifest.Segments, s)
		}
	}

	if len(newManifest.Segments) > 0 && p.OnUpdate != nil {
		p.OnUpdate(newManifest)
	}

	// Signal stream end exactly once.
	if m.IsEnd {
		p.doneOnce.Do(func() { close(p.done) })
	}
}

// SeedSegments pre-populates the poller's seen-segment set with the given URLs
// so that they are not reported as new on the first (or any subsequent) poll.
// Call this before Start() to prevent double-delivery of segments that were
// already fed to the downloader from an initial manifest fetch.
func (p *Poller) SeedSegments(segments []string) {
	for _, s := range segments {
		p.seenSegments[s] = true
	}
}
