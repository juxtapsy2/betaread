package service

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"betaread/backend/internal/ai"
	"betaread/backend/internal/domain"
)

func TestBBoxValidateAcceptsEdgeCoordinates(t *testing.T) {
	cases := []BBox{
		{X: 0, Y: 0, W: 1, H: 1},
		{X: 0.9, Y: 0.9, W: 0.1, H: 0.1},
		{X: 0.5, Y: 0.5, W: 0.001, H: 0.001},
	}
	for _, bbox := range cases {
		if err := bbox.Validate(); err != nil {
			t.Errorf("Validate(%+v) = %v, want nil", bbox, err)
		}
	}
}

func TestBBoxValidateRejectsOutOfRange(t *testing.T) {
	cases := []BBox{
		{X: -0.1, Y: 0, W: 0.1, H: 0.1},
		{X: 0, Y: 1.1, W: 0.1, H: 0.1},
		{X: 0, Y: 0, W: 0, H: 0.1},
		{X: 0, Y: 0, W: 1.1, H: 0.1},
		{X: 0.9, Y: 0.9, W: 0.5, H: 0.1}, // overflows bottom-right
	}
	for _, bbox := range cases {
		if err := bbox.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("Validate(%+v) = %v, want ErrInvalid", bbox, err)
		}
	}
}

func TestSniffImageTypeAcceptsJPEGPNGWebP(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00}, "image/jpeg"},
		{"png", []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52}, "image/png"},
		{"webp", []byte("RIFF\x24\x00\x00\x00WEBPVP8 "), "image/webp"},
		{"avif", []byte("\x00\x00\x00\x1Cftypavif\x00\x00\x00\x00avifmif1miaf"), "image/avif"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := sniffImageType(tc.data)
			if !ok {
				t.Fatalf("sniffImageType() rejected %s", tc.name)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSniffImageTypeRejectsNonImages(t *testing.T) {
	for _, data := range [][]byte{
		[]byte("<html><body>hi</body></html>"),
		[]byte("%PDF-1.7"),
		[]byte("GIF89a"),
		[]byte{},
	} {
		if _, ok := sniffImageType(data); ok {
			t.Errorf("sniffImageType(%q) accepted", data)
		}
	}
}

func TestMapDetectionBuildsValidatedRows(t *testing.T) {
	analysisID := uuid.New()
	result := ai.DetectionResult{
		Width:  100,
		Height: 200,
		ColorGroups: []ai.DetectedColorGroup{
			{Position: 0, RGB: [3]int{10, 20, 30}, Label: "blue"},
			{Position: 1, RGB: [3]int{200, 30, 40}, Label: "red"},
		},
		Holds: []ai.DetectedHold{
			{X: 0.1, Y: 0.8, W: 0.05, H: 0.04, RGB: [3]int{10, 20, 30}, Confidence: 0.9, ColorPosition: 0},
			{X: 0.95, Y: 0.95, W: 0.2, H: 0.2, RGB: [3]int{200, 30, 40}, Confidence: 1.7, ColorPosition: 1},
			{X: 0.5, Y: 0.5, W: -0.1, H: 0.1, RGB: [3]int{1, 2, 3}, Confidence: 0.5, ColorPosition: 0}, // degenerate, dropped
		},
	}

	groups, holds, err := mapDetection(analysisID, result)
	if err != nil {
		t.Fatalf("mapDetection() error = %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
	if groups[0].AnalysisID != analysisID || groups[0].Label != "blue" {
		t.Errorf("group[0] = %+v", groups[0])
	}
	if len(holds) != 2 {
		t.Fatalf("holds = %d, want 2 (degenerate dropped)", len(holds))
	}
	if holds[0].Source != domain.HoldSourceAI || holds[0].Confidence == nil {
		t.Errorf("hold[0] = %+v", holds[0])
	}
	// second hold: box clamped into the image, confidence clamped to 1
	if holds[1].X+holds[1].W > 1 {
		t.Errorf("hold[1] overflows: %+v", holds[1])
	}
	if *holds[1].Confidence != 1 {
		t.Errorf("confidence = %v, want 1", *holds[1].Confidence)
	}
}

func TestMapDetectionRejectsUnknownColorPosition(t *testing.T) {
	result := ai.DetectionResult{
		ColorGroups: []ai.DetectedColorGroup{{Position: 0, RGB: [3]int{1, 2, 3}, Label: "red"}},
		Holds: []ai.DetectedHold{
			{X: 0.1, Y: 0.1, W: 0.05, H: 0.05, ColorPosition: 7},
		},
	}
	if _, _, err := mapDetection(uuid.New(), result); err == nil {
		t.Fatal("expected error for unknown color position")
	}
}

func TestMapDetectionRejectsDuplicatePositions(t *testing.T) {
	result := ai.DetectionResult{
		ColorGroups: []ai.DetectedColorGroup{
			{Position: 0, RGB: [3]int{1, 2, 3}, Label: "red"},
			{Position: 0, RGB: [3]int{4, 5, 6}, Label: "blue"},
		},
	}
	if _, _, err := mapDetection(uuid.New(), result); err == nil {
		t.Fatal("expected error for duplicate color group position")
	}
}

func TestMapDetectionAllowsEmptyResult(t *testing.T) {
	groups, holds, err := mapDetection(uuid.New(), ai.DetectionResult{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("mapDetection() error = %v", err)
	}
	if len(groups) != 0 || len(holds) != 0 {
		t.Errorf("groups=%d holds=%d, want empty", len(groups), len(holds))
	}
}

func TestMapSequenceStepsMapsIndices(t *testing.T) {
	holds := []domain.Hold{{ID: uuid.New()}, {ID: uuid.New()}}
	steps, err := mapSequenceSteps(holds, []ai.SequenceStep{
		{Position: 1, HoldIndex: 1, Confidence: 0.9},
		{Position: 2, HoldIndex: 0, Confidence: 0.4},
	})
	if err != nil {
		t.Fatalf("mapSequenceSteps() error = %v", err)
	}
	if len(steps) != 2 {
		t.Fatalf("steps = %d", len(steps))
	}
	if steps[0].HoldID != holds[1].ID || steps[1].HoldID != holds[0].ID {
		t.Errorf("steps = %+v", steps)
	}
}

func TestMapSequenceStepsRejectsBadIndices(t *testing.T) {
	holds := []domain.Hold{{ID: uuid.New()}}

	if _, err := mapSequenceSteps(holds, []ai.SequenceStep{{Position: 1, HoldIndex: 5}}); err == nil {
		t.Error("expected error for out-of-range index")
	}
	if _, err := mapSequenceSteps(holds, []ai.SequenceStep{
		{Position: 1, HoldIndex: 0},
		{Position: 2, HoldIndex: 0},
	}); err == nil {
		t.Error("expected error for duplicate index")
	}
	if _, err := mapSequenceSteps(holds, []ai.SequenceStep{}); err == nil {
		t.Error("expected error for empty sequence")
	}
}
