# Issue 29 (01) — Classify titles and tab state Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Classify window titles into PATH and first-token-command groups and build the tab state (ALL → `-app` commands → PATH) that the interaction plan consumes.

**Architecture:** One new file `tabs.go` holds the classifier, the tab list, and the tab bar (cycle + per-tab cursor storage, not yet wired to keys). `main.go` gains the `-app` flag and calls the classifier from `visibleRows`, so the row list narrows by the active tab.

**Tech Stack:** Go, standard library only, `go test`.

**Issue:** docs/issues/29.md

---

### Task 1: PATH classifier

**Files:**
- Create: `tabs.go`
- Create: `tabs_test.go`

A title is PATH when it is one whitespace-free token and `os.Stat` resolves it. Empty titles are not paths.

- [ ] **Step 1: Write the failing test**

Create `tabs_test.go`:

```go
package main

import (
	"os"
	"path/filepath"
	"testing"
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
```

Relative paths resolve against the test working directory; use only paths built from `t.TempDir()` in tests so boolean results stay predictable.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run TestIsPathTitle -v`
Expected: FAIL, `undefined: isPathTitle`

- [ ] **Step 3: Write minimal implementation**

Create `tabs.go`:

```go
package main

import (
	"os"
	"strings"
)

func isPathTitle(title string) bool {
	if title == "" {
		return false
	}
	if strings.ContainsAny(title, " \t") {
		return false
	}
	_, err := os.Stat(title)
	return err == nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run TestIsPathTitle -v`
Expected: PASS

- [ ] **Step 5: Commit with caveman-commit**

Use `caveman-commit` for the message, then the `core-commands` sequence: `mktemp`, Read the temp file, Write the message, `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`.

---

### Task 2: First token

**Files:**
- Modify: `tabs.go`
- Modify: `tabs_test.go`

The COMMAND of a title is its first whitespace-delimited token.

- [ ] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run TestFirstToken -v`
Expected: FAIL, `undefined: firstToken`

- [ ] **Step 3: Write minimal implementation**

Append to `tabs.go`:

```go
func firstToken(title string) string {
	f := strings.Fields(title)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run TestFirstToken -v`
Expected: PASS

- [ ] **Step 5: Commit with caveman-commit**

Same `core-commands` sequence as Task 1.

---

### Task 3: Tab list construction

**Files:**
- Modify: `tabs.go`
- Modify: `tabs_test.go`

The tab list is ALL, one command tab per `-app` entry (exact, case-sensitive first-token match on non-PATH windows, flag order, no duplicates), then PATH only when at least one window title is a path. Empty command tabs are dropped; no catch-all COMMAND tab.

- [ ] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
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
```

Add `"reflect"` to the imports of `tabs_test.go`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run TestNewTabs -v`
Expected: FAIL, `undefined: newTabs` (and `tab`, `label`)

- [ ] **Step 3: Write minimal implementation**

Append to `tabs.go`:

```go
type tabKind int

const (
	tabAll tabKind = iota
	tabCommand
	tabPath
)

type tab struct {
	kind    tabKind
	command string
}

func (t tab) label() string {
	switch t.kind {
	case tabAll:
		return "ALL"
	case tabPath:
		return "PATH"
	default:
		return t.command
	}
}

func newTabs(windows []window, apps []string) []tab {
	commands := make(map[string]bool)
	var havePath bool
	for _, w := range windows {
		if isPathTitle(w.title) {
			havePath = true
			continue
		}
		commands[firstToken(w.title)] = true
	}

	tabs := []tab{{kind: tabAll}}
	for _, a := range apps {
		if a == "" || !commands[a] {
			continue
		}
		have := false
		for _, t := range tabs {
			have = have || (t.kind == tabCommand && t.command == a)
		}
		if !have {
			tabs = append(tabs, tab{kind: tabCommand, command: a})
		}
	}
	if havePath {
		tabs = append(tabs, tab{kind: tabPath})
	}
	return tabs
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run TestNewTabs -v`
Expected: PASS

- [ ] **Step 5: Commit with caveman-commit**

Same `core-commands` sequence as Task 1.

---

### Task 4: Tab bar cycle with per-tab cursor storage

**Files:**
- Modify: `tabs.go`
- Modify: `tabs_test.go`

The tab bar remembers the cursor left behind when leaving a tab and never reported one for a tab nobody visited. It stores raw cursor values; resolving them against the visible rows is the interaction plan's job.

- [ ] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run TestTabBarAdvance -v`
Expected: FAIL, `undefined: newTabBar`

- [ ] **Step 3: Write minimal implementation**

Append to `tabs.go`:

```go
type tabBar struct {
	tabs   []tab
	pos    int
	cursor map[int]int
}

func newTabBar(tabs []tab) *tabBar {
	return &tabBar{tabs: tabs, cursor: make(map[int]int)}
}

func (b *tabBar) active() tab {
	return b.tabs[b.pos]
}

// advance wraps around the tab list. It stores the cursor of the tab
// being left and reports nothing for the tab being entered.
func (b *tabBar) advance(cursor int) {
	b.cursor[b.pos] = cursor
	b.pos = (b.pos + 1) % len(b.tabs)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run TestTabBarAdvance -v`
Expected: PASS

- [ ] **Step 5: Commit with caveman-commit**

Same `core-commands` sequence as Task 1.

---

### Task 5: Wire `-app`, tab state into the model, and view-aware row narrowing

**Files:**
- Modify: `main.go:30-44` (flags), `main.go:113-124` (model init), `main.go:174-206` (`visibleRows`)
- Modify: `tabs.go`

`visibleRows` intersects the active tab membership with the existing `/` filter. The ALL tab passes everything. Filtering alone no longer resets the cursor as a side effect of membership changes; `clampCursor` already handles that.

- [ ] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run TestVisibleRowsPerTab -v`
Expected: FAIL on `m.bar` — the model has no `bar` field yet.

- [ ] **Step 3: Implement**

In `main.go`, extend the model struct and the flag set:

```go
type model struct {
	tty        string
	windows    []window
	bar        *tabBar
	cursor     int
	filtering  bool
	filterText string
	done       *bool
	history    repo
	err        error
	height     int
}
```

> NOTE (2026-12-31): the two-row swap referenced below was removed by
> docs/issues/34.md; treat "after the two-row swap" as "after recency
> sorting".

After `m.windows = sortWindows(m.windows, rank, len(recents))` and the two-row swap, add:

```go
	var apps []string
	if *flagApp != "" {
		apps = strings.Split(*flagApp, ",")
	}
	m.bar = newTabBar(newTabs(m.windows, apps))
```

Declare the flag next to the others:

```go
	flagApp := flag.String("app", "", "comma-separated commands for tab views, e.g. vim,bun")
```

Replace `visibleRows` in `main.go`:

```go
func (m model) matchesTab(i int) bool {
	t := m.bar.active()
	switch t.kind {
	case tabAll:
		return true
	case tabPath:
		return isPathTitle(m.windows[i].title)
	default:
		return !isPathTitle(m.windows[i].title) && firstToken(m.windows[i].title) == t.command
	}
}

func (m model) visibleRows() []int {
	var visible []int
	for i := range len(m.windows) {
		if !m.matchesTab(i) {
			continue
		}
		if m.filterText == "" {
			visible = append(visible, i)
			continue
		}
		ok := true
		for s := range strings.SplitSeq(m.filterText, "/") {
			ok = ok && strings.Contains(m.windows[i].title, s)
		}
		if ok {
			visible = append(visible, i)
		}
	}
	return visible
}
```

- [ ] **Step 4: Run all tests and build**

Run: `go test . && go build .`
Expected: tests PASS, build succeeds (the flag is unused until the interaction plan wires keys — that is fine; `flagApp` is referenced above).

- [ ] **Step 5: Manual smoke**

Run: `go run . -app vim -tty Alacritty` (needs `list_windows` nearby: `go generate ./...` first if missing). The list renders as today; footer is unchanged; no key switches tabs yet — expected at this sub-plan boundary.

- [ ] **Step 6: Commit with caveman-commit**

Same `core-commands` sequence as Task 1.
