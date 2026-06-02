package manifest

import (
	"bufio"
	"strconv"
	"strings"
)

type Manifest struct {
	Sequence int
	Segments []string
	IsEnd    bool
}

func Parse(content string) (*Manifest, error) {
	m := &Manifest{}
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "#EXT-X-MEDIA-SEQUENCE:") {
			seqStr := strings.TrimPrefix(line, "#EXT-X-MEDIA-SEQUENCE:")
			seq, err := strconv.Atoi(seqStr)
			if err == nil {
				m.Sequence = seq
			}
		} else if strings.HasPrefix(line, "#EXT-X-ENDLIST") {
			m.IsEnd = true
		} else if !strings.HasPrefix(line, "#") && strings.TrimSpace(line) != "" {
			m.Segments = append(m.Segments, line)
		}
	}
	return m, scanner.Err()
}
