# 02 — Shift+Enter Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Issue:** docs/issues/34.md

**Goal:** `shift+enter` raises the second-most-recent *distinct* title (the first list row whose title differs from row 0's title), logged to the access history like any raise; works in cursor mode and in filter mode.

**Architecture:** A pure helper `secondDistinctIndex(windows []window, first string) int` finds the target row (semantic: distinct titles, not row index — docs/issues/34.md Q3.1 option 2). `model` gains an `altIndex` computed once at startup, right after recency sorting (ordering is startup-frozen, so the target never moves). `raiseAndExit` splits into `raiseAndExitAt(index)`; both `updateCursor` and `updateFilter` route `shift+enter` through it, which keeps the normal `Log` call (issue 34 Q3.4 option 1).

**Tech Stack:** Go, bubbletea v2 (`tea.KeyPressMsg`; bubbletea reports the `shift+enter` key string).

---

### Task 1: `secondDistinctIndex` helper

**Files:**
- Create (or extend): `windows.go`
- Test: `windows_test.go`

- [ ] **Step 1: Write the failing test**

Append to `windows_test.go`:

```go
func TestSecondDistinctIndex(t *testing.T) {
	ws := []window{
		{id: 1, title: "b"},
		{id: 2, title: "b"},
		{id: 3, title: "a"},
		{id: 4, title: "c"},
	}
	if got := secondDistinctIndex(ws, ws[0].title); got != 2 {
		t.Fatalf("secondDistinctIndex = %d, want 2 (first row with a title != %q)", got, ws[0].title)
	}
}

func TestSecondDistinctIndexMissing(t *testing.T) {
	if got := secondDistinctIndex([]window{{id: 1, title: "a"}}, "a"); got != -1 {
		t.Fatalf("single-row list: got %d, want -1", got)
	}
	if got := secondDistinctIndex(nil, "a"); got != -1 {
		t.Fatalf("empty list: got %d, want -1", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL with `undefined: secondDistinctIndex`

- [ ] **Step 3: Write the helper**

Append to `windows.go`:

```go
// secondDistinctIndex returns the index of the first window whose title
// differs from first, or -1 when every window (or none) matches first.
func secondDistinctIndex(windows []window, first string) int {
	for i, w := range windows {
		if w.title != first {
			return i
		}
	}
	return -1
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit with caveman-commit**

Message:

```
feat(windows): add secondDistinctIndex helper
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 2: model wiring and raise paths

**Files:**
- Modify: `main.go` (`model` struct ~line 154, `raiseAndExit` at main.go:322, `updateCursor` at main.go:300, `updateFilter` at main.go:335, `run()` after the rank block added in sub-plan 01 Task 4)

- [ ] **Step 1: Add the model field**

Change the `model` struct to add `altIndex`:

```go
type model struct {
	tty        string
	windows    []window
	bar        *tabBar
	cursor     int
	altIndex   int
	filtering  bool
	filterText string
	done       *bool
	history    repo
	err        error
	height     int
	home       string
}
```

- [ ] **Step 2: Compute the target at startup**

In `run()`, immediately after `m.windows = sortWindows(m.windows, rank, len(recents))` (no swap remains there after sub-plan 01 Task 4), add:

```go
	m.altIndex = -1
	if len(m.windows) > 0 {
		m.altIndex = secondDistinctIndex(m.windows, m.windows[0].title)
	}
```

- [ ] **Step 3: Split the raise path**

Replace `raiseAndExit` (main.go:322-334) with:

```go
func (m model) raiseAndExitAt(index int) (tea.Model, tea.Cmd) {
	w := m.windows[index]
	if err := m.history.Log(w.title); err != nil {
		m.err = fmt.Errorf("history: log: %w", err)
		return m, nil
	}
	if err := runWindowScript("raise_window", m.tty, w.id); err != nil {
		m.err = fmt.Errorf("raise_window: %w", err)
		return m, nil
	}
	*m.done = true
	return m, tea.Quit
}

func (m model) raiseAndExit() (tea.Model, tea.Cmd) {
	return m.raiseAndExitAt(m.cursor)
}
```

- [ ] **Step 4: Handle the key**

In `updateCursor`, add a case after `"enter"`:

```go
	case "shift+enter":
		if m.altIndex >= 0 {
			return m.raiseAndExitAt(m.altIndex)
		}
		return m, nil
```

In `updateFilter`, add the same case after `"enter"`:

```go
	case "shift+enter":
		if m.altIndex >= 0 {
			return m.raiseAndExitAt(m.altIndex)
		}
		return m, nil
```

The raise goes through the same `m.history.Log` call, so sides swap on the next open (alt-tab semantics).

- [ ] **Step 5: Update the footer hints**

In `renderFooter`, update the two help lines:

```go
		fmt.Fprintln(b, "/ filter  tab/shift+tab view  enter select  shift+enter penultimate  q quit")
```

```go
	fmt.Fprintln(b, "enter select  shift+enter penultimate  esc or ctrl+c cancel  / or space combine filters  tab/shift+tab view")
```

- [ ] **Step 6: Run tests and build**

Run: `go test ./... && go vet ./... && go build ./...`
Expected: PASS, no findings

- [ ] **Step 7: Manual verification**

Run the installed picker (`go install` then launch `atty` from within Alacritty), raise window A, then B from the picker, reopen `atty` and press `shift+enter` with the filter field empty.

Expected: A is raised and atty exits; the cache now has B as most recent. Reopen with `-info`-free run and press `shift+enter` again: B is raised.

While the filter field is active, type a substring, then press `shift+enter`: the penultimate title is raised even if it does not match the filter.

- [ ] **Step 8: Commit with caveman-commit**

Message:

```
feat(ui): shift+enter raises penultimate distinct title
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 3: mark sub-plan done in index

**Files:**
- Modify: `docs/plans/20261231-123615_issue-34_strict-mru-ordering/00-index.md`

- [ ] **Step 1: Tick the checkbox**

Change `- [ ] 02-shift-enter` to `- [x] 02-shift-enter` in `00-index.md`.

- [ ] **Step 2: Commit**

Message (core-commands sequence):

```
docs(plans): mark 02-shift-enter done in strict-mru-ordering
```
