package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func TestIsPathTitle(t *testing.T) {
	existing := filepath.Join(t.TempDir(), "proj")
	if err := os.WriteFile(existing, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "absent")

	tests := []struct {
		title string
		want  bool
	}{
		{existing, true},
		{missing, false},
		{"vim /tmp", false},
		{"", false},
		{"/ tmp", false},
	}
	for _, tt := range tests {
		if got := isPathTitle(tt.title); got != tt.want {
			t.Errorf("isPathTitle(%q) = %v, want %v", tt.title, got, tt.want)
		}
	}
}

func TestFirstToken(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{"vim main.go", "vim"},
		{"zsh", "zsh"},
		{"  hx  /tmp", "hx"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := firstToken(tt.title); got != tt.want {
			t.Errorf("firstToken(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
}

func TestNewTabs(t *testing.T) {
	bin := t.TempDir()
	hx := filepath.Join(bin, "hx")
	os.WriteFile(hx, nil, 0o600)

	ws := []window{
		{id: 1, title: "hx " + bin},
		{id: 2, title: "bun run build"},
		{id: 3, title: "bun run dev"},
		{id: 4, title: hx},
	}

	got := labelOf(newTabs(ws, []string{"bun", "hx", "bun", "junk"}))
	want := []string{"ALL", "bun", "hx", "PATH"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("newTabs = %v, want %v", got, want)
	}

	got = labelOf(newTabs(ws, nil))
	want = []string{"ALL", "PATH"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("newTabs default = %v, want %v", got, want)
	}

	none := []window{{id: 1, title: "zsh"}}
	got = labelOf(newTabs(none, nil))
	want = []string{"ALL"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("newTabs command-only = %v, want %v", got, want)
	}
}

func labelOf(tabs []tab) []string {
	labels := make([]string, len(tabs))
	for i, t := range tabs {
		labels[i] = t.label()
	}
	return labels
}

func TestTabBarAdvance(t *testing.T) {
	b := newTabBar(newTabs([]window{{id: 1, title: "a"}}, nil))
	if len(b.tabs) != 1 {
		t.Fatalf("want ALL only: %v", b.tabs)
	}
	b.advance(7)
	if b.pos != 0 {
		t.Fatalf("single tab must not move: pos = %d", b.pos)
	}
	if b.cursor[0] != 7 {
		t.Fatalf("cursor[0] = %d, want 7", b.cursor[0])
	}

	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
	}
	b = newTabBar(newTabs(ws, []string{"vim", "bun"}))
	b.cursor[0] = 5
	b.advance(5)
	if b.pos != 1 {
		t.Fatalf("pos = %d, want 1", b.pos)
	}
	if _, ok := b.cursor[1]; ok {
		t.Fatal("unvisited tab must have no remembered cursor")
	}
	b.advance(9)
	if b.cursor[1] != 9 {
		t.Fatalf("cursor[1] = %d, want 9", b.cursor[1])
	}
	b.advance(1)
	if b.pos != 0 {
		t.Fatalf("pos = %d, want 0 (wraps to ALL)", b.pos)
	}
	if b.cursor[0] != 5 {
		t.Fatalf("cursor[0] = %d, want 5", b.cursor[0])
	}
}

func TestVisibleRowsPerTab(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
		{id: 3, title: "vim c"},
	}
	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"vim"}))}

	if got := m.visibleRows(); !reflect.DeepEqual(got, []int{0, 1, 2}) {
		t.Fatalf("ALL = %v", got)
	}

	m.bar.advance(0)
	if got := m.visibleRows(); !reflect.DeepEqual(got, []int{0, 2}) {
		t.Fatalf("vim = %v", got)
	}

	m.filterText = "c"
	if got := m.visibleRows(); !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("vim filtered = %v", got)
	}
}

func TestSwitchTabRemembersCursor(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
		{id: 3, title: "vim c"},
		{id: 4, title: "bun d"},
	}
	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"vim"}))}
	m.cursor = 2

	m.switchTab()
	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want 0 (first entry of vim)", m.cursor)
	}
	m.cursor = 4

	m.switchTab()
	if m.bar.cursor[1] != 4 {
		t.Fatalf("vim cursor left = %d, want 4", m.bar.cursor[1])
	}
	if m.cursor != 2 {
		t.Fatalf("cursor = %d, want remembered 2 for ALL", m.cursor)
	}
}

func TestSwitchTabEdges(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
	}
	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"blink", "bun"}))}
	m.cursor = 1

	m.switchTab()
	if pos := m.bar.pos; pos != 1 {
		t.Fatalf("pos = %d, want 1 (skips absent blink)", pos)
	}
	if m.cursor != 1 {
		t.Fatalf("cursor = %d, want 1 (first visible row of bun)", m.cursor)
	}

	m.filterText = "b"
	m.switchTab()
	if m.cursor != 1 {
		t.Fatalf("cursor over one row = %d, want 1", m.cursor)
	}
}

