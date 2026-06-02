package manifest

import (
	"io"
	"net/http"
	"time"
)

type Poller struct {
	URL          string
	Interval     time.Duration
	OnUpdate     func(m *Manifest)
	client       *http.Client
	seenSegments map[string]bool
}

func NewPoller(url string, interval time.Duration, onUpdate func(m *Manifest)) *Poller {
	return &Poller{
		URL:          url,
		Interval:     interval,
		OnUpdate:     onUpdate,
		client:       &http.Client{Timeout: 10 * time.Second},
		seenSegments: make(map[string]bool),
	}
}

func (p *Poller) Start() func() {
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(p.Interval)
		defer ticker.Stop()

		// Initial poll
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
}
