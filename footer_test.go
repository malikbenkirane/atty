package main

import (
	"strings"
	"testing"
)

func TestRenderTabsMultiWithCaboose(t *testing.T) {
	dir := t.TempDir()
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: dir},
	}
	b := newTabBar(newTabs(ws, []string{"vim"}))
	m := model{windows: ws, bar: b}

	var sb strings.Builder
	m.renderTabs(&sb)
	got := sb.String()
	if !strings.Contains(got, "▸ ALL | ") {
		t.Fatalf("tab row missing active ALL tab:\n%s", got)
	}
}

func TestRenderTabsSingleHiddenFooter(t *testing.T) {
	m := model{bar: newTabBar(newTabs([]window{{id: 1, title: "zsh"}}, nil))}

	var sb strings.Builder
	m.renderTabs(&sb)
	if sb.String() != "" {
		t.Fatalf("single tab must not add a tab row:\n%s", sb.String())
	}
}

func TestRenderFooterFilterHints(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
	}
	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"vim"})), filtering: true, filterText: "a"}

	var sb strings.Builder
	m.renderFooter(&sb)
	if strings.Contains(sb.String(), "\x1b[2m") {
		t.Fatalf("footer must not contain a tab row:\n%s", sb.String())
	}
	if !strings.Contains(sb.String(), "tab/shift+tab view") {
		t.Fatalf("filter mode must show tab hint:\n%s", sb.String())
	}
}

func TestViewFooterAnchored(t *testing.T) {
	ws := []window{
		{id: 1, title: "zsh"},
		{id: 2, title: "vim a"},
	}
	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"zsh"})), height: 12}

	text := m.View().Content
	if n := countLines(text); n != 12 {
		t.Fatalf("render lines = %d, want 12 (padded to bottom)", n)
	}
	last := strings.LastIndex(text, "\n")
	if last < 0 || !strings.Contains(text[:last], "q quit") {
		t.Fatalf("footer hints not on the final line:\n%q", text)
	}
}