func TestFilterTabKeepsPrompt(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
	}
	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"vim"})), filtering: true}
	m.filterText = "/use"
	m.cursor = 0

	next, _ := m.updateFilter(tea.KeyPressMsg{Code: '\t'})

	got := next.(model)
	if got.bar.pos != 1 {
		t.Fatalf("pos = %d, want 1", got.bar.pos)
	}
	if got.filterText != "/use" {
		t.Fatalf("filterText = %q, want %q", got.filterText, "/use")
	}
	if !got.filtering {
		t.Fatal("prompt must stay open")
	}
}

func TestMatchesTabKinds(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "f")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: f},
	}

	bar := newTabBar(newTabs(ws, []string{"vim"}))
	if len(bar.tabs) != 3 {
		t.Fatalf("tabs = %v, want ALL, vim, PATH", labelOf(bar.tabs))
	}
	bar.advance(0)
	bar.advance(0)
	if bar.pos != 2 {
		t.Fatalf("pos = %d, want 2 (PATH)", bar.pos)
	}
	m := model{windows: ws, bar: bar}
	if got := m.visibleRows(); !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("PATH rows = %v, want [1]", got)
	}

	m2 := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"vim"}))}
	if got := m2.visibleRows(); !reflect.DeepEqual(got, []int{0, 1}) {
		t.Fatalf("ALL rows = %v, want [0 1]", got)
	}
}

func TestIsPathTitleWith(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "sub", "f"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(t.TempDir(), "proj")
	if err := os.WriteFile(existing, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		title string
		want  bool
	}{
		{existing, true},
		{"~/sub/f", true},
		{"~/absent", false},
		{"~", false},
		{"~x/sub/f", false},
		{"vim main.go", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := isPathTitleWith(tt.title, home); got != tt.want {
			t.Errorf("isPathTitleWith(%q) = %v, want %v", tt.title, got, tt.want)
		}
	}

	if got := isPathTitleWith("~/sub/f", ""); got {
		t.Error("empty home must not expand, want false")
	}
}

func TestFilterMatchesDisplayText(t *testing.T) {
	home := t.TempDir()
	ws := []window{
		{id: 1, title: filepath.Join(home, "user")},
		{id: 2, title: "vim user"},
	}
	bar := newTabBar(newTabs(ws, nil))
	m := model{windows: ws, bar: bar, home: home, filterText: "~"}
	if got := m.visibleRows(); !reflect.DeepEqual(got, []int{0}) {
		t.Fatalf("filter ~ after display = %v, want [0]", got)
	}

	m.filterText = "user/user"
	if got := m.visibleRows(); !reflect.DeepEqual(got, []int{0, 1}) {
		t.Fatalf("display substrings = %v, want [0 1]", got)
	}

	m.filterText = "vim"
	if got := m.visibleRows(); !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("filter vim = %v, want [1]", got)
	}
}

func TestTabBarRetreat(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
	}
	b := newTabBar(newTabs(ws, []string{"vim", "bun"}))

	b.retreat(3)
	if b.pos != 2 {
		t.Fatalf("pos = %d, want 2 (wrap back from ALL)", b.pos)
	}

	b.retreat(5)
	if b.pos != 1 {
		t.Fatalf("pos = %d, want 1", b.pos)
	}
	if b.cursor[2] != 5 {
		t.Fatalf("cursor[2] = %d, want 5", b.cursor[2])
	}

	b.retreat(9)
	if b.pos != 0 {
		t.Fatalf("pos = %d, want 0 (full wrap)", b.pos)
	}

	single := newTabBar(newTabs([]window{{id: 1, title: "a"}}, nil))
	single.retreat(1)
	if single.pos != 0 {
		t.Fatalf("single tab pos = %d, want 0", single.pos)
	}
}

func TestSwitchTabBack(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
	}

	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"vim"}))}
	m.cursor = 0
	m.switchTabBack()
	if m.bar.pos != 1 {
		t.Fatalf("pos = %d, want 1 (last tab)", m.bar.pos)
	}
	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want 0 (first visible of vim)", m.cursor)
	}

	m2 := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"vim"}))}
	m2.cursor = 1
	m2.switchTabBack()
	m2.switchTabBack()
	if m2.bar.pos != 0 {
		t.Fatalf("pos = %d, want 0 (wrapped to ALL)", m2.bar.pos)
	}
	if m2.bar.cursor[1] != 0 {
		t.Fatalf("vim cursor left = %d, want 0 (first visible of vim)", m2.bar.cursor[1])
	}
}

func TestFilterShiftTabKeepsPrompt(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
	}
	tabs := newTabs(ws, []string{"vim"})
	bar := newTabBar(tabs)
	bar.advance(0) // ALL -> vim
	m := model{windows: ws, bar: bar, filtering: true}
	m.filterText = "/use"
	m.cursor = 0

	next, _ := m.updateFilter(tea.KeyPressMsg{Code: tea.KeyTab, Mod: uv.ModShift})

	got := next.(model)
	if got.bar.pos != 0 {
		t.Fatalf("pos = %d, want 0 (back from vim)", got.bar.pos)
	}
	if got.filterText != "/use" {
		t.Fatalf("filterText = %q, want %q", got.filterText, "/use")
	}
	if !got.filtering {
		t.Fatal("prompt must stay open")
	}
}
