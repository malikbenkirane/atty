# Issue 29 (02) — Tab interaction and footer Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make `tab` cycle views from both key handlers (the `/` prompt stays open through a switch), restore the per-tab remembered cursor, and render the tab list in the footer with the `⌷` glyph and a `tab view` hint.

**Architecture:** One model method `switchTab` is the single point where the bar advances, the cursor is remembered for the tab left, and the cursor is restored for the tab entered (first visible row when the tab was never visited). `updateCursor` and `updateFilter` both delegate the `tab` key to it. The footer gains a tab line printed when more than one tab exists.

**Tech Stack:** Go, bubbletea key handling as in `main.go`, `go test`.

**Issue:** docs/issues/29.md

**Prerequisite:** `01-classify-and-tabs.md` merged — `tabs.go` (`tabBar`, `newTabs`) and the `bar` model field exist.

---

### Task 1: `switchTab` with cursor restore at view edges

**Files:**
- Modify: `main.go` (new method after `updateCursorUp`/handler block)
- Modify: `tabs_test.go`

Remembering a cursor outside the tab's visible rows must not restore it later: clamp falls back to the first visible row via the existing `clampCursor`.

- [ ] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
func TestSwitchTabRemembersCursor(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
		{id: 3, title: "vim c"},
		{id: 4, title: "bun d"},
	}
	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"vim"}) )}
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
	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want 0", m.cursor)
	}

	m.filterText = "b"
	m.switchTab()
	if m.cursor != 0 {
		t.Fatalf("cursor over one row = %d, want 0", m.cursor)
	}
}
```
- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run TestSwitchTab -v`
Expected: FAIL, `m.switchTab undefined`

- [ ] **Step 3: Write minimal implementation**

Add to `main.go`:

```go
func (m *model) switchTab() {
	if len(m.bar.tabs) < 2 {
		return
	}
	m.bar.advance(m.cursor)
	m.restoreCursor()
}

func (m *model) restoreCursor() {
	if c, ok := m.bar.cursor[m.bar.pos]; ok && m.row(c) >= 0 {
		m.cursor = c
		return
	}
	var first int
	for _, i := range m.visibleRows() {
		first = i
		break
	}
	m.cursor = first
	m.clampCursor()
}

func (m model) row(cursor int) int {
	for _, i := range m.visibleRows() {
		if i == cursor {
			return i
		}
	}
	return -1
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run TestSwitchTab -v`
Expected: PASS

- [ ] **Step 5: Commit with caveman-commit**

Use `caveman-commit` for the message, then the `core-commands` sequence: `mktemp`, Read the temp file, Write the message, `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`.

---

### Task 2: `tab` keybinding in both key handlers

**Files:**
- Modify: `main.go:244-258` (`updateCursor`), `main.go:272-301` (`updateFilter`)

`tab` switches views with the filter prompt open and `filterText` untouched.

- [ ] **Step 1: Write the failing test**

Append to `tabs_test.go` (the handlers take a constructed `tea.KeyPressMsg`; build the key directly as the codebase does via `k.String() == "tab"` — the consumers below test delegation through the handler path):

The handlers take a `tea.KeyPressMsg` value directly; the filter test below exercises `updateFilter`, and cursor-mode `tab` is covered through `switchTab` in Task 1.

```go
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
```

Add `"charm.land/bubbletea/v2"` to `tabs_test.go` imports.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run TestFilterTabKeepsPrompt -v`
Expected: FAIL — `'\t'` is a printable rune today, so `case "space"`… no: `k.String()` for a literal tab may arrive as `"tab"` and go to the `default` branch appending `"\t"`, so `pos` stays 0.

- [ ] **Step 3: Write minimal implementation**

In `updateCursor`, add before the fallthrough-return:

```go
	case "tab":
		m.switchTab()
		return m, nil
