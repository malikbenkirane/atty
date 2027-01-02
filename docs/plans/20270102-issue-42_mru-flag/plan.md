# `-mru` flag — raise the most recently used window and exit (issue 42) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Issue:** docs/issues/42.md

**Goal:** `atty -mru` raises the most recently accessed *live* window (strict MRU per the ranked order, stale entries skipped) and exits without launching the TUI; an empty history or no live match exits non-zero with a clear stderr message.

**Architecture:** A pure helper `pickMRU` in a new `mru.go` walks `history.MostRecent(-1)` (call site change to make `LIMIT ?` accept `-1` = all rows) in ranked order and returns the first entry whose title matches a live window. `main.go` gains a `-mru` flag branch next to the existing `-title` block, sharing the raise+log+title-restore sequence. `-title` wins when both flags are given (explicit title is the more specific request, matching issue 12 semantics).

**Tech Stack:** Go 1.22+, glebarez pure-Go SQLite (WAL), goose embedded migrations, bubbletea v2.

**Complexity:** gate estimated ~4 tasks × ~130 lines ≈ 520 < 600; single file.

---

### Task 1: `MostRecent(-1)` returns all rows

**Files:**
- Modify: `cache.go:84-107` (`MostRecent`)
- Test: `cache_test.go`

- [ ] **Step 1: Write the failing test**

Append to `cache_test.go`:

```go
func TestMostRecentAllRows(t *testing.T) {
	r, err := initCacheWith(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("initCacheWith: %v", err)
	}
	defer r.Close()
	for _, title := range []string{"a", "b", "c"} {
		if err := r.Log(title); err != nil {
			t.Fatalf("Log(%s): %v", title, err)
		}
	}
	got, err := r.MostRecent(-1)
	if err != nil {
		t.Fatalf("MostRecent(-1): %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("MostRecent(-1) len = %d, want 3", len(got))
	}
	want := []string{"c", "b", "a"}
	for i, ta := range got {
		if ta.title != want[i] {
			t.Fatalf("MostRecent(-1)[%d].title = %q, want %q", i, ta.title, want[i])
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL (panic: `make([]titleAccess, 0, -1)` on the negative cap, or a wrong row count if a pre-existing order bug shows up first — fix nothing yet besides confirming the cause is the negative-limit path).

- [ ] **Step 3: Fix the slice cap for negative limits**

In `cache.go` (`MostRecent`), change

```go
	accesses := make([]titleAccess, 0, limit)
```

to

```go
	if limit < 0 {
		limit = 0
	}
	accesses := make([]titleAccess, 0, limit)
```

The `ORDER BY accessed_at DESC, rowid DESC LIMIT ?` query already treats `-1` as "all rows" under SQLite `LIMIT` semantics, so only the negative cap needs fixing; nothing else in the function changes.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS (all tests)

- [ ] **Step 5: Commit with caveman-commit**

1. `mktemp`
2. Read the temp file (required even though empty)
3. Write the commit message to the temp file:

```
feat(cache): MostRecent(-1) returns all rows
```

4. `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`

---

### Task 2: pure `pickMRU` helper

**Files:**
- Create: `mru.go`
- Test: `mru_test.go`

- [ ] **Step 1: Write the failing test**

Create `mru_test.go`:

```go
package main

import "testing"

func recentsOf(titles ...string) []titleAccess {
	out := make([]titleAccess, 0, len(titles))
	for _, t := range titles {
		out = append(out, titleAccess{title: t})
	}
	return out
}

func TestPickMRUPicksNewestLive(t *testing.T) {
	windows := []window{
		{id: 2, title: "old"},
		{id: 1, title: "new"},
	}
	w, ok := pickMRU(windows, recentsOf("gone", "new", "old"))
	if !ok || w != (window{id: 1, title: "new"}) {
		t.Fatalf("pickMRU = %q %v %q, want id=1", w.id, ok, w.title)
	}
}

func TestPickMRUSkipsStale(t *testing.T) {
	windows := []window{{id: 7, title: "old"}}
	w, ok := pickMRU(windows, recentsOf("gone", "old"))
	if !ok || w != (window{id: 7, title: "old"}) {
		t.Fatalf("pickMRU = %q %v %q, want stale skipped", w.id, ok, w.title)
	}
}

func TestPickMRUNoLiveMatch(t *testing.T) {
	windows := []window{{id: 7, title: "old"}}
	if _, ok := pickMRU(windows, recentsOf("stale-one", "stale-two")); ok {
		t.Fatal("pickMRU ok with no live match, want !ok")
	}
}

