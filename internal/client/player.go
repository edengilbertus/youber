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

const (
	InnertubeAPIURL = "https://www.youtube.com"
	TVHTML5ClientName = "TVHTML5"
	TVHTML5ClientVersion = "7.20240717.17.00"
)

type PlayerClient struct {
	BaseURL string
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
		VideoID string `json:"videoId"`
		Title   string `json:"title"`
		IsLive  bool   `json:"isLive"`
	} `json:"videoDetails"`
}

func NewPlayerClient(baseURL string) *PlayerClient {
	if baseURL == "" {
		baseURL = InnertubeAPIURL
	}
	return &PlayerClient{
		BaseURL: baseURL,
		HTTPClient: &http.Client{},
	}
}

type InnertubeClient interface {
	GetPlayerResponse(ctx context.Context, videoID string) (*PlayerResponse, error)
}

func (c *PlayerClient) GetPlayerResponse(ctx context.Context, videoID string) (*PlayerResponse, error) {
	url := fmt.Sprintf("%s/youtubei/v1/player", c.BaseURL)
	
	payload := map[string]interface{}{
		"context": map[string]interface{}{
			"client": map[string]interface{}{
				"clientName": TVHTML5ClientName,
				"clientVersion": TVHTML5ClientVersion,
			},
		},
		"videoId": videoID,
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
