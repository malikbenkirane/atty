package main

import "strings"

// countLines returns the number of terminal lines a rendered string occupies.
// A string ending in a newline occupies that many lines; a string without a
// trailing newline occupies one additional line for the final partial line.
func countLines(s string) int {
	if s == "" {
		return 0
	}
	n := strings.Count(s, "\n")
	if !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}

// visibleWindow returns the half-open slice [start, end) of indices from v
// that should be rendered given a viewport of height rows centered on the
// cursor position. When the cursor is near the top or bottom the window
// shifts so it never goes out of bounds. When len(v) <= height the whole
// slice is shown.
func visibleWindow(v []int, cursor, height int) (start, end int) {
	if len(v) == 0 || height <= 0 {
		return 0, 0
	}
	if height >= len(v) {
		return 0, len(v)
	}

	// Find the cursor's position within v (it stores original indices, not
	// positions, so we locate it by value). Not finding it (which should not
	// happen with clampCursor in place) falls back to position 0, the top of
	// the list, rather than panicking.
	pos := 0
	for i, idx := range v {
		if idx == cursor {
			pos = i
			break
		}
	}

	start = max(pos-height/2, 0)
	end = start + height
	if end > len(v) {
		end = len(v)
		start = end - height
	}
	return start, end
}
