# Bottom-anchored footer, reverse `shift+tab`, PR integration — Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Issue:** docs/issues/29.md

**Goal:** Anchor the two-line footer to the terminal's bottom row, add `shift+tab` reverse cycling with wrap in both input modes, and update the key hint; then fold the whole follow-up into the original plan's `pr.md`.

**Architecture:** `View()` pads blank lines between the list section and the footer so the footer's last line is the terminal's last line. A `retreat` on `tabBar` mirrors `advance`, wired to the `"shift+tab"` key in both update handlers. The PR doc of the original tab-views plan is rewritten as the final task.

**Tech Stack:** Go; bubbletea v2 (`charm.land/bubbletea/v2`).

---

### Task 1: `tabBar.retreat` and `shiftTabBack` with wrap

`advance` (tabs.go:97-100) stores the cursor of the tab being left and moves forward with wrap. Add the backward counterpart: same cursor storage, `(pos - 1 + n) % n` wrap so going back from `ALL` lands on the last tab.

**Files:**
- Modify: `tabs.go` (after `advance`, ~line 100), `main.go` (after `switchTab`, ~line 256)
- Test: `tabs_test.go`

- [ ] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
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
	if m2.bar.cursor[1] != 1 {
		t.Fatalf("vim cursor left = %d, want 1", m2.bar.cursor[1])
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`

Expected: FAIL — `b.retreat undefined` (compile error).

- [ ] **Step 3: Write minimal implementation**

In `tabs.go`, after `advance`:

```go
// retreat wraps backwards through the tab list. It stores the cursor of
// the tab being left, like advance.
func (b *tabBar) retreat(cursor int) {
	b.cursor[b.pos] = cursor
	b.pos = (b.pos - 1 + len(b.tabs)) % len(b.tabs)
}
```

In `main.go`, after `switchTab`:

```go
func (m *model) switchTabBack() {
	if len(m.bar.tabs) < 2 {
		return
	}
	m.bar.retreat(m.cursor)
	m.restoreCursor()
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`

Expected: PASS, full suite green.

- [ ] **Step 5: Commit with caveman-commit**

Temp-file sequence from `core-commands`. Message guidance: `feat: shift+tab cycles tabs backwards` — but note the wiring lands in Task 2; this commit is the tabBar/model plumbing only (`feat` is still right: new capability exists for later tasks).

---

### Task 2: Bind `shift+tab` in both key handlers

`tab` is bound at main.go:292 (`updateCursor`) and main.go:332 (`updateFilter`). Bind `"shift+tab"` beside both so reverse cycling also works while the `/` prompt is open. Bubbletea v2 reports the key as `"shift+tab"`.

**Files:**
- Modify: `main.go:281-294` (`updateCursor`), `main.go:332-334` (`updateFilter`)
- Test: `tabs_test.go`

- [ ] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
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

	next, _ := m.updateFilter(tea.KeyPressMsg{Code: tea.KeyShiftTab})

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
```

Note: `tea.KeyShiftTab` is the bubbletea v2 constant whose `String()` is `"shift+tab"`. Verify with `go doc charm.land/bubbletea/v2 KeyShiftTab` before using; if the constant is named differently, use whatever `go doc Key` lists for shift-tab.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`

Expected: FAIL — `pos = 0` already fails (no binding yet, key falls through to printable-rune handling), or `KeyShiftTab undefined` (compile error).

- [ ] **Step 3: Write minimal implementation**

In `updateCursor`, next to the `case "tab":` line (main.go:292):

```go
	case "shift+tab":
		m.switchTabBack()
		return m, nil
```

In `updateFilter`, next to the `case "tab":` line (main.go:332):

```go
	case "shift+tab":
		m.switchTabBack()
```

(The filter handler falls through to its `return m, nil` at line 344, mirroring the existing `case "tab":` binding; keep that style.)

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`

Expected: PASS, full suite green.

- [ ] **Step 5: Commit with caveman-commit**

Temp-file sequence. Message guidance: `feat: bind shift+tab in both input modes` (body: reverse view cycling reachable while the `/` prompt is open).

---

### Task 3: Footer hint wording

Set (from the grill session): the hint reads `tab/shift+tab view` in both modes. Current lines are `/ filter  tab view  q quit` (main.go:437) and `enter select  esc or ctrl+c cancel  / or space combine filters` (main.go:446).

**Files:**
- Modify: `main.go:437`, `main.go:446`
- Test: `footer_test.go`

- [ ] **Step 1: Write the failing test**

In `footer_test.go`, change the assertion in `TestRenderFooterTabs`:

```go
	if !strings.Contains(got, "tab/shift+tab view") {
		t.Fatalf("footer missing combined tab hint:\n%s", got)
	}
```

Append a filter-mode footer test:

```go
func TestRenderFooterFilterHints(t *testing.T) {
	ws := []window{
		{id: 1, title: "vim a"},
		{id: 2, title: "bun b"},
	}
	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"vim"})), filtering: true, filterText: "a"}

	var sb strings.Builder
	m.renderFooter(&sb)
	if !strings.Contains(sb.String(), "tab/shift+tab view") {
		t.Fatalf("filter mode must show tab hint:\n%s", sb.String())
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`

Expected: FAIL — footers still print `tab view`.

- [ ] **Step 3: Write minimal implementation**

In `renderFooter` (main.go:436-446), replace the two hint lines:

```go
	if !m.filtering {
		fmt.Fprintln(b, "/ filter  tab/shift+tab view  q quit")
		return
	}
	fmt.Fprintf(b, "filter: ")
	fields := strings.Split(m.filterText, "/")
	for i, f := range fields {
		fields[i] = fmt.Sprintf("%q", f)
	}
	fmt.Fprint(b, strings.Join(fields, " and "))
	fmt.Fprintln(b, "\nenter select  esc or ctrl+c cancel  / or space combine filters  tab/shift+tab view")
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`

Expected: PASS (the footer line-count constant grows only in the filter hint's text, not its line count).

- [ ] **Step 5: Commit with caveman-commit**

Temp-file sequence. Message guidance: `ui: show shift+tab hint in footer`.

---

### Task 4: Anchor the footer to the bottom row

`View()` (main.go:345-420) prints header, list rows, then the footer with no padding, so in the alt screen the footer floats up whenever the list is shorter than the budget. Count the lines actually spent between header and footer (`listHeight` is reserved at main.go:381) and pad blank lines so the footer ends on the terminal's last row. The `budget < 1` and `listHeight < 1` fallbacks stay unchanged.

**Files:**
- Modify: `main.go:380-416`
- Test: `footer_test.go`

- [ ] **Step 1: Write the failing test**

Append to `footer_test.go`:

```go
func TestViewFooterAnchored(t *testing.T) {
	ws := []window{
		{id: 1, title: "zsh"},
		{id: 2, title: "vim a"},
	}
	m := model{windows: ws, bar: newTabBar(newTabs(ws, []string{"zsh"})), height: 12}

	text := m.View().String()
	if n := countLines(text); n != 12 {
		t.Fatalf("render lines = %d, want 12 (padded to bottom)", n)
	}
	last := strings.LastIndex(text, "\n")
	if last < 0 || !strings.Contains(text[:last], "q quit") {
		t.Fatalf("footer hints not on the final line:\n%q", text)
	}
}
```

Note: `countLines` lives in `view.go`; `m.View()` returns a `tea.View` in bubbletea v2 (main.go:418 builds one from the builder).

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`

Expected: FAIL — `render lines = 6, want 12` (no padding today).

- [ ] **Step 3: Write minimal implementation**

In `View()`, insert between the rows loop / truncation block (main.go:394-414) and the footer print (main.go:416):

```go
	used := 0
	if start > 0 {
		used++
	}
	used += end - start
	if end < len(v) {
		used++
	}
	if len(v) == 0 {
		used++
	}
	for i := 0; i < listHeight-used; i++ {
		fmt.Fprintln(b)
	}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`

Expected: PASS — when the list overflows, `used == listHeight` plus the two indicator lines already equal `budget`, so padding is 0 and existing scroll tests hold; when it underflows, padding fills to the bottom.

- [ ] **Step 5: Commit with caveman-commit**

Temp-file sequence. Message guidance: `ui: pin footer to terminal bottom row` (body: alt screen leaves unpadded rows floating; pad to `listHeight`).

---

### Task 5: Fold the follow-up into the original plan's PR doc

At the end of plan execution — right after `deviations.md` is recorded for both sub-plans — update `docs/plans/20261228-123401_issue-29_tab-views/pr.md` so it describes the feature as it now stands, including this follow-up. Use a new datetime folder for nothing here; this plan's own `pr.md`-equivalent summary lives in that original file.

**Files:**
- Modify: `docs/plans/20261228-123401_issue-29_tab-views/pr.md` (overwrite with the content below)

- [ ] **Step 1: Write the updated PR doc**

Overwrite `docs/plans/20261228-123401_issue-29_tab-views/pr.md` with:

```markdown
# Group window views behind tab-cycled navigation

## Summary

The picker lists every window of the terminal emulator in one flat list,
so finding all vim windows or all path-titled windows means retyping the
same `/` filter in every session. This change groups the visible rows
into views and cycles them with `tab` (forward) and `shift+tab`
(backward, both wrap, both work while the `/` prompt is open):

- `ALL` — every window (start mode).
- One view per command passed to a new `-app comma,separated` flag,
  matched exactly and case-sensitively against the title's first token.
- `PATH` — titles that are a single whitespace-free token resolving to
  an existing path (`os.Stat`); a failing raw stat retries once with a
  leading `~` expanded to `$HOME`.

Views are mutually exclusive (PATH claims path titles first), empty
views are hidden, and the cycle wraps.

## Details

- `tabs.go` holds the classifier (`isPathTitle` with its injectable
  `isPathTitleWith` home-expansion retry, `firstToken`), the tab list
  construction (`newTabs`), and the tab bar (`tabBar`): position, wrap
  around `advance` and `retreat`, per-tab cursor storage.
- `visibleRows` intersects the active view's membership with the `/`
  filter over the title text as displayed (`collapseHomeWith`), so
  per-view filtering matches what the list shows, e.g. `~`.
- `switchTab` / `switchTabBack` are the two points of view switching:
  each stores the cursor of the view being left and restores the cursor
  of the entered view.
- `tab` and `shift+tab` are bound in both key handlers, so switching
  works while the `/` prompt is open, with the prompt and typed filter
  text surviving.
- The footer carries the tab line (` ⌷ ALL | vim | PATH`) with glyph
  marking, a `tab/shift+tab view` hint in both modes, and blank-line
  padding anchoring the two footer lines to the terminal's bottom row.
  Single-view footers skip the tab line but keep the hints.

## Testing

- `tabs_test.go` covers the classifier including `~` expansion, tab list
  construction, both cycling directions with cursor memory, view-aware
  row narrowing per tab kind, switch cursor restore at view edges, and
  both filter-mode bindings.
- `footer_test.go` covers the tab line with glyph, combined hints in
  normal and filter mode, single-tab footers, and the footer being
  padded to the terminal's bottom row.
- `go vet` and `gofmt` clean; full `go test` suite passes.

## Notes

- One deviation from the original plan is documented in
  `docs/plans/20261228-123401_issue-29_tab-views/deviations.md`.
- Post-review fixes (PATH showing everything, `~` titles dropping out,
  filter/raw-text mismatch, missing reverse cycling, floating footer)
  are addressed by
  `docs/plans/20261229-115339_issue-29_tab-view-fixes/`; their
  deviations, if any, live next to that plan.
- Manual acceptance sweep (footer anchoring at several terminal sizes,
  `tab`/`shift+tab` cycling with the prompt open, per-view cursor
  memory in a live Alacritty) still needs a real terminal session.
```

- [ ] **Step 2: Verify**

Read the file back; confirm the plan path `20261229-115339_issue-29_tab-view-fixes` matches the folder this execution is tracking, and adjust the Notes line if the executing folder name differs.

- [ ] **Step 3: Commit with caveman-commit**

Temp-file sequence. Message guidance: `docs(plans): fold fixes into tab-views pr.md` (body: PR doc updated after the follow-up plan's execution and deviations).
