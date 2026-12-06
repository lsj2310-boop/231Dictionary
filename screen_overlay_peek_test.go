package main

import "testing"

func TestOverlayPeekOutsidePressAndRelease(t *testing.T) {
	down, hidden := nextOverlayPeekState(false, false, true, true)
	if !down || !hidden {
		t.Fatal("outside press must hide translation")
	}
	down, hidden = nextOverlayPeekState(down, hidden, true, false) // moved over translated label
	if !down || !hidden {
		t.Fatal("holding button must keep translations hidden")
	}
	down, hidden = nextOverlayPeekState(down, hidden, false, false)
	if down || hidden {
		t.Fatal("releasing mouse must restore translation")
	}
}
func TestOverlayPeekInsidePressNeverHidesOnDrag(t *testing.T) {
	down, hidden := nextOverlayPeekState(false, false, true, false)
	if !down || hidden {
		t.Fatal("press on translation must not hide it")
	}
	down, hidden = nextOverlayPeekState(down, hidden, true, true) // moved outside while pressed
	if !down || hidden {
		t.Fatal("moving out must not hide it mid-press")
	}
}
func TestOverlayPeekRepeatedPress(t *testing.T) {
	down, hidden := nextOverlayPeekState(false, false, true, true)
	down, hidden = nextOverlayPeekState(down, hidden, false, false)
	down, hidden = nextOverlayPeekState(down, hidden, true, true)
	if !down || !hidden {
		t.Fatal("subsequent outside press must hide it again")
	}
}
func TestOverlayPeekNoSpontaneousHide(t *testing.T) {
	down, hidden := nextOverlayPeekState(false, false, false, true)
	if down || hidden {
		t.Fatal("no press should not hide translation")
	}
}
