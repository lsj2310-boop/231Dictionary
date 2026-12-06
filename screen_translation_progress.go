package main

import "strings"

// The progress badge exists only while visible-screen OCR/Gemini processing
// is underway. It is deliberately separate from the result overlay.
type screenProgressPhase uint8

const (
	screenProgressNone screenProgressPhase = iota
	screenProgressReading
	screenProgressTranslating
)

func screenProgressText(phase screenProgressPhase, pulse int) string {
	suffix := strings.Repeat(".", ((pulse%4)+4)%4)
	switch phase {
	case screenProgressReading:
		return "전체 번역 작업 중 · 문장 인식" + suffix
	case screenProgressTranslating:
		return "전체 번역 작업 중 · AI 번역" + suffix
	default:
		return ""
	}
}

// Place the temporary badge inside the active document's bottom-right corner.
// Keep a small margin, and clamp it for unusually small document windows.
func screenProgressPlacement(width, height int) (x, y, w, h int) {
	w, h = 245, 32
	if width < w+24 {
		w = max(1, width-16)
	}
	if height < h+24 {
		h = max(1, height-16)
	}
	x = max(0, width-w-14)
	y = max(0, height-h-14)
	return
}
