package main

import (
	"strings"
	"testing"
)

func TestScreenProgressOnlyDuringWork(t *testing.T) {
	if got := screenProgressText(screenProgressNone, 0); got != "" {
		t.Fatalf("completed/cancelled translation must not show badge: %q", got)
	}
	for _, phase := range []screenProgressPhase{screenProgressReading, screenProgressTranslating} {
		label := screenProgressText(phase, 2)
		if !strings.Contains(label, "전체 번역 작업 중") || !strings.HasSuffix(label, "..") {
			t.Fatalf("missing working indicator for phase %v: %q", phase, label)
		}
	}
	if screenProgressText(screenProgressReading, 1) == screenProgressText(screenProgressTranslating, 1) {
		t.Fatal("OCR and AI translation progress stages must be distinguishable")
	}
}

func TestScreenProgressPlacementBottomRight(t *testing.T) {
	for _, size := range [][2]int{{1920, 1080}, {1024, 768}, {240, 120}, {60, 45}} {
		width, height := size[0], size[1]
		x, y, w, h := screenProgressPlacement(width, height)
		if x < 0 || y < 0 || w <= 0 || h <= 0 || x+w > width || y+h > height {
			t.Fatalf("progress rect outside document bounds for %dx%d: (%d,%d,%d,%d)", width, height, x, y, w, h)
		}
	}
}
