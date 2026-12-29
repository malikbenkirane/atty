# Path tab membership, `~` retries, display-text filtering — Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Issue:** docs/issues/29.md

**Goal:** Make the PATH tab show only actual path titles, survive `~`-prefixed titles, and make `/` filtering match what the list displays.

**Architecture:** Three surgical changes: rewrite the degenerated `matchesTab` clause in `main.go`, add an injectable-variant stat predicate in `tabs.go` following the repo's `_With` test pattern, and filter against the `collapseHome` display text using a `home` field on the model.

**Tech Stack:** Go, standard library only.

---

### Task 1: Fix PATH tab membership

The current `matchesTab` (main.go:182-191) has a boolean bug: for `tabPath`, the second disjunct `!isPathTitle || t.kind == tabPath` is true for every non-path window and also every path window, so PATH shows everything. For `tabCommand` the clause works by coincidence. Rewrite the method as an explicit switch.

**Files:**
- Modify: `main.go:182-191`
- Test: `tabs_test.go`

- [x] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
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
```

- [x] **Step 2: Run test to verify it fails**

Run: `go test ./...`

Expected: FAIL — `PATH rows = [0 1], want [1]` (the bug shows all windows under PATH).

- [x] **Step 3: Write minimal implementation**

Replace `matchesTab` in `main.go` with:

```go
func (m model) matchesTab(i int) bool {
	if m.bar == nil {
		return true
	}
	t := m.bar.active()
	title := m.windows[i].title
	switch t.kind {
	case tabCommand:
		return !isPathTitle(title) && firstToken(title) == t.command
	case tabPath:
		return isPathTitle(title)
	default:
		return true
	}
}
```

- [x] **Step 4: Run test to verify it passes**

Run: `go test ./...`

Expected: PASS, full suite green (existing `TestVisibleRowsPerTab`, `footer_test.go`, `tabs_test.go` unaffected).

- [x] **Step 5: Commit with caveman-commit**

Use `caveman-commit` for the message content, then the commit sequence from `core-commands`:

1. `mktemp`
2. Read the temp file (required even though empty)
3. Write the commit message to the temp file
4. `jj describe --stdin < "/tmp/tmp.XXXXXX" && rm "/tmp/tmp.XXXXXX" && jj new`

Message guidance: `fix: PATH tab must only list path titles` (subject ≤50 chars, body explains `matchesTab` boolean degenerated so PATH showed every window).

---

### Task 2: `~`-prefixed titles stat via home expansion

Current `isPathTitle` (tabs.go:8-17) stats the raw title only. A program that passes `~/…` verbatim drops out of the PATH tab because `os.Stat("~/x")` fails. Add an injectable variant that stats raw first (fast path), then retries once with a leading `~/` expanded to the home directory. Plain `~` alone and `~user/…` are not expanded (skip on the retry, not an error).

**Files:**
- Modify: `tabs.go:8-17`
- Test: `tabs_test.go`

- [x] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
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
```

- [x] **Step 2: Run test to verify it fails**

Run: `go test ./...`

Expected: FAIL — `isPathTitleWith undefined` (compile error).

- [x] **Step 3: Write minimal implementation**

Replace `isPathTitle` in `tabs.go` with:

```go
func isPathTitle(title string) bool {
	home, _ := os.UserHomeDir()
	return isPathTitleWith(title, home)
}

func isPathTitleWith(title, home string) bool {
	if title == "" {
		return false
	}
	if strings.ContainsAny(title, " \t") {
		return false
	}
	if statPath(title) {
		return true
	}
	if !strings.HasPrefix(title, "~/") {
		return false
	}
	return statPath(home+title[1:])
}

func statPath(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
```

- [x] **Step 4: Run test to verify it passes**

Run: `go test ./...`

Expected: PASS — including the pre-existing `TestIsPathTitle` which now exercises the raw fast path unchanged, and `TestNewTabs` which still builds ALL/PATH correctly.

- [x] **Step 5: Commit with caveman-commit**

Same temp-file sequence as Task 1. Message guidance: `fix: resolve ~/ titles for PATH tab stat` (body: raw stat stays the fast path; `~`-prefix retry only on failure).

---

### Task 3: Filter against displayed text

Filtering (main.go:193-212 `visibleRows`) tests the raw title, but the list renders `collapseHome(title)` (main.go:404), so typing `~` never matches a stored absolute path. Add a `home` field on the model; filter the title through `collapseHomeWith` when home is known. Models built in tests without `home` keep raw behavior, so no existing test churns.

**Files:**
- Modify: `main.go` (`model` struct ~line 153, `run` ~line 40, `visibleRows` ~line 193)
- Test: `tabs_test.go`

- [x] **Step 1: Write the failing test**

Append to `tabs_test.go`:

```go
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
	if got := m.visibleRows(); !reflect.DeepEqual(got, []int{0}) {
		t.Fatalf("display substrings = %v, want [0]", got)
	}

	m.filterText = "vim"
	if got := m.visibleRows(); !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("filter vim = %v, want [1]", got)
	}
}
```

- [x] **Step 2: Run test to verify it fails**

Run: `go test ./...`

Expected: FAIL — `unknown field 'home' in struct literal` (compile error).

- [x] **Step 3: Write minimal implementation**

In `main.go`, add `home string` to the `model` struct (after the `height` field):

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
	home       string
}
```

In `run()`, next to `m.tty = tty` (line 131), add:

```go
	m.home, _ = os.UserHomeDir()
```

Replace `visibleRows` in `main.go` with:

```go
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
		title := m.windows[i].title
		if m.home != "" {
			title = collapseHomeWith(title, m.home)
		}
		ok := true
		for s := range strings.SplitSeq(m.filterText, "/") {
			ok = ok && strings.Contains(title, s)
		}
		if ok {
			visible = append(visible, i)
		}
	}
	return visible
}
```

Note: `collapseHomeWith(title, m.home)` matches exactly what the list renders, because `collapseHome` (title.go:14) is `collapseHomeWith(title, os.UserHomeDir())`.

- [x] **Step 4: Run test to verify it passes**

Run: `go test ./...`

Expected: PASS — full suite green. `TestVisibleRowsPerTab` and `TestSwitchTabRemembersCursor` construct models without `home`, so they filter raw titles as before.

- [x] **Step 5: Commit with caveman-commit**

Same temp-file sequence. Message guidance: `fix: / filter matches displayed titles` (body: typing `~` must match the home-collapsed text the user sees).
