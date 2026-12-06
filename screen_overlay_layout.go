package main

import (
	"math"
	"strings"
	"unicode"
)

// ScreenOverlayPlacement keeps every label pinned to the recognized source
// line's upper-left corner. A label is never shifted sideways to make room
// for a long translation: on a dense slide that created the severe offsets
// and large opaque blocks seen in v1.4.0.
type ScreenOverlayPlacement struct {
	Text             string
	X, Y, W, H       int
	FontPixels       int
	Clipped          bool
	SourceX, SourceY int
}

// overlayTextWidth estimates script-dependent text width for picking a compact
// wrapping/size budget. Actual painting is performed by Windows DrawText.
func overlayTextWidth(text string, font int) float64 {
	if font < 1 {
		return 0
	}
	var units float64
	for _, r := range text {
		switch {
		case r == '\n':
			// only used for an individual line estimate
		case unicode.Is(unicode.Hangul, r), unicode.Is(unicode.Han, r), unicode.Is(unicode.Hiragana, r), unicode.Is(unicode.Katakana, r):
			units += 1.08
		case unicode.IsSpace(r):
			units += .32
		case unicode.IsDigit(r):
			units += .57
		case unicode.IsPunct(r):
			units += .42
		case unicode.Is(unicode.Latin, r):
			units += .60
		default:
			units += .68
		}
	}
	return units * float64(font)
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func boundedInt(v, low, high int) int {
	if high < low {
		return high
	}
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}

func overlapHorizontally(x1, w1, x2, w2 int) bool {
	overlap := min(x1+w1, x2+w2) - max(x1, x2)
	return overlap > 0 && float64(overlap) >= .22*float64(min(w1, w2))
}

// planScreenOverlays uses OCR rectangle dimensions as layout constraints,
// rather than the fixed 200-470 px widths of the previous release.
// The layout explicitly keeps a few pixels clear of nearby OCR lines.
func planScreenOverlays(items []ScreenTranslation, scale float64, viewportW, viewportH int) []ScreenOverlayPlacement {
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) || viewportW <= 30 || viewportH <= 30 {
		return nil
	}
	type raw struct {
		text       string
		x, y, w, h int
	}
	source := make([]raw, 0, len(items))
	for _, item := range items {
		text := strings.TrimSpace(item.Translation)
		if text == "" || math.IsNaN(item.X) || math.IsNaN(item.Y) || math.IsNaN(item.W) || math.IsNaN(item.H) || item.W <= 0 || item.H <= 0 {
			continue
		}
		x := int(math.Round(item.X / scale))
		y := int(math.Round(item.Y / scale))
		w := int(math.Ceil(item.W / scale))
		h := int(math.Ceil(item.H / scale))
		if x < 0 || y < 0 || x >= viewportW-8 || y >= viewportH-8 {
			continue
		}
		source = append(source, raw{text: text, x: x, y: y, w: max(w, 12), h: max(h, 10)})
	}
	planned := make([]ScreenOverlayPlacement, 0, len(source))
	for i, item := range source {
		// Keep the translation exactly at OCR X,Y, never shift left on overflow.
		x, y := item.x, item.y
		roomR := viewportW - x - 3
		if roomR < 16 {
			continue
		}
		originalW := min(item.w, roomR)
		// Allow only a modest horizontal increase, not an arbitrary 200px minimum.
		// Long paragraphs can use their own width; short headings must stay small.
		maxW := min(roomR, int(math.Ceil(float64(originalW)*1.22))+16)
		// If another OCR line starts on the same baseline (e.g. adjacent
		// table column), the label must not cover that neighbouring cell.
		for j, other := range source {
			if i == j || other.x <= x || absInt(other.y-y) > max(5, item.h/2) {
				continue
			}
			if other.x < x+maxW {
				maxW = max(10, other.x-x-2)
			}
		}
		minW := min(roomR, min(32, maxW))
		desiredW := int(math.Ceil(overlayTextWidth(item.text, 12))) + 10
		if desiredW < originalW+6 {
			desiredW = originalW + 6
		}
		width := boundedInt(desiredW, minW, maxW)
		// Establish the vertical extent available before the next nearby source
		// line in the same column. A larger multiline popup must not bury it.
		roomB := viewportH - y - 3
		for j, other := range source {
			if i == j || other.y <= y || !overlapHorizontally(x, width, other.x, other.w) {
				continue
			}
			// Avoid limiting a label for a nearby same-line OCR fragment.
			if other.y < y+max(4, item.h/2) {
				continue
			}
			free := other.y - y - 2
			if free < roomB {
				roomB = free
			}
		}
		if roomB < 12 {
			continue
		}
		capHeight := min(roomB, min(52, max(18, item.h+20)))
		if capHeight < 12 {
			continue
		}
		// Choose the largest readable font that fits the available OCR-space.
		// Favour two compact lines only when there is genuine vertical whitespace.
		font := 12
		if item.h <= 13 {
			font = 11
		}
		height := 0
		clipped := false
		for ; font >= 9; font-- {
			lineHeight := font + 3
			budget := max(1, capHeight/lineHeight)
			idealLines := int(math.Ceil(overlayTextWidth(item.text, font) / float64(max(1, width-8))))
			if idealLines < 1 {
				idealLines = 1
			}
			if idealLines <= budget {
				height = min(capHeight, max(item.h+2, idealLines*lineHeight+4))
				break
			}
		}
		if font < 9 {
			font = 9
			lineHeight := 12
			height = min(capHeight, max(item.h+2, (capHeight/lineHeight)*lineHeight+2))
			clipped = true
		}
		if height < 12 {
			height = min(capHeight, 12)
		}
		planned = append(planned, ScreenOverlayPlacement{Text: item.text, X: x, Y: y, W: width, H: height, FontPixels: font, Clipped: clipped, SourceX: item.x, SourceY: item.y})
	}
	return planned
}
