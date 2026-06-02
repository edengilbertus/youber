package manifest

import (
	"fmt"
	"regexp"
)

var sqRegex = regexp.MustCompile(`sq=\d+`)

func GenerateSegmentURL(template string, sequence int) string {
	return sqRegex.ReplaceAllString(template, fmt.Sprintf("sq=%d", sequence))
}
