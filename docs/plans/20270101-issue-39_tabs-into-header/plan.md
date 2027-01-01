# Issue 39: Tab Row Moves From Footer Into Header Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move the tab row from the footer into the header, directly under the banner, with a new active-tab indication: dimmed inactive labels plus an undimmed `▸`-marked active label.

**Architecture:** The tab rendering block moves out of `renderFooter` (main.go) into a new `renderTabs` method. The header buffer in `View` gains the tab row and its trailing blank separator when more than one tab exists; the `budget < 1` degenerate frame uses a compact header without the tab row. Footer keeps its blank separator and hints/filter prompt minus the tab row.

**Tech Stack:** Go (bubbletea v2), package main tests with `go test`.

**Issue:** docs/issues/39.md

**Geometry notes for the implementer:**

- No-tabs case (bar nil or one ALL tab, which is every existing test): header stays banner + blank; footer stays blank + hints. All existing assertions keep passing unchanged.
- Tabs-present case: header becomes banner + blank + tab row + blank; the footer loses the tab row but keeps its leading blank line, so the total fixed-height line count is unchanged from today (one line moved, not added).
- The `⌷ ` marker is replaced: active tab is plain, prefixed `▸ `; inactive tabs are dimmed wrap: `\x1b[2m` + label + `\x1b[0m`. Separators stay ` | ` (dim markings do not apply to separators).

---

### Task 1: Extract and rewrite `renderTabs` with the new glyph

**Files:**
- Modify: `main.go` (add `renderTabs` above `renderFooter`, around line 490)
- Modify: `main_test.go` or create `tabs_render_test.go` (new test file `tabs_render_test.go` at repo root)
- Test: `go test . -run TestRenderTabs -v`

- [ ] **Step 1: Write the failing test**

Create `tabs_render_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run TestRenderTabs -v`
Expected: FAIL, `undefined: m.renderTabs`

- [ ] **Step 3: Implement renderTabs**

Add to `main.go` above `renderFooter`:

```go
func (m model) renderTabs(b *strings.Builder) {
	if m.bar == nil || len(m.bar.tabs) <= 1 {
		return
	}
	fmt.Fprint(b, " ")
	for i, t := range m.bar.tabs {
		if i > 0 {
			fmt.Fprint(b, " | ")
		}
		if i == m.bar.pos {
			fmt.Fprint(b, "▸ ")
			fmt.Fprint(b, t.label())
			continue
		}
		fmt.Fprint(b, "\x1b[2m")
		fmt.Fprint(b, t.label())
		fmt.Fprint(b, "\x1b[0m")
	}
	fmt.Fprintln(b)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run TestRenderTabs -v`
Expected: PASS (3 tests)

- [ ] **Step 5: Run the full suite**

Run: `go test ./...`
Expected: PASS (renderTabs is not yet wired, so nothing else changes)

- [ ] **Step 6: Commit**

Use `caveman-commit` for the message, then the `core-commands` commit sequence: `mktemp`, Read the temp file, Write the message, `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`.

---

### Task 2: Wire the tab row into the header in `View`

**Files:**
- Modify: `main.go:395-426` (`View`, header buffer and the `budget < 1` degenerate frame)
- Modify: `tabs_render_test.go` (add the layout test)
- Test: `go test . -run TestViewTabsInHeader -v`

- [ ] **Step 1: Write the failing layout test**

Append to `tabs_render_test.go`:

```go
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
	rowIdx := strings.Index(out, "  vim a")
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
```

