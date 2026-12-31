# 03 — Recency hint Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Issue:** docs/issues/34.md

**Goal:** While the cursor rests on a ranked title, a dimmed `last accessed <t>` hint appears on that row and on every visible same-title duplicate row; ladder `now / Xm / Xh / Xd` capped at 7 days, short date (`Mar 3`) past it; omitted entirely for unranked titles.

**Architecture:** `run()` builds a `map[string]time.Time` from the recents it already fetches (`titleAccess.accessedAt` is populated by `db.MostRecent`; no second query — issue 34 [**plumbing**]). A pure formatter `lastAccessedHint(now, accessed)` owns the ladder. Rendering appends the pre-ANSI-dimmed hint to the row line only when the row's title equals the cursor row's title (title-level notion, filter-independent — issue 34 Q3.3 option 1). `now` is frozen at startup together with the ordering.

**Tech Stack:** Go; raw ANSI SGR dim (`\x1b[2m … \x1b[0m`) consistent with the codebase's plain-text rendering (no color library present).

---

### Task 1: hint formatter

**Files:**
- Create: `hint.go`
- Test: `hint_test.go` (create)

- [ ] **Step 1: Write the failing test**

Create `hint_test.go`:

```go
package main

import (
	"strings"
	"testing"
	"time"
)

func TestLastAccessedHint(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		accessed time.Time
		want     string
	}{
		{time.Time{}, ""},                                     // unranked: no data, no hint
		{now.Add(-5 * time.Second), "last accessed now"},        // under a minute
		{now.Add(-24 * time.Minute), "last accessed 24m ago"},
		{now.Add(-3 * time.Hour), "last accessed 3h ago"},
		{now.Add(-2 * 24 * time.Hour), "last accessed 2d ago"},
		{now.Add(-7*24*time.Hour + time.Minute), "last accessed 7d ago"},
		{now.Add(-8 * 24 * time.Hour), "last accessed Dec 23"}, // past horizon
	}
	for _, c := range cases {
		got := lastAccessedHint(now, c.accessed)
		if got != c.want {
			t.Fatalf("lastAccessedHint(now, %v) = %q, want %q", c.accessed, got, c.want)
		}
	}
}

func TestLastAccessedHintNoNegative(t *testing.T) {
	got := lastAccessedHint(time.Now(), time.Now().Add(time.Hour))
	if strings.HasPrefix(got, "last accessed -") {
		t.Fatalf("clock skew produced negative ladder: %q", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL with `undefined: lastAccessedHint`

- [ ] **Step 3: Write the formatter**

Create `hint.go`:

```go
package main

import (
	"fmt"
	"time"
)

const recencyHorizon = 7 * 24 * time.Hour

