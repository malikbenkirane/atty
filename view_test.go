package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestCountLines(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{name: "empty", in: "", want: 0},
		{name: "one line no newline", in: "hello", want: 1},
		{name: "one line with newline", in: "hello\n", want: 1},
		{name: "three lines", in: "a\nb\nc\n", want: 3},
		{name: "blank lines count", in: "\n\n\n", want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := countLines(tt.in); got != tt.want {
				t.Fatalf("countLines(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestVisibleWindowCursorMiddle(t *testing.T) {
	// 50 rows, viewport of 10, cursor at index 25 → window centered on cursor.
	v := make([]int, 50)
	for i := range v {
		v[i] = i
	}
	start, end := visibleWindow(v, 25, 10)
	if start != 20 || end != 30 {
		t.Fatalf("visibleWindow(cursor=25,height=10) = (%d,%d), want (20,30)", start, end)
	}
}

func TestVisibleWindowUnknownCursorMapsToTop(t *testing.T) {
	// If the cursor value is not found in v (defensive), the window starts
	// at the top rather than panicking.
	v := make([]int, 10)
	for i := range v {
		v[i] = i
	}
	start, end := visibleWindow(v, 999, 3)
	if start != 0 || end != 3 {
		t.Fatalf("visibleWindow(unknown cursor) = (%d,%d), want (0,3)", start, end)
	}
}

func TestVisibleWindowCursorTop(t *testing.T) {
	v := make([]int, 10)
	for i := range v {
		v[i] = i
	}
	start, end := visibleWindow(v, 1, 3)
	if start != 0 || end != 3 {
		t.Fatalf("visibleWindow(cursor=1,height=3) = (%d,%d), want (0,3)", start, end)
	}
}

func TestVisibleWindowCursorBottom(t *testing.T) {
	v := make([]int, 10)
	for i := range v {
		v[i] = i
	}
	start, end := visibleWindow(v, 9, 3)
	if start != 7 || end != 10 {
		t.Fatalf("visibleWindow(cursor=9,height=3) = (%d,%d), want (7,10)", start, end)
	}
}

func TestVisibleWindowBudgetOne(t *testing.T) {
	v := make([]int, 10)
	for i := range v {
		v[i] = i
	}
	start, end := visibleWindow(v, 5, 1)
	if start != 5 || end != 6 {
		t.Fatalf("visibleWindow(cursor=5,height=1) = (%d,%d), want (5,6)", start, end)
	}
}

func TestVisibleWindowShorterThanBudget(t *testing.T) {
	// Fewer rows than the budget → show everything.
	v := make([]int, 2)
	for i := range v {
		v[i] = i
	}
	start, end := visibleWindow(v, 0, 5)
	if start != 0 || end != 2 {
		t.Fatalf("visibleWindow(cursor=0,height=5,len=2) = (%d,%d), want (0,2)", start, end)
	}
}

func TestVisibleWindowEmpty(t *testing.T) {
	start, end := visibleWindow(nil, 0, 5)
	if start != 0 || end != 0 {
		t.Fatalf("visibleWindow(empty) = (%d,%d), want (0,0)", start, end)
	}
}

func TestUpdateStoresWindowSize(t *testing.T) {
	m := model{windows: testWindows([]string{"a", "b"}), height: 0}
	updated, _ := m.Update(teaWindowSizeMsg(80, 24))
	if updated.(model).height != 24 {
		t.Fatalf("height = %d, want 24", updated.(model).height)
	}
}

// teaWindowSizeMsg builds a tea.WindowSizeMsg for tests.
func teaWindowSizeMsg(w, h int) tea.WindowSizeMsg {
	return tea.WindowSizeMsg{Width: w, Height: h}
}

func testWindows(titles []string) []window {
	ws := make([]window, len(titles))
	for i, s := range titles {
		ws[i] = window{title: s}
	}
	return ws
}

func TestViewTruncatesLongList(t *testing.T) {
	titles := make([]string, 50)
	for i := range titles {
		titles[i] = "win-" + string(rune('a'+i%26)) + string(rune('a'+i/26))
	}
	windows := testWindows(titles)
	// Banner is 5 lines + 1 blank; footer is 1 blank + 1 menu line.
	// Budget at height 20 = 20 − 8 = 12 rows; 2 reserved for indicators
	// → list height 10, cursor 25 visible in the middle.
	m := model{windows: windows, cursor: 25, height: 20}
	out := m.View().Content

	// Header and footer are present.
	if !strings.Contains(out, "/ filter  tab/shift+tab view  enter select  shift+enter penultimate  q quit") {
		t.Fatalf("footer missing:\n%s", out)
	}
	// List is truncated on both sides.
	if !strings.Contains(out, "… 20 above") || !strings.Contains(out, "… 20 below") {
		t.Fatalf("expected truncation indicators, got:\n%s", out)
	}
	// Rows outside the viewport are not rendered.
	if strings.Contains(out, titles[0]) || strings.Contains(out, titles[49]) {
		t.Fatalf("rows outside viewport rendered:\n%s", out)
	}
	// Every rendered row appears exactly once.
	for _, w := range titles {
		if strings.Count(out, w) > 1 {
			t.Fatalf("title %q appears more than once:\n%s", w, out)
		}
	}
}

func TestViewKeepsCursorVisible(t *testing.T) {
	titles := make([]string, 50)
	for i := range titles {
		titles[i] = "win-" + string(rune('a'+i%26)) + string(rune('a'+i/26))
	}
	windows := testWindows(titles)
	for _, cursor := range []int{0, 25, 49} {
		m := model{windows: windows, cursor: cursor, height: 20}
		out := m.View().Content
		// The cursor row must be rendered with the cursor marker.
		if !strings.Contains(out, "> "+collapseHome(titles[cursor])) {
			t.Fatalf("cursor row %d not visible:\n%s", cursor, out)
		}
	}
}

func TestViewTooShortMessage(t *testing.T) {
	m := model{windows: testWindows([]string{"a", "b"}), cursor: 0, height: 4}
	out := m.View().Content
	if !strings.Contains(out, "window not tall enough") {
		t.Fatalf("expected 'window not tall enough', got:\n%s", out)
	}
}

func TestViewShortListNotTruncated(t *testing.T) {
	fm := model{windows: testWindows([]string{"a", "b", "c"}), cursor: 0, height: 80}
	out := fm.View().Content
	for _, w := range fm.windows {
		if !strings.Contains(out, w.title) {
			t.Fatalf("title %q missing from output:\n%s", w.title, out)
		}
	}
}