func TestPickMRUEmpty(t *testing.T) {
	if _, ok := pickMRU(nil, nil); ok {
		t.Fatal("pickMRU ok with empty history, want !ok")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL (compile failure, `undefined: pickMRU`)

- [ ] **Step 3: Implement `pickMRU`**

Create `mru.go`:

```go
package main

// pickMRU returns the window whose title holds the newest matching entry
// in rec (ranked MRU order as produced by MostRecent). Entries whose
// title no longer belongs to a live window are skipped.
func pickMRU(windows []window, rec []titleAccess) (window, bool) {
	for _, ta := range rec {
		for _, w := range windows {
			if w.title == ta.title {
				return w, true
			}
		}
	}
	return window{}, false
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS (all tests)

- [ ] **Step 5: Commit with caveman-commit**

1. `mktemp`
2. Read the temp file (required even though empty)
3. Write the commit message to the temp file:

```
feat(mru): pickMRU resolves newest live title
```

4. `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`

---

### Task 3: `-mru` flag and wiring in `main.go`

**Files:**
- Modify: `main.go:31-35` (flag declarations), `main.go:81-103` (`-title` block, becomes raise block)

- [ ] **Step 1: Add the flag declaration**

In `main.go`, after the `flagTitle` declaration (line 34) add:

```go
	flagMRU := flag.Bool("mru", false, "raise the most recently used window and exit")
```

- [ ] **Step 2: Rework the raise block**

Replace the whole `if *flagTitle != "" { ... }` block (currently lines 81–103) with exactly this:

```go
	var raise *window
	if *flagTitle != "" {
		wanted := *flagTitle
		for _, w := range m.windows {
			if w.title == wanted {
				w := w
				raise = &w
				break
			}
		}
		if raise == nil {
			return fmt.Errorf("no %s window with title %q", tty, wanted)
		}
	} else if *flagMRU {
		recents, err := m.history.MostRecent(-1)
		if err != nil {
			return fmt.Errorf("history: most recent: %w", err)
		}
		w, ok := pickMRU(m.windows, recents)
		if !ok {
			return fmt.Errorf("no recent %s window still open (history has %d entries)", tty, len(recents))
		}
		raise = &w
	}

	if raise != nil {
		if err := runWindowScript("raise_window", tty, raise.id); err != nil {
			return err
		}
		if err := m.history.Log(raise.title); err != nil {
			return fmt.Errorf("history: log: %w", err)
		}
		dir, _ := os.Getwd()
		setTitle(dir)
		return nil
	}
```

Notes: this replaces the dead `found`/`id` bookkeeping in the original `-title` loop with `raise`; the error message keeps the original wording for `-title`. The MRU branch below the block (the `recents, err := m.history.MostRecent(len(m.windows))` ranked block) stays untouched with its own limit — it and the MRU branch may not share a variable, hence the `-1` call here.

- [ ] **Step 3: Run the full test suite**

Run: `go test ./... && go vet ./...`
Expected: PASS

- [ ] **Step 4: Manual smoke test (macOS, needs Accessibility permission for the Swift helpers)**

Prereq: another Alacritty window exists with any title, and history has an access recorded (e.g. by running plain `atty` once and selecting it).

Run: `go run . -mru`
Expected: the MRU Alacritty window comes to front; `atty` prints nothing and exits 0; the atty window's title is restored to the cwd (not closed — same behavior as `-title`, since `-no-close` has no raise flow to disable here; this mirrors issue 12 criteria).

Then: `go run . -mru -title "$(printf 'nonexistent-title-xyz')"` → error mentioning the title, non-zero exit, `-title` still wins over `-mru`.

- [ ] **Step 5: Commit with caveman-commit**

1. `mktemp`
2. Read the temp file (required even though empty)
3. Write the commit message to the temp file:

```
feat: add -mru to raise most recent live window
```

4. `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`

---

### Task 4: docs sweep — README, issue checkboxes

**Files:**
- Modify: `README.md` (CLI Flags table, raise/switch bullet)
- Modify: `docs/issues/42.md` (tick acceptance criteria; note the two spec drifts below)

- [ ] **Step 1: README flags table**

In the CLI Flags table, insert after the `-no-close` row:

```markdown
| `-mru` | Raise the most recently used window and exit without the TUI; stale history entries are skipped, `-title` takes precedence when both flags are given |
```

If a `-title` row is missing there too, add it while touching the table:

```markdown
| `-title <text>` | Raise the window with this exact title and exit |
```

- [ ] **Step 2: README raise & switch bullet**

Extend the first bullet at README.md:12 with one sentence at its end:

```markdown
`atty -mru` raises the most recently used window straight from the shell; shell hooks that already use `-title $PWD` are unaffected
```

- [ ] **Step 3: Run the full test suite one last time**

Run: `go test ./... && go vet ./...`
Expected: PASS

- [ ] **Step 4: Tick issue 42 criteria and record drift**

Tick `- [x]` for every criterion now met in `docs/issues/42.md`, and replace the two stale criteria with what shipped (edit the criterion text in place, keep the box checked):

- Duplicate handling: the cache stores only titles, so the raised window is resolved by title match on the newest live history entry — no CGWindowID is available from history.
- `-no-close`: has no effect in `-mru` mode, identical to `-title` mode (the launching window is never closed in either).

- [ ] **Step 5: Write `docs/plans/20270102-issue-42_mru-flag/pr.md`**

Content:

```markdown
# Raise the most recently used window without the TUI

## Summary

`atty -mru` (issue 42) raises the most recently accessed Alacritty window
straight from the shell and exits, skipping the interactive picker. The
window is resolved by strict MRU from the existing SQLite history
(`accessed_at DESC, rowid DESC`): stale entries for windows that no
longer match a live window are skipped, so the newest available window
is raised.

## Details

- `mru.go` adds `pickMRU(windows, recents)`: pure helper, walks the
  ranked history and returns the first entry whose title matches a live
  window (exact title match, same rule as `-title`).
- `cache.go`: `MostRecent(-1)` now returns all rows (SQLite `LIMIT -1`
  semantics), needed so stale entries past the live window count can
  still provide a fallback.
- `main.go`: new `-mru` flag; raise block groups `-title` and `-mru`
  into one raise+log+title-restore path. `-title` wins when both flags
  are given. `-no-close` is inert in both modes, as before.
- No error path distinguishes "empty history" from "all stale": both
  fail with `no recent <tty> window still open (history has N entries)`,
  so a genuinely empty cache prints `(history has 0 entries)`.
```

- [ ] **Step 6: Commit with caveman-commit**

1. `mktemp`
2. Read the temp file (required even though empty)
3. Write the commit message to the temp file:

```
docs: README and issue 42 for -mru flag
```

4. `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`
