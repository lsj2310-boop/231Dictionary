package main

// nextOverlayPeekState returns the new observed button state and whether
// translation overlay layers should be hidden. A press is counted only when it
// starts outside translated rectangles. Moving over/away from a rectangle
// while already holding the button must not toggle the visibility.
func nextOverlayPeekState(wasDown, hidden, down, outsideOnPress bool) (bool, bool) {
	if !down {
		return false, false
	}
	if !wasDown && outsideOnPress {
		return true, true
	}
	return true, hidden
}
