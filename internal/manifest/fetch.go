package manifest

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// Fetch retrieves and parses an HLS manifest from url using the provided client.
// It returns an error if the request fails or the response status is not 200 OK.
func Fetch(ctx context.Context, client *http.Client, url string) (*Manifest, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "com.google.android.youtube/19.44.34 (Linux; U; Android 14; en_US; Pixel 8 Pro)")
	req.Header.Set("Origin", "https://www.youtube.com")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("manifest: unexpected status %d for %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return Parse(string(body))
}
