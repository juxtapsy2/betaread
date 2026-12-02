package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDetectHoldsSendsMultipartAndParsesResult(t *testing.T) {
	t.Parallel()

	var gotContentType string
	var gotField string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/v1/hold-detection" {
			t.Errorf("path = %q", r.URL.Path)
		}
		file, header, err := r.FormFile("image")
		if err != nil {
			t.Errorf("FormFile: %v", err)
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		defer file.Close()
		data, _ := io.ReadAll(file)
		if string(data) != "image-bytes" {
			t.Errorf("body = %q", data)
		}
		gotField = header.Filename
		gotContentType = r.Header.Get("Content-Type")

		_ = json.NewEncoder(w).Encode(DetectionResult{
			Width:  100,
			Height: 200,
			ColorGroups: []DetectedColorGroup{
				{Position: 0, RGB: [3]int{10, 20, 30}, Label: "blue"},
			},
			Holds: []DetectedHold{
				{X: 0.1, Y: 0.2, W: 0.05, H: 0.04, RGB: [3]int{10, 20, 30}, Confidence: 0.9, ColorPosition: 0},
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, 5*time.Second)
	result, err := client.DetectHolds(context.Background(), strings.NewReader("image-bytes"), "image/jpeg")
	if err != nil {
		t.Fatalf("DetectHolds() error = %v", err)
	}
	if gotField != "wall" {
		t.Errorf("filename = %q, want wall", gotField)
	}
	if gotContentType == "" {
		t.Error("multipart content type missing")
	}
	if result.Width != 100 || result.Height != 200 {
		t.Errorf("dims = %dx%d", result.Width, result.Height)
	}
	if len(result.Holds) != 1 || result.Holds[0].Confidence != 0.9 {
		t.Errorf("holds = %+v", result.Holds)
	}
}

func TestDetectHoldsReturnsErrorOnNon2xx(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "model unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := NewClient(server.URL, 5*time.Second)
	if _, err := client.DetectHolds(context.Background(), strings.NewReader("x"), "image/png"); err == nil {
		t.Fatal("expected error for 503 response")
	}
}

func TestBetaSequenceSendsHoldsAndParsesSteps(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/v1/beta-sequence" {
			t.Errorf("path = %q", r.URL.Path)
		}
		var body struct {
			Holds       []SequenceHold `json:"holds"`
			ImageWidth  int            `json:"image_width"`
			ImageHeight int            `json:"image_height"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
		}
		if len(body.Holds) != 2 || body.Holds[1].Index != 1 {
			t.Errorf("holds = %+v", body.Holds)
		}
		if body.ImageWidth != 800 || body.ImageHeight != 600 {
			t.Errorf("image dims = %dx%d", body.ImageWidth, body.ImageHeight)
		}
		_ = json.NewEncoder(w).Encode(SequenceResult{
			Steps:             []SequenceStep{{Position: 1, HoldIndex: 1, Confidence: 0.8}},
			OverallConfidence: 0.7,
			Notes:             []string{"heuristic"},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, 5*time.Second)
	result, err := client.BetaSequence(context.Background(), []SequenceHold{
		{Index: 0, X: 0.1, Y: 0.9},
		{Index: 1, X: 0.2, Y: 0.5},
	}, 800, 600)
	if err != nil {
		t.Fatalf("BetaSequence() error = %v", err)
	}
	if len(result.Steps) != 1 || result.Steps[0].HoldIndex != 1 {
		t.Errorf("steps = %+v", result.Steps)
	}
	if result.OverallConfidence != 0.7 {
		t.Errorf("overall = %v", result.OverallConfidence)
	}
}