```

In `updateFilter`, add the same case above `"space"`:

```go
	case "tab":
		m.switchTab()
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run TestFilterTabKeepsPrompt -v`
Expected: PASS

Run: `go test .`
Expected: all PASS (cursor-mode `tab` is covered through `switchTab` tests; no dedicated handler test).

- [ ] **Step 5: Commit with caveman-commit**

Same `core-commands` sequence as Task 1.

---

### Task 3: Footer tab list with glyph and hint

**Files:**
- Modify: `main.go:379-391` (`renderFooter`)

Footer shape when the bar has 2+ tabs: one tab line, then the hints line (or the filter line while filtering). One tab only: footer unchanged.

```
 ⌷ ALL | vim | PATH
/ filter  tab view  q quit
```

Active tab: `⌷` replaces the pipe slot, joined with one space; inactive labels are plain words separated by ` | `.

- [ ] **Step 1: Write the failing test**

Create `footer_test.go`:

```go
package main

import (
	"strings"
	"testing"
)

func TestRenderFooterTabs(t *testing.T) {
	dir := t.TempDir()
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: dir},
	}
	b := newTabBar(newTabs(ws, []string{"vim"}))
	m := model{windows: ws, bar: b}

	var sb strings.Builder
	m.renderFooter(&sb)
	got := sb.String()
	if !strings.Contains(got, "⌷ ALL | vim | PATH") {
		t.Fatalf("footer missing tab line:\n%s", got)
	}
	if !strings.Contains(got, "tab view") {
		t.Fatalf("footer missing tab hint:\n%s", got)
	}
}

func TestRenderFooterSingleTab(t *testing.T) {
	m := model{bar: newTabBar(newTabs([]window{{id: 1, title: "zsh"}}, nil))}

	var sb strings.Builder
	m.renderFooter(&sb)
	if strings.Contains(sb.String(), "⌷") {
		t.Fatalf("single tab must not add a tab line:\n%s", sb.String())
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run TestRenderFooter -v`
Expected: FAIL — footer has no tab line.

- [ ] **Step 3: Write minimal implementation**

Replace `renderFooter` in `main.go`:

```go
func (m model) renderFooter(b *strings.Builder) {
	if len(m.bar.tabs) > 1 {
		fmt.Fprint(b, " ")
		for i, t := range m.bar.tabs {
			if i > 0 {
				fmt.Fprint(b, " | ")
			}
			if i == m.bar.pos {
				fmt.Fprint(b, "⌷ ")
			}
			fmt.Fprint(b, t.label())
		}
		fmt.Fprintln(b)
	}
	if !m.filtering {
		fmt.Fprintln(b, "/ filter  tab view  q quit")
		return
	}
	fmt.Fprintf(b, "filter: ")
	fields := strings.Split(m.filterText, "/")
	for i, f := range fields {
		fields[i] = fmt.Sprintf("%q", f)
	}
	fmt.Fprint(b, strings.Join(fields, " and "))
	fmt.Fprintln(b, "\nenter select  esc or ctrl+c cancel  / or space combine filters")
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run TestRenderFooter -v && go test .`
Expected: PASS, full suite PASS.

- [ ] **Step 5: Commit with caveman-commit**

Same `core-commands` sequence as Task 1.

---

### Task 4: Manual acceptance sweep

**Files:** none

- [ ] **Step 1: Build scripts and binary**

Run: `go generate ./... && go build .`
Expected: `list_windows`, `raise_window`, `close_window` next to the binary.

- [ ] **Step 2: Run the picker with tabs**

Run: `go run . -app <a command you know is open> -tty Alacritty`
Check against the issue's acceptance criteria:

- Footer shows ` ⌷ ALL | <cmd> | PATH` (labels missing only when the group is empty).
- `tab` wraps ALL → cmd → ALL (PATH absent when no path titles).
- `tab` works while the `/` prompt is open; the prompt survives.
- `/` narrows within the active view.
- Cursor is remembered per view and clamped when its row is filtered away.
- `enter` raises the selected window; `q` quits.

Deviations from the issue go to `docs/plans/<DIR>/deviations.md` (create it) rather than unfiled edits.

- [ ] **Step 3: Final commit**

If `deviations.md` was created, commit it with the same `core-commands` sequence. The working copy change for this sub-plan then ends clean.
