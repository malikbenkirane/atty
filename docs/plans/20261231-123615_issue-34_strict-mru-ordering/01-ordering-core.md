# 01 — Ordering core Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Issue:** docs/issues/34.md

**Goal:** Ranked windows order strictly by recency (`accessed_at DESC, rowid DESC`, no alphabetical tie-break), unranked windows trail in scan order, and the issue-5 top-two swap is gone so row 0 is the true most-recent title.

**Architecture:** `db.MostRecent` gains `rowid DESC` as a deterministic tie-break for same-second accesses. `initCache` splits into an injectable `initCacheWith(ctx, baseDir)` so the ordering is testable without `os.UserCacheDir`. `sortWindows` drops `strings.Compare` and becomes a stable sort, which makes equal-rank and unranked windows keep `list_windows` scan order. `run()` stops swapping rows 0–1.

**Tech Stack:** Go 1.22+, glebarez pure-Go SQLite (WAL), goose embedded migrations, bubbletea v2.

---

### Task 1: injectable cache directory (`initCacheWith`) and lint fix

**Files:**
- Modify: `cache.go:34-61`
- Test: `cache_test.go` (create)

- [ ] **Step 1: Write the failing test**

Create `cache_test.go`:

```go
package main

import (
	"context"
	"reflect"
	"testing"
)

func TestInitCacheWith(t *testing.T) {
	r, err := initCacheWith(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("initCacheWith: %v", err)
	}
	defer r.Close()
	if _, err := r.Log("one"); err != nil {
		t.Fatalf("Log: %v", err)
	}
	got, err := r.MostRecent(10)
	if err != nil {
		t.Fatalf("MostRecent: %v", err)
	}
	want := []titleAccess{{title: "one"}}
	if len(got) != 1 || got[0].title != want[0].title {
		t.Fatalf("MostRecent = %+v, want %+v", got, want)
	}
}
```

It compiles today only if `initCacheWith` exists, so the "failing" state is a compile failure.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL with `undefined: initCacheWith`

- [ ] **Step 3: Split `initCache` and fix the swallowed `err`**

In `cache.go`, replace the whole `initCache` function (currently lines 34–61) with:

```go
func initCache(ctx context.Context) (repo, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("os: user cache dir: %w", err)
	}
	return initCacheWith(ctx, filepath.Join(cacheDir, "atty"))
}

func initCacheWith(ctx context.Context, baseDir string) (repo, error) {
	if err := os.MkdirAll(baseDir, 0700); err != nil {
		return nil, fmt.Errorf("os: mkdir all: %q: %w", baseDir, err)
	}
	cacheFile := filepath.Join(baseDir, "cache.db")
	conn, err := sql.Open("sqlite", cacheFile+"?_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, fmt.Errorf("sql: open: %w", err)
	}
	fsys, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("fs: sub: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, fsys)
	if err != nil {
		return nil, fmt.Errorf("goose: new provider: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return nil, fmt.Errorf("goose: up: %w", err)
	}
	return &db{
		DB:   conn,
		path: cacheFile,
	}, nil
}
```

Note: `provider.Up` previously assigned into `err` without checking it (the pre-existing `ineffassign` warning at cache.go:56); this changes the missing error check into a returned error.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS (all tests)

- [ ] **Step 5: Commit with caveman-commit**

1. `mktemp`
2. Read the temp file (required even though empty)
3. Write the commit message to the temp file:

```
feat(cache): add injectable initCacheWith and surface Up error
```

4. `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`

---

### Task 2: deterministic same-second ordering via rowid

**Files:**
- Modify: `cache.go:79-84` (`MostRecent` query)
- Test: `cache_test.go`

- [ ] **Step 1: Write the failing test**

Append to `cache_test.go`:

```go
func TestMostRecentSameSecond(t *testing.T) {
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
	got, err := r.MostRecent(10)
	if err != nil {
		t.Fatalf("MostRecent: %v", err)
	}
	titles := make([]string, 0, len(got))
	for _, ta := range got {
		titles = append(titles, ta.title)
	}
	want := []string{"c", "b", "a"}
	if !reflect.DeepEqual(titles, want) {
		t.Fatalf("got %v, want %v (same-second accesses must order by insert sequence)", titles, want)
	}
}
```

This can flake by crossing a second boundary mid-loop; that's fine — the current code orders arbitrary even *when* timestamps tie, and after Task 2's change it orders by rowid regardless of the timestamps. If it ever flakes pre-fix, add a tiny sleep between logs rather than weakening the assertion.

- [ ] **Step 2: Run test to verify it fails or is order-lucky**

Run: `go test ./...`
Expected: PASS or FAIL depending on SQLite's ordering luck; the guarantee must come from the query. Proceed to the change regardless, then re-run.

- [ ] **Step 3: Make the ordering explicit**

In `cache.go`, change the `MostRecent` query to:

