// Package ai is the Go client for the internal Python AI service
// contracts (hold detection and Beta sequence inference).
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client calls the internal AI service endpoints.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient builds a client for the AI service. baseURL is the AI service
// root URL (for example http://ai:8000).
func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: timeout},
	}
}

// DetectedHold is one hold in a detection result. Coordinates are
// normalized to the original image.
type DetectedHold struct {
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	W             float64 `json:"w"`
	H             float64 `json:"h"`
	RGB           [3]int  `json:"rgb"`
	Confidence    float64 `json:"confidence"`
	ColorPosition int     `json:"color_position"`
}

// DetectedColorGroup is a detected hold color cluster.
type DetectedColorGroup struct {
	Position int    `json:"position"`
	RGB      [3]int `json:"rgb"`
	Label    string `json:"label"`
}

// DetectionResult is the hold-detection response contract.
type DetectionResult struct {
	Width       int                  `json:"width"`
	Height      int                  `json:"height"`
	ColorGroups []DetectedColorGroup `json:"color_groups"`
	Holds       []DetectedHold       `json:"holds"`
}

// SequenceHold is one hold passed to Beta sequence inference.
type SequenceHold struct {
	Index int     `json:"index"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

// SequenceStep is one step in an inferred sequence; HoldIndex refers to the
// index of the input hold it points at.
type SequenceStep struct {
	Position   int     `json:"position"`
	HoldIndex  int     `json:"hold_index"`
	Confidence float64 `json:"confidence"`
}

// SequenceResult is the Beta sequence response contract.
type SequenceResult struct {
	Steps             []SequenceStep `json:"steps"`
	OverallConfidence float64        `json:"overall_confidence"`
	Notes             []string       `json:"notes"`
}

// DetectHolds uploads an image to the hold-detection endpoint.
func (c *Client) DetectHolds(ctx context.Context, image io.Reader, contentType string) (DetectionResult, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("image", "wall")
	if err != nil {
		return DetectionResult{}, fmt.Errorf("ai: create multipart: %w", err)
	}
	if _, err := io.Copy(part, image); err != nil {
		return DetectionResult{}, fmt.Errorf("ai: copy image: %w", err)
	}
	if err := writer.Close(); err != nil {
		return DetectionResult{}, fmt.Errorf("ai: close multipart: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/v1/hold-detection", &body)
	if err != nil {
		return DetectionResult{}, fmt.Errorf("ai: build request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	var result DetectionResult
	if err := c.doJSON(req, &result); err != nil {
		return DetectionResult{}, err
	}
	return result, nil
}

// BetaSequence requests a sequence inference for the given holds. width and
// height are the original image dimensions (0 when unknown) and enable
// aspect-corrected distances.
func (c *Client) BetaSequence(ctx context.Context, holds []SequenceHold, width, height int) (SequenceResult, error) {
	payload, err := json.Marshal(map[string]any{
		"holds":        holds,
		"image_width":  width,
		"image_height": height,
	})
	if err != nil {
		return SequenceResult{}, fmt.Errorf("ai: encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/v1/beta-sequence", bytes.NewReader(payload))
	if err != nil {
		return SequenceResult{}, fmt.Errorf("ai: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	var result SequenceResult
	if err := c.doJSON(req, &result); err != nil {
		return SequenceResult{}, err
	}
	return result, nil
}

func (c *Client) doJSON(req *http.Request, out any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("ai: request %s: %w", req.URL.Path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("ai: %s returned %d: %s", req.URL.Path, resp.StatusCode, strings.TrimSpace(string(snippet)))
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("ai: decode response from %s: %w", req.URL.Path, err)
	}
	return nil
}

// HealthPath is the liveness path used to probe the AI service.
const HealthPath = "/internal/v1/health/live"

// Ping checks that the AI service is reachable. URL is joined with the
// health path so callers can reuse the configured base URL.
func (c *Client) Ping(ctx context.Context) error {
	u, err := url.JoinPath(c.baseURL, HealthPath)
	if err != nil {
		return fmt.Errorf("ai: build health url: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("ai: build health request: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("ai: health check: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ai: health check returned %d", resp.StatusCode)
	}
	return nil
}