// lastAccessedHint renders the human recency ladder for an access time,
// or "" when there is no access data (unranked window).
func lastAccessedHint(now, accessed time.Time) string {
	if accessed.IsZero() {
		return ""
	}
	d := now.Sub(accessed)
	if d < 0 {
		return "last accessed now"
	}
	switch {
	case d < time.Minute:
		return "last accessed now"
	case d < time.Hour:
		return fmt.Sprintf("last accessed %dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("last accessed %dh ago", int(d.Hours()))
	case d <= recencyHorizon:
		return fmt.Sprintf("last accessed %dd ago", int(d.Hours()/24))
	default:
		return "last accessed " + accessed.Format("Jan 2")
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit with caveman-commit**

Message:

```
feat(hint): recency ladder formatter
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 2: wiring the access map into the model

**Files:**
- Modify: `main.go` (`model` struct ~line 154; `run()` recency block)

- [ ] **Step 1: Add the model fields**

Change the `model` struct (after sub-plan 02 it also has `altIndex`) to add `accessed` and `now`:

```go
type model struct {
	tty        string
	windows    []window
	bar        *tabBar
	cursor     int
	altIndex   int
	accessed   map[string]time.Time
	now        time.Time
	filtering  bool
	filterText string
	done       *bool
	history    repo
	err        error
	height     int
	home       string
}
```

Add `"time"` to the `main.go` import block.

- [ ] **Step 2: Populate from recents**

In `run()`, inside the recency block, build the map and freeze the reference time (append after the `rank` loop, before or after `sortWindows` — order to that block):

```go
	m.accessed = make(map[string]time.Time, len(recents))
	for _, ta := range recents {
		if _, ok := m.accessed[ta.title]; !ok {
			m.accessed[ta.title] = ta.accessedAt
		}
	}
	m.now = time.Now()
```

- [ ] **Step 3: Run tests and build**

Run: `go test ./... && go vet ./... && go build ./...`
Expected: PASS, no findings (imports used after Task 3; `go build` on this step keeps green — if the compiler flags unused fields that is fine, fields are used, not package-level identifiers)

- [ ] **Step 4: Commit with caveman-commit**

Message:

```
feat(hint): carry access timestamps into picker model
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 3: row rendering with duplicates

**Files:**
- Modify: `main.go` (`View`, row loop at main.go:422-430)

- [ ] **Step 1: Write the failing test**

Create `hint_test.go` content addition (same file as Task 1):

```go
func TestRowHint(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	m := model{
		windows: []window{
			{id: 1, title: "hx"},
			{id: 2, title: "hx"}, // duplicate title
			{id: 3, title: "vu"}, // unranked
			{id: 4, title: "no"}, // ranked, not under cursor
		},
		cursor: 0,
		accessed: map[string]time.Time{
			"hx": now.Add(-24 * time.Minute),
			"no": now.Add(-3 * time.Hour),
		},
		now: now,
	}
	if got := m.rowHint(0); got != "last accessed 24m ago" {
		t.Fatalf("cursor row: got %q", got)
	}
	if got := m.rowHint(1); got != "last accessed 24m ago" {
		t.Fatalf("duplicate of cursor title: got %q", got)
	}
	if got := m.rowHint(2); got != "" {
		t.Fatalf("unranked row must have no hint, got %q", got)
	}
	if got := m.rowHint(3); got != "" {
		t.Fatalf("non-cursor title must have no hint, got %q", got)
	}
}
```

Note: the duplicate gets the same hint as the cursor because the hint is per-title: both rows derive age from the title's most recent access, which is what discriminates duplicates in a filter.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL with `undefined: m.rowHint` (method not defined)

- [ ] **Step 3: Implement `rowHint`**

Append to `hint.go`:

```go
// rowHint returns the dimmed hint text for list row i, shown when row i's
// title is the cursor row's title (the cursor row itself and every visible
// same-title duplicate), or "".
func (m model) rowHint(i int) string {
	title := m.windows[i].title
	if title != m.windows[m.cursor].title {
		return ""
	}
	return lastAccessedHint(m.now, m.accessed[title])
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit with caveman-commit**

Message:

```
feat(hint): per-title duplicate-aware hint lookup
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 4: render the hint in the list

**Files:**
- Modify: `main.go` (row loop at main.go:422-430)

- [ ] **Step 1: Amend the row line**

Change the row loop in `View()` from:

```go
	for _, i := range v[start:end] {
		if m.cursor == i {
			fmt.Fprint(b, "> ")
		} else {
			fmt.Fprint(b, "  ")
		}
		fmt.Fprintln(b, collapseHome(m.windows[i].title))
	}
```

to:

```go
	for _, i := range v[start:end] {
		if m.cursor == i {
			fmt.Fprint(b, "> ")
		} else {
			fmt.Fprint(b, "  ")
		}
		line := collapseHome(m.windows[i].title)
		if hint := m.rowHint(i); hint != "" {
			line += " \x1b[2m" + hint + "\x1b[0m"
		}
		fmt.Fprintln(b, line)
	}
```

Rows are one-per-line with the hint trailing; `countLines` is unaffected (the hint never introduces newlines), so scroll geometry in `view.go` needs no change. The dimmed suffix is short by design (ladder capped at 7 days / short date) to limit title truncation pressure in dense tab views.

- [ ] **Step 2: Run tests and build**

Run: `go test ./... && go vet ./... && go build ./...`
Expected: PASS, no findings

- [ ] **Step 3: Manual verification**

Launch `atty` (after `go install`) in Alacritty. With two or more raised windows in history: the cursor row shows a dimmed `last accessed …` suffix; move to a duplicate-title row (or duplicate titles for the cursor's title) and confirm the suffix appears on all same-title rows; an unranked window (fresh title, no history) shows no suffix.

- [ ] **Step 4: Commit with caveman-commit**

Message:

```
feat(ui): dimmed recency hint on cursor row and duplicates
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 5: mark sub-plan done in index

**Files:**
- Modify: `docs/plans/20261231-123615_issue-34_strict-mru-ordering/00-index.md`

- [ ] **Step 1: Tick the checkbox**

Change `- [ ] 03-recency-hint` to `- [x] 03-recency-hint` in `00-index.md`.

- [ ] **Step 2: Commit**

Message (core-commands sequence):

```
docs(plans): mark 03-recency-hint done in strict-mru-ordering
```
