package main

import "math"

// screenCaptureScale improves small-text OCR but keeps the screenshot within
// the Windows OCR runtime's maximum supported image size.
func screenCaptureScale(w, h int) float64 {
	if w <= 0 || h <= 0 {
		return 0
	}
	return math.Min(1.45, math.Min(1900/float64(w), 1900/float64(h)))
}