Also calibrate against reality: the exact banner geometry in `TestViewTabsInHeader` (the banner's last line and the blank separators) is asserted only by ordering indices, not by exact-string equality, so it should not need adjustment for banner art details. If `newTabs` picks up a PATH tab in your sandbox (path detection depends on cwd contents via `os.Stat` on the title string itself, titles "vim a"/"bun b" contain spaces so `isPathTitle` returns false without any stat), the test fails loudly; if so, replace `newTabs(...)` with the hand-built `[]tab` used in `TestRenderTabsFirstActive`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run 'TestViewTabs' -v`
Expected: FAIL (tab row still in the footer; ordering assertion fails)

- [ ] **Step 3: Implement the header wiring**

In `View` (main.go:395-408), replace the header render block:

```go
	// Render header into a separate buffer so we can measure its line count.
	var header strings.Builder
	fmt.Fprintln(&header, banner)
	fmt.Fprintln(&header) // blank separator, as before
```

with:

```go
	// Render header into a separate buffer so we can measure its line count.
	var header strings.Builder
	fmt.Fprintln(&header, banner)
	fmt.Fprintln(&header) // blank separator, as before
	m.renderTabs(&header)
	if m.bar != nil && len(m.bar.tabs) > 1 {
		fmt.Fprintln(&header) // blank separator after the tab row
	}
```

Immediately after the `footer` buffer block, add:

```go
	// Compact header without the tab row, for the degenerate too-short frame.
	var compactHeader strings.Builder
	fmt.Fprintln(&compactHeader, banner)
	fmt.Fprintln(&compactHeader)
```

In the `budget < 1` branch, switch to the compact header:

```go
	if budget < 1 {
		fmt.Fprint(b, compactHeader.String())
		fmt.Fprintln(b, "window not tall enough")
		fmt.Fprint(b, footer.String())
		return tea.NewView(b.String())
	}
```

The `listHeight < 1` branch and the main render path keep printing `header.String()`, which now contains the tab row. Only the `budget < 1` branch changes.

Then remove the tab block from `renderFooter` (main.go:490-503), leaving:

```go
func (m model) renderFooter(b *strings.Builder) {
	if !m.filtering {
		fmt.Fprintln(b, "/ filter  tab/shift+tab view  enter select  shift+enter penultimate  q quit")
		return
	}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run 'TestViewTabs' -v`
Expected: PASS

- [ ] **Step 5: Run the full suite and vet**

Run: `go test ./... && go vet ./...`
Expected: PASS, no diagnostics. Existing tests must pass unchanged (no-bars models produce the old layout exactly).

- [ ] **Step 6: Calibrate truncation-test geometry only if it fails**

`TestViewTruncatesLongList` (view_test.go:129) has a model with no bar, so its arithmetic is untouched. If it fails anyway, the comment arithmetic in the test (banner line count) drifted from the banner string; fix the comment and expectation only after verifying the real banner length, and record the reason in a deviations note.

- [ ] **Step 7: Commit**

`caveman-commit` message via the `core-commands` temp-file sequence, then `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`.

---

### Task 3: Check the degenerate `listHeight < 1` frame renders tabs

**Files:**
- Modify: `tabs_render_test.go` (add one test)
- Test: `go test . -run TestViewNarrowBudget -v`

- [ ] **Step 1: Write the failing test**

```go
func TestViewNarrowBudgetKeepsTabRow(t *testing.T) {
	// Guard for the issue decision: the listHeight < 1 frame keeps the full
	// header including the tab row. Heights bounded 9..12 are expected to
	// cover the frame's triggers; calibrate empirically if not.
	bar := newTabBar(newTabs(testWindows([]string{"vim a", "bun b"}), []string{"bun"}))
	for _, h := range []int{9, 10, 11, 12} {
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
```

Imperative: this test encodes the decision from the issue — the `listHeight < 1` frame keeps the full header including the tab row. Implementation already satisfies it from Task 2 (that branch prints `header.String()`), so expect this to pass immediately; it is a guard against later regressions. If it fails because the frame never triggers at heights 9-12, run `go test . -run TestViewNarrowBudget -v`, read which heights did not produce the message, and calibrate `heights` to include the real trigger height (the banner is currently 6 content lines plus separators; footer adds 2 with tabs present in the header). Do not widen the loop beyond small heights.

- [ ] **Step 2: Run test**

Run: `go test . -run TestViewNarrowBudget -v`
Expected: PASS (guard test; implementation landed in Task 2)

- [ ] **Step 3: Commit**

`caveman-commit` via `core-commands` temp-file sequence.

---

### Task 4: Manual smoke check and closeout

**Files:**
- Read-only checks; possibly `README.md` if wording describes layout
- No new test file changes

- [ ] **Step 1: Build and run once**

Run: `go build . && ./atty -no-close`
Verify visually: tabs appear under the banner; footer shows only hints; active tab is bright with `▸` and inactive tabs are dim; tab/shift+tab cycles and the indicator follows.

- [ ] **Step 2: Smoke the degenerate frame**

Shrink the terminal vertically until the "window not tall enough" frame appears (tabs present): the tab row must be absent there. Regrow to see the tab row return.

- [ ] **Step 3: README check**

Grep README.md for layout/footer/tab wording:

Run: `grep -n -i "footer\|tab" README.md`
If any user-facing sentence describes the tab row position at the bottom of the screen, update it to the header placement (do not touch key tables; keys are unchanged). If no such prose exists, no README change.

- [ ] **Step 4: Commit any README change**

If README changed, commit with `caveman-commit` via the `core-commands` sequence. Otherwise finish with no commit.

---

## Handoff

After Task 4, run the full suite one last time, update the plan checkboxes, and prepare `pr.md` + `deviations.md` in this directory if the execution drifted.
