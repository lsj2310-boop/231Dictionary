package main

import (
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strings"
	"unicode"
)

// ScreenOCRLine uses image coordinates, not desktop coordinates. Coordinates
// must be transformed through the screenshot scale before overlay painting.
type ScreenOCRLine struct {
	Text string  `json:"text"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	Lang string  `json:"lang"`
}

type ScreenTranslation struct {
	ScreenOCRLine
	Translation string
}

// Screens often contain the same line recognized by both language engines.
// Prefer the result matching the source script, and never translate tiny
// fragments or repeated overlapping OCR boxes.
func prepareScreenLines(lines []ScreenOCRLine) []ScreenOCRLine {
	good := make([]ScreenOCRLine, 0, len(lines))
	for _, line := range lines {
		line.Text = strings.Join(strings.Fields(line.Text), " ")
		if line.Text == "" || math.IsNaN(line.X) || math.IsNaN(line.Y) ||
			math.IsNaN(line.W) || math.IsNaN(line.H) || line.W < 12 || line.H < 7 ||
			len([]rune(line.Text)) > 400 {
			continue
		}
		var latin, korean int
		for _, r := range line.Text {
			if unicode.Is(unicode.Hangul, r) {
				korean++
			}
			if unicode.Is(unicode.Latin, r) {
				latin++
			}
		}
		if latin+korean < 2 {
			continue
		}
		if line.Lang == "ko" && korean == 0 {
			continue
		}
		// English OCR sometimes recognizes mixed Korean/English labels that
		// the Korean OCR model misses. Keep them instead of silently dropping
		// entire bilingual table cells (dedup below removes true overlaps).
		good = append(good, line)
	}
	sort.SliceStable(good, func(i, j int) bool {
		if math.Abs(good[i].Y-good[j].Y) < 6 {
			return good[i].X < good[j].X
		}
		return good[i].Y < good[j].Y
	})
	dedup := make([]ScreenOCRLine, 0, len(good))
	for _, l := range good {
		dupe := false
		for i, old := range dedup {
			if overlapRatio(l, old) > .55 || (math.Abs(l.Y-old.Y) < 7 &&
				math.Abs(l.X-old.X) < 18 && strings.EqualFold(l.Text, old.Text)) {
				// Prefer a Korean OCR recognition if it contains Hangul.
				if l.Lang == "ko" && containsHangul(l.Text) && !containsHangul(old.Text) && old.Lang == "en" {
					dedup[i] = l
				}
				dupe = true
				break
			}
		}
		if !dupe {
			dedup = append(dedup, l)
		}
	}
	// Dense PowerPoint tables and chart legends regularly exceed 60 lines.
	// The old top-to-bottom 60-line cap silently discarded every line in the
	// lower half. Allow a full dense page while still bounding API usage.
	const maxVisibleScreenLines = 160
	if len(dedup) > maxVisibleScreenLines {
		dedup = dedup[:maxVisibleScreenLines]
	}
	return dedup
}

func overlapRatio(a, b ScreenOCRLine) float64 {
	left := math.Max(a.X, b.X)
	top := math.Max(a.Y, b.Y)
	w := math.Min(a.X+a.W, b.X+b.W) - left
	h := math.Min(a.Y+a.H, b.Y+b.H) - top
	if w <= 0 || h <= 0 {
		return 0
	}
	area := math.Min(a.W*a.H, b.W*b.H)
	if area <= 0 {
		return 0
	}
	return w * h / area
}

func parseScreenTranslationResponse(answer string, expected []int) (map[int]string, error) {
	answer = strings.TrimSpace(answer)
	if strings.HasPrefix(answer, "```") {
		if idx := strings.Index(answer, "\n"); idx >= 0 {
			answer = answer[idx+1:]
		}
		if idx := strings.LastIndex(answer, "```"); idx >= 0 {
			answer = answer[:idx]
		}
	}
	answer = strings.TrimSpace(answer)
	if start := strings.IndexByte(answer, '{'); start >= 0 {
		if end := strings.LastIndexByte(answer, '}'); end > start {
			answer = answer[start : end+1]
		}
	}
	var parsed struct {
		Translations []struct {
			ID   int    `json:"id"`
			Text string `json:"text"`
		} `json:"translations"`
	}
	if err := json.Unmarshal([]byte(answer), &parsed); err != nil {
		return nil, err
	}
	allowed := make(map[int]bool, len(expected))
	for _, id := range expected {
		allowed[id] = true
	}
	result := map[int]string{}
	for _, item := range parsed.Translations {
		value := strings.TrimSpace(item.Text)
		if !allowed[item.ID] || value == "" || len([]rune(value)) > 700 {
			continue
		}
		if _, present := result[item.ID]; present {
			return nil, errors.New("duplicate translation id")
		}
		result[item.ID] = value
	}
	if len(result) == 0 {
		return nil, errors.New("no usable translated lines returned")
	}
	return result, nil
}

func containsHangul(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return unicode.Is(unicode.Hangul, r) }) >= 0
}
