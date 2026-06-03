package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const InnertubeAPIURL = "https://www.youtube.com"

type PlayerClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

type Format struct {
	Itag         int    `json:"itag"`
	MimeType     string `json:"mimeType"`
	Bitrate      int    `json:"bitrate"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	QualityLabel string `json:"qualityLabel"`
	FPS          int    `json:"fps"`
	URL          string `json:"url"`
}

type PlayerResponse struct {
	PlayabilityStatus struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"playabilityStatus"`
	StreamingData struct {
		HlsManifestUrl  string   `json:"hlsManifestUrl"`
		AdaptiveFormats []Format `json:"adaptiveFormats"`
	} `json:"streamingData"`
	VideoDetails struct {
		VideoID          string `json:"videoId"`
		Title            string `json:"title"`
		IsLive           bool   `json:"isLive"`
		Author           string `json:"author"`
		ShortDescription string `json:"shortDescription"`
	} `json:"videoDetails"`
}

func NewPlayerClient(baseURL string) *PlayerClient {
	if baseURL == "" {
		baseURL = InnertubeAPIURL
	}
	return &PlayerClient{
		BaseURL:    baseURL,
		HTTPClient: &http.Client{},
	}
}

type InnertubeClient interface {
	GetPlayerResponse(ctx context.Context, videoID string) (*PlayerResponse, error)
}

type clientConfig struct {
	name          string
	id            string
	version       string
	deviceMake    string
	deviceModel   string
	osName        string
	osVersion     string
	userAgent     string
}

var clients = []clientConfig{
	{
		name:          "IOS",
		id:            "5",
		version:       "20.03.02",
		deviceMake:    "Apple",
		deviceModel:   "iPhone16,2",
		osName:        "iPhone",
		osVersion:     "18.2.1.22C161",
		userAgent:     "com.google.ios.youtube/20.03.02 (iPhone16,2; U; CPU iOS 18_2_1 like Mac OS X;)",
	},
	{
		name:          "ANDROID",
		id:            "3", // Android is typically 3
		version:       "19.44.34",
		deviceMake:    "Google",
		deviceModel:   "Pixel 8 Pro",
		osName:        "Android",
		osVersion:     "14",
		userAgent:     "com.google.android.youtube/19.44.34 (Linux; U; Android 14; en_US; Pixel 8 Pro)",
	},
}

func (c *PlayerClient) tryClient(ctx context.Context, videoID string, cfg clientConfig) (*PlayerResponse, error) {
	url := fmt.Sprintf("%s/youtubei/v1/player", c.BaseURL)

	payload := map[string]interface{}{
		"context": map[string]interface{}{
			"client": map[string]interface{}{
				"clientName":    cfg.name,
				"clientVersion": cfg.version,
				"deviceMake":    cfg.deviceMake,
				"deviceModel":   cfg.deviceModel,
				"osName":        cfg.osName,
				"osVersion":     cfg.osVersion,
				"userAgent":     cfg.userAgent,
				"hl":            "en",
				"gl":            "US",
			},
		},
		"videoId":        videoID,
		"contentCheckOk": true,
		"racyCheckOk":    true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", cfg.userAgent)
	req.Header.Set("X-Youtube-Client-Name", cfg.id)
	req.Header.Set("X-Youtube-Client-Version", cfg.version)
	req.Header.Set("Origin", "https://www.youtube.com")
	req.Header.Set("X-Goog-Api-Format-Version", "2")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("YouTube API returned status %d", resp.StatusCode)
	}

	var playerResp PlayerResponse
	if err := json.NewDecoder(resp.Body).Decode(&playerResp); err != nil {
		return nil, err
	}

	return &playerResp, nil
}

func (c *PlayerClient) GetPlayerResponse(ctx context.Context, videoID string) (*PlayerResponse, error) {
	var lastErr error
	var lastResp *PlayerResponse

	for _, cfg := range clients {
		resp, err := c.tryClient(ctx, videoID, cfg)
		if err != nil {
			lastErr = err
			continue
		}
		
		lastResp = resp
		if resp.PlayabilityStatus.Status == "OK" {
			return resp, nil
		}
		// If it's not OK (e.g., LOGIN_REQUIRED), we loop to try the fallback client.
	}

	// If all clients failed with a non-OK status but no actual network errors occurred,
	// return the last response so the coordinator can read the PlayabilityStatus reason.
	if lastResp != nil {
		return lastResp, nil
	}

	return nil, fmt.Errorf("all client attempts failed: %v", lastErr)
}

func ExtractVideoID(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	if u.Host == "youtu.be" {
		return strings.TrimPrefix(u.Path, "/"), nil
	}

	if u.Host == "www.youtube.com" || u.Host == "youtube.com" {
		if u.Path == "/watch" {
			return u.Query().Get("v"), nil
		}
		if strings.HasPrefix(u.Path, "/live/") {
			return strings.TrimPrefix(u.Path, "/live/"), nil
		}
	}

	return "", fmt.Errorf("could not extract video ID from URL: %s", rawURL)
}
