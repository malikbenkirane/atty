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
