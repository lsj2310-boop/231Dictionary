package main

import (
	"strings"
	"testing"
)

func TestOverlayLabelsStayAnchoredAndBounded(t *testing.T) {
	// Dense slide: long translations on neighbouring OCR text lines.
	items := []ScreenTranslation{
		{ScreenOCRLine: ScreenOCRLine{Text: "품질 개선", X: 154, Y: 142, W: 286, H: 18}, Translation: "Eliminate recurring defect root causes and drive improvements in market quality and customer-perceived quality"},
		{ScreenOCRLine: ScreenOCRLine{Text: "고객 품질", X: 154, Y: 165, W: 330, H: 18}, Translation: "Secure quality competitiveness with a better process"},
		{ScreenOCRLine: ScreenOCRLine{Text: "품질 강화", X: 1200, Y: 520, W: 115, H: 18}, Translation: "Quality improvement plans"},
	}
	out := planScreenOverlays(items, 1, 1420, 800)
	if len(out) != 3 {
		t.Fatalf("wrong label count %d %#v", len(out), out)
	}
	if out[0].X != 154 || out[0].Y != 142 || out[1].Y != 165 {
		t.Fatalf("moved away from OCR coordinates: %#v", out)
	}
	if out[0].Y+out[0].H > out[1].Y-2 {
		t.Fatalf("first overlay collides with the next line: %#v", out)
	}
	if out[2].X != 1200 || out[2].X+out[2].W > 1420 {
		t.Fatalf("right-edge label was displaced or exceeds screen: %#v", out[2])
	}
	if out[0].W > 366 {
		t.Fatalf("previous fixed 470px wide label regression: %#v", out[0])
	}
	if out[0].FontPixels < 9 || out[0].FontPixels > 12 {
		t.Fatalf("bad font %d", out[0].FontPixels)
	}
}
func TestOverlayScaleAndClip(t *testing.T) {
	items := []ScreenTranslation{{ScreenOCRLine: ScreenOCRLine{X: 400, Y: 100, W: 200, H: 19}, Translation: "A short sentence to translate"}}
	got := planScreenOverlays(items, .5, 900, 400)
	if len(got) != 1 || got[0].X != 800 || got[0].Y != 200 || got[0].W > 100 {
		t.Fatalf("unexpected scale/clip: %#v", got)
	}
	for _, c := range []float64{0, -1} {
		if len(planScreenOverlays(items, c, 900, 400)) != 0 {
			t.Fatal("bad scale accepted")
		}
	}
}
func TestOverlayLabelWidthTracksSourceNotConstant(t *testing.T) {
	v := []ScreenTranslation{{ScreenOCRLine: ScreenOCRLine{X: 40, Y: 20, W: 70, H: 17}, Translation: "품질 문제"}, {ScreenOCRLine: ScreenOCRLine{X: 40, Y: 100, W: 400, H: 17}, Translation: "품질 문제"}}
	p := planScreenOverlays(v, 1, 800, 250)
	if len(p) != 2 || p[0].W >= 200 || p[1].W <= p[0].W {
		t.Fatalf("source width ignored: %#v", p)
	}
	if strings.TrimSpace(p[0].Text) != "품질 문제" {
		t.Fatal("translation was modified")
	}
}

func TestOverlayDoesNotCoverAdjacentSameRowTableCell(t *testing.T) {
	items := []ScreenTranslation{
		{ScreenOCRLine: ScreenOCRLine{X: 100, Y: 70, W: 160, H: 18}, Translation: "A longer translation to the right, beyond the cell boundary"},
		{ScreenOCRLine: ScreenOCRLine{X: 300, Y: 70, W: 120, H: 18}, Translation: "Quality"},
	}
	out := planScreenOverlays(items, 1, 800, 350)
	if len(out) != 2 || out[0].X+out[0].W > out[1].X-2 {
		t.Fatalf("overlay covers next table cell: %#v", out)
	}
}
