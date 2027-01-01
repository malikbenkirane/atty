package main

import (
	"strings"
	"testing"
)

func TestRenderTabs(t *testing.T) {
	// newTabs over "vim a"/"bun b" with -app bun yields tabs [ALL, bun]:
	// neither title is a path title and both first tokens are commands.
	bar := newTabBar(newTabs(testWindows([]string{"vim a", "bun b"}), []string{"bun"}))
	bar.pos = 1 // active: bun

	var b strings.Builder
	m := model{bar: bar}
	m.renderTabs(&b)
	got := b.String()

	// Active second tab: marked with ▸ and undimmed; the first tab dimmed.
	want := " \x1b[2mALL\x1b[0m | ▸ bun\n"
	if got != want {
		t.Fatalf("renderTabs = %q, want %q", got, want)
	}
}

// TestRenderTabsFirstActive builds tabs by hand: newTabs calls isPathTitle,
// which stats the filesystem and would depend on $HOME contents.
func TestRenderTabsFirstActive(t *testing.T) {
	tabby := []tab{{kind: tabAll}, {kind: tabCommand, command: "bun"}, {kind: tabPath}}
	bar := newTabBar(tabby)
	bar.pos = 0

	var b strings.Builder
	m := model{bar: bar}
	m.renderTabs(&b)
	got := b.String()

	want := "▸ ALL | \x1b[2mbun\x1b[0m | \x1b[2mPATH\x1b[0m\n"
	if got != want {
		t.Fatalf("renderTabs = %q, want %q", got, want)
	}
}

func TestRenderTabsSingleHidden(t *testing.T) {
	bar := newTabBar(newTabs(testWindows([]string{"vim a"}), nil))
	var b strings.Builder
	m := model{bar: bar}
	m.renderTabs(&b)
	if b.String() != "" {
		t.Fatalf("single-tab row must render nothing, got %q", b.String())
	}
}

func TestViewTabsInHeader(t *testing.T) {
	bar := newTabBar(newTabs(testWindows([]string{"vim a", "bun b"}), []string{"bun"}))
	bar.pos = 1
	m := model{windows: testWindows([]string{"vim a", "bun b"}), bar: bar, cursor: 0, height: 80}
	out := m.View().Content

	bannerLines := strings.Split(strings.TrimSuffix(banner, "\n"), "\n")
	bannerTail := bannerLines[len(bannerLines)-1]

	// Order: banner tail, blank, tab row, blank, then the first list row.
	tabRow := " \x1b[2mALL\x1b[0m | ▸ bun"
	bannerIdx := strings.Index(out, bannerTail)
	tabsIdx := strings.Index(out, tabRow)
	// Active bun tab filters the list to bun windows, so the first row is "  bun b".
	rowIdx := strings.Index(out, "  bun b")
	if bannerIdx < 0 || tabsIdx < 0 || rowIdx < 0 {
		t.Fatalf("missing landmarks:\n%s", out)
	}
	if !(bannerIdx < tabsIdx && tabsIdx < rowIdx) {
		t.Fatalf("tabs not between banner and list:\n%s", out)
	}
	// The footer hints still render, and the footer does not contain the tab row.
	if !strings.Contains(out, "/ filter  tab/shift+tab view  enter select  shift+enter penultimate  q quit") {
		t.Fatalf("footer hints missing:\n%s", out)
	}
	if strings.Contains(out, "▸ bun") && strings.Index(out, "/ filter") < strings.Index(out, "▸ bun") {
		t.Fatalf("tab row leaked into the footer:\n%s", out)
	}
}

func TestViewTooShortDropsTabRow(t *testing.T) {
	bar := newTabBar(newTabs(testWindows([]string{"vim a", "bun b"}), []string{"bun"}))
	m := model{windows: testWindows([]string{"vim a", "bun b"}), bar: bar, cursor: 0, height: 4}
	out := m.View().Content
	if strings.Contains(out, "▸") || strings.Contains(out, "\x1b[2m") {
		t.Fatalf("tab row must be dropped in the too-short frame:\n%s", out)
	}
	if !strings.Contains(out, "window not tall enough") {
		t.Fatalf("expected too-short message:\n%s", out)
	}
}

func TestViewNarrowBudgetKeepsTabRow(t *testing.T) {
	// Guard for the issue decision: the listHeight < 1 frame keeps the full
	// header including the tab row. Calibrated empirically: header with tabs
	// plus footer spans 11 lines, so height 11 is the trigger; heights 4-10
	// hit the compact budget < 1 frame, heights 12+ render the normal frame.
	bar := newTabBar(newTabs(testWindows([]string{"vim a", "bun b"}), []string{"bun"}))
	for _, h := range []int{11} {
		m := model{windows: testWindows([]string{"vim a", "bun b"}), bar: bar, cursor: 0, height: h}
		out := m.View().Content
		if !strings.Contains(out, "window not tall enough") {
			t.Fatalf("height %d: expected a not-tall-enough frame:\n%s", h, out)
		}
		if !strings.Contains(out, " ALL") {
			t.Fatalf("height %d: tab row missing:\n%s", h, out)
		}
	}
}
