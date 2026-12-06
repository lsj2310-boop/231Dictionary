package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"testing"
)

func TestDenseSlidesKeepBottomLabels(t *testing.T) {
	lines := make([]ScreenOCRLine, 110)
	for i := range lines {
		lines[i] = ScreenOCRLine{Text: "Quality inspection audit findings", X: 10, Y: float64(i * 8), W: 200, H: 10, Lang: "en"}
	}
	got := prepareScreenLines(lines)
	if len(got) != 110 {
		t.Fatalf("dense slide clipped: %d entries", len(got))
	}
	if got[len(got)-1].Y != float64(109*8) {
		t.Fatal("bottom text was lost")
	}
	// Korean + English table headers sometimes appear only in the English
	// OCR result. Do not silently discard them.
	mixed := prepareScreenLines([]ScreenOCRLine{{Text: "내부 DPV", X: 30, Y: 20, W: 110, H: 19, Lang: "en"}})
	if len(mixed) != 1 {
		t.Fatal("bilingual row was dropped")
	}
}

func TestCaptureScaleImprovesSmallPrint(t *testing.T) {
	for _, v := range []struct {
		w, h int
		up   bool
	}{{1400, 800, true}, {1920, 1080, false}, {3840, 2160, false}} {
		s := screenCaptureScale(v.w, v.h)
		if s <= 0 || s > 1.45 || float64(v.w)*s > 1900.1 || float64(v.h)*s > 1900.1 {
			t.Fatalf("invalid capture scale %#v: %f", v, s)
		}
		if v.up && s <= 1 {
			t.Fatal("small image not enhanced")
		}
		if !v.up && s > 1 {
			t.Fatal("large screenshot over-upscaled")
		}
	}
	if screenCaptureScale(0, 1080) != 0 || math.IsNaN(screenCaptureScale(1080, 1000)) {
		t.Fatal("invalid dimensions")
	}
}

func TestBatchesCoverBottomBeforeExhaustingTop(t *testing.T) {
	lines := make([]ScreenOCRLine, 97)
	for i := range lines {
		lines[i].Text = "English quality issue row"
	}
	batches := screenTranslationBatches(lines)
	seen := make(map[int]bool)
	for _, batch := range batches {
		if batch.end-batch.start > 14 {
			t.Fatal("oversized batch")
		}
		for i := batch.start; i < batch.end; i++ {
			if seen[i] {
				t.Fatalf("duplicate line %d", i)
			}
			seen[i] = true
		}
	}
	if len(seen) != len(lines) {
		t.Fatal("missing lines")
	}
	order := screenBatchVisitOrder(len(batches))
	if len(order) != len(batches) || order[0] != 0 || order[1] != len(batches)-1 {
		t.Fatalf("wrong interleaved order: %v", order)
	}
}

// Fake Gemini format matching parseGeminiResponse; no network or key used.
func fakeScreenResponse(data map[int]string) webResponse {
	items := make([]map[string]any, 0, len(data))
	for id, s := range data {
		items = append(items, map[string]any{"id": id, "text": s})
	}
	inner, _ := json.Marshal(map[string]any{"translations": items})
	outer, _ := json.Marshal(map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"parts": []any{map[string]any{"text": string(inner)}}}}}})
	return webResponse{Status: 200, Body: outer}
}

func TestScreenTranslationRetriesMissingID(t *testing.T) {
	old := webRequester
	defer func() { webRequester = old }()
	requests := 0
	webRequester = func(_ context.Context, _ string, _ string, _ map[string]string, _ []byte) (webResponse, error) {
		requests++
		if requests == 1 {
			return fakeScreenResponse(map[int]string{1: "첫 번째 항목"}), nil
		}
		return fakeScreenResponse(map[int]string{2: "두 번째 항목"}), nil
	}
	in := []screenRequestLine{{ID: 1, Text: "First"}, {ID: 2, Text: "Second"}}
	out, err := translateScreenBatchResilient(context.Background(), "TEST_KEY_ONLY", []string{"gemini-fake"}, in, 0)
	if err != nil || len(out) != 2 || requests != 2 || out[2] != "두 번째 항목" {
		t.Fatalf("partial response not recovered out=%v requests=%d err=%v", out, requests, err)
	}
}

func TestScreenTranslationPartialFailureReturnsRemainingHalf(t *testing.T) {
	old := webRequester
	defer func() { webRequester = old }()
	webRequester = func(_ context.Context, _ string, _ string, _ map[string]string, body []byte) (webResponse, error) {
		var p struct {
			Contents []struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"contents"`
		}
		_ = json.Unmarshal(body, &p)
		user := p.Contents[0].Parts[0].Text
		if strings.Contains(user, `"id":1`) {
			return webResponse{Status: http.StatusBadRequest, Body: []byte(`{"error":{"message":"bad row"}}`)}, nil
		}
		return fakeScreenResponse(map[int]string{2: "Valid translation"}), nil
	}
	in := []screenRequestLine{{ID: 1, Text: "Wrong"}, {ID: 2, Text: "Valid"}}
	out, err := translateScreenBatchResilient(context.Background(), "TEST_KEY_ONLY", []string{"gemini-fake"}, in, 0)
	if err != nil || len(out) != 1 || out[2] != "Valid translation" {
		t.Fatalf("valid half dropped: %v %v", out, err)
	}
}