```go
	rows, err := db.Query(`
		SELECT title, accessed_at FROM access_history
		ORDER BY accessed_at DESC, rowid DESC
		LIMIT ?
	`, limit)
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./... -count=5`
Expected: PASS consistently (rowid guarantees `c, b, a` for same-second logs)

- [ ] **Step 5: Commit with caveman-commit**

Message:

```
fix(cache): break accessed_at ties by rowid
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 3: sortWindows without alphabetical fallback

**Files:**
- Modify: `windows.go:48-65`
- Test: `windows_test.go:51-68`

- [ ] **Step 1: Update the tests to the new contract**

Replace `TestSortByHistory` in `windows_test.go` with two tests: one proving ranked-first ordering, one proving the unranked tail keeps scan order instead of alphabetical order.

```go
func TestSortByRank(t *testing.T) {
	ws := []window{
		{id: 1, title: "c"},
		{id: 2, title: "b"},
		{id: 3, title: "a"},
	}
	got := sortWindows(ws, map[string]int{"a": 0, "b": 1}, 2)
	want := []window{
		{id: 3, title: "a"},
		{id: 2, title: "b"},
		{id: 1, title: "c"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sortWindows = %+v, want %+v", got, want)
	}
}

func TestSortUnrankedScanOrder(t *testing.T) {
	ws := []window{
		{id: 1, title: "d"},
		{id: 2, title: "a"},
		{id: 3, title: "c"},
		{id: 4, title: "b"},
	}
	got := sortWindows(ws, map[string]int{"a": 0, "b": 1}, 2)
	want := []window{
		{id: 2, title: "a"},
		{id: 4, title: "b"},
		{id: 1, title: "d"},
		{id: 3, title: "c"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sortWindows = %+v, want %+v (unranked must keep scan order, not alphabetical)", got, want)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: `TestSortUnrankedScanOrder` FAIL (`d, c` comes back as `c, d`)

- [ ] **Step 3: Replace the comparator**

In `windows.go`, replace the body of `sortWindows` (lines 48–65) with:

```go
func sortWindows(windows []window, rank map[string]int, unranked int) []window {
	out := slices.Clone(windows)
	slices.SortStableFunc(out, func(a, b window) int {
		ra, okA := rank[a.title]
		if !okA {
			ra = unranked
		}
		rb, okB := rank[b.title]
		if !okB {
			rb = unranked
		}
		return cmp.Compare(ra, rb)
	})
	return out
}
```

And in the import block replace `"slices"` usage shape so both new imports exist:

```go
import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)
```

Note: `strings` is still used by `scriptError`, so it stays. Equal ranks now keep scan order via `SortStableFunc` — this is what takes alphabetical ordering out of the unranked tail.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit with caveman-commit**

Message:

```
refactor(windows): sort by rank, keep scan order for ties
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 4: remove the issue-5 swap

**Files:**
- Modify: `main.go:104-118`

- [ ] **Step 1: Delete the swap**

In `main.go`, the block between recency sorting and building the tab bar currently reads:

```go
	recents, err := m.history.MostRecent(len(m.windows))
	if err != nil {
		return fmt.Errorf("history: most recent: %w", err)
	}
	rank := make(map[string]int, len(recents))
	for r, ta := range recents {
		if _, ok := rank[ta.title]; !ok {
			rank[ta.title] = r
		}
	}
	m.windows = sortWindows(m.windows, rank, len(recents))

	if len(m.windows) >= 2 {
		m.windows[0], m.windows[1] = m.windows[1], m.windows[0]
	}
```

Change it to (delete only the swap):

```go
	recents, err := m.history.MostRecent(len(m.windows))
	if err != nil {
		return fmt.Errorf("history: most recent: %w", err)
	}
	rank := make(map[string]int, len(recents))
	for r, ta := range recents {
		if _, ok := rank[ta.title]; !ok {
			rank[ta.title] = r
		}
	}
	m.windows = sortWindows(m.windows, rank, len(recents))
```

Row 0 is now the true most-recent title and the picker cursor starts there; Enter re-raising the just-raised window is the accepted regression documented in docs/issues/34.md.

- [ ] **Step 2: Run tests**

Run: `go test ./... && go vet ./...`
Expected: PASS, no vet findings

- [ ] **Step 3: Verify the legacy walk also agrees**

Run: `go build ./... && go generate ./... && go build ./...`
Expected: silent; committed Swift helper binaries still compile (helpers are rebuilt only to keep binaries in lockstep with any future changes; no `.swift` edits happen in this sub-plan, so this step is a no-op sanity check).

- [ ] **Step 4: Commit with caveman-commit**

Message:

```
feat(ui): show true MRU window first
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 5: mark sub-plan done in index

**Files:**
- Modify: `docs/plans/20261231-123615_issue-34_strict-mru-ordering/00-index.md`

- [ ] **Step 1: Tick the checkbox**

Change `- [ ] 01-ordering-core` to `- [x] 01-ordering-core` in `00-index.md`.

- [ ] **Step 2: Commit**

Message (core-commands sequence):

```
docs(plans): mark 01-ordering-core done in strict-mru-ordering
```
