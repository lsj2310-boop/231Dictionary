package main

import (
	"strings"
	"testing"
)

func TestScreenLineOCRFilteringAndDuplication(t *testing.T) {
	lines := []ScreenOCRLine{
		{Text: "Quality Issues", X: 30, Y: 40, W: 200, H: 24, Lang: "en"},
		{Text: "Quality Issues", X: 32, Y: 42, W: 195, H: 23, Lang: "en"},
		{Text: "품질 상태", X: 20, Y: 100, W: 110, H: 25, Lang: "ko"},
		{Text: "not Korean", X: 20, Y: 100, W: 110, H: 25, Lang: "ko"},
		{Text: "2026", X: 20, Y: 150, W: 45, H: 20, Lang: "en"},
		{Text: "", X: 20, Y: 200, W: 25, H: 20, Lang: "en"},
	}
	out := prepareScreenLines(lines)
	if len(out) != 2 {
		t.Fatalf("unexpected OCR lines: %#v", out)
	}
	if out[0].Text != "Quality Issues" || out[1].Text != "품질 상태" {
		t.Fatalf("wrong OCR lines: %#v", out)
	}
}
func TestTranslationJSONMapping(t *testing.T) {
	res, err := parseScreenTranslationResponse("```json\n{\"translations\":[{\"id\":1,\"text\":\"품질 문제\"},{\"id\":3,\"text\":\"Quality assurance\"}]}\n```", []int{1, 2, 3})
	if err != nil || res[1] != "품질 문제" || res[3] != "Quality assurance" {
		t.Fatal(err, res)
	}
	if _, err := parseScreenTranslationResponse("not JSON", []int{1}); err == nil {
		t.Fatal("invalid model response accepted")
	}
	if _, err := parseScreenTranslationResponse(`{"translations":[{"id":1,"text":"A"},{"id":1,"text":"B"}]}`, []int{1}); err == nil {
		t.Fatal("duplicate result accepted")
	}
	if strings.TrimSpace(res[3]) == "" {
		t.Fatal("lost translation")
	}
}
