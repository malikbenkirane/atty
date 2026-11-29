# atty Rewiring Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use complete-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Issue:** docs/issues/24.md

**Goal:** atty execs the compiled Swift scripts instead of osascript: lists windows as `{id,title}` structs, raises and closes by `CGWindowID`, keeps the `-title` flag and history ranking working exactly as before, and removes every trace of osascript.

**Architecture:** A new `windows.go` owns the script contract (JSON parsing, script lookup, exit-code mapping). `main.go` keeps its flow but swaps the string-window model for `[]window`, captures its own window id for the close-at-exit path, and gains three `//go:generate swiftc` directives. External contract (stdout/exit codes) is defined in sub-plan 01; this plan consumes it.

**Tech Stack:** Go 1.26, stdlib `os/exec`, `encoding/json`, `testing`.

---

## Contract recap (from sub-plan 01)

- `list_windows <app>` → stdout is a JSON array of `{"id":<uint32>,"title":"<string>"}`; exit 0 ok, 1 not-found/API failure, 3 no-AX-trust; diagnostics on stderr.
- `raise_window <app> <id>` / `close_window <app> <id>` → exit 0 ok, 1 not-found, 3 no-AX-trust; nothing on stdout on success.
- Scripts are compiled binaries living next to the atty binary, built by `//go:generate swiftc <file>.swift -o <name>` from the repo root.

## Files

- Create: `windows.go`, `windows_test.go`
- Modify: `main.go` (list flow ~lines 72–107, `-title` flow ~109–131, close flow 182–187, model 192–199, `raiseAndExit` 301–314, `visibleRows` 216–247, `View` 345–383, remove consts 27–35, add generate directives)

---

### Task 1: `windows.go` — window struct, JSON parsing, self-filter, history sort

**Files:**

- Create: `windows_test.go`
- Create: `windows.go`

- [ ] **Step 1: Write the failing tests**

Create `windows_test.go`:

```go
package main

import (
	"reflect"
	"testing"
)

func TestParseWindows(t *testing.T) {
	data := []byte(`[{"id":24,"title":"hx /Users/malik/24"},{"id":3,"title":""}]`)
	ws, err := parseWindows(data)
	if err != nil {
		t.Fatalf("parseWindows: %v", err)
	}
	want := []window{{id: 24, title: "hx /Users/malik/24"}, {id: 3, title: ""}}
	if !reflect.DeepEqual(ws, want) {
		t.Fatalf("parseWindows = %+v, want %+v", ws, want)
	}
}

func TestParseWindowsEmpty(t *testing.T) {
	ws, err := parseWindows([]byte("[]"))
	if err != nil {
		t.Fatalf("parseWindows: %v", err)
	}
	if len(ws) != 0 {
		t.Fatalf("len = %d, want 0", len(ws))
	}
}

func TestParseWindowsInvalid(t *testing.T) {
	if _, err := parseWindows([]byte("Windows of Ghostty")); err == nil {
		t.Fatal("want error for non-JSON output")
	}
}

func TestFilterSelf(t *testing.T) {
	ws := []window{
		{id: 1, title: "atty-deadbeef"},
		{id: 2, title: "hx"},
		{id: 3, title: ""},
		{id: 2, title: "hx"},
	}
	got := filterSelf(ws, "atty-deadbeef")
	want := []window{{id: 2, title: "hx"}, {id: 2, title: "hx"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("filterSelf = %+v, want %+v", got, want)
	}
}

func TestSortByHistory(t *testing.T) {
	ws := []window{
		{id: 1, title: "c"},
		{id: 2, title: "b"},
		{id: 3, title: "a"},
		{id: 4, title: "d"},
	}
	got := sortWindows(ws, map[string]int{"a": 0, "b": 1}, 2)
	want := []window{
		{id: 3, title: "a"},
		{id: 2, title: "b"},
		{id: 1, title: "c"},
		{id: 4, title: "d"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sortWindows = %+v, want %+v", got, want)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./...`
Expected: FAIL — `undefined: parseWindows` (and the other three symbols).

- [ ] **Step 3: Implement `windows.go`**

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type window struct {
	id    uint32 `json:"id"`
	title string `json:"title"`
}

func parseWindows(data []byte) ([]window, error) {
	var ws []window
	if err := json.Unmarshal(data, &ws); err != nil {
		return nil, fmt.Errorf("list_windows: parse: %w", err)
	}
	return ws, nil
}

func filterSelf(windows []window, self string) []window {
	var out []window
	for _, w := range windows {
		if w.title == self || w.title == "" {
			continue
		}
		out = append(out, w)
	}
	return out
}

func sortWindows(windows []window, rank map[string]int, unranked int) []window {
	out := slices.Clone(windows)
	slices.SortFunc(out, func(a, b window) int {
		ra, okA := rank[a.title]
		if !okA {
			ra = unranked
		}
		rb, okB := rank[b.title]
		if !okB {
			rb = unranked
		}
		if ra != rb {
			return ra - rb
		}
		return strings.Compare(a.title, b.title)
	})
	return out
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

Message via `core-commands` temp-file pattern:

```
feat: parse script output into window structs

atty switches from string-splitting osascript output to decoding the
list_windows JSON contract, carrying stable ids for raise and close.
```

---

### Task 2: script plumbing — lookup, exec, exit-code mapping

**Files:**

- Modify: `windows_test.go`
- Modify: `windows.go`

- [ ] **Step 1: Write the failing test**

Append to `windows_test.go`:

```go
func TestScriptPathRejected(t *testing.T) {
	_, err := scriptPath(t.TempDir(), "list_windows")
	if err == nil {
		t.Fatal("want error for missing script")
	}
	if want := "run go generate ./..."; !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q: want it to contain %q", err, want)
	}
}
```

(Add `"strings"` to the test file's imports.)

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL — `undefined: scriptPath`.

- [ ] **Step 3: Implement the plumbing**

Append to `windows.go`:

```go
func lookupDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("executable: %w", err)
	}
	return filepath.Dir(exe), nil
}

func scriptPath(dir, name string) (string, error) {
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("%s not found next to the atty binary: run go generate ./..., then rebuild", name)
	}
	return path, nil
}

func scriptError(name string, err error, stderr string) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 3 {
		return fmt.Errorf("%s: accessibility permission denied: grant it to the compiled scripts in System Settings → Privacy & Security → Accessibility\n%s", name, stderr)
	}
	return fmt.Errorf("%s: %w\n%s", name, err, strings.TrimSpace(stderr))
}

func runWindowScript(script, app string, id uint32) error {
	dir, err := lookupDir()
	if err != nil {
		return err
	}
	path, err := scriptPath(dir, script)
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd := exec.Command(path, app, strconv.FormatUint(uint64(id), 10))
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return scriptError(script, err, stderr.String())
	}
	return nil
}

func listWindows(app string) ([]window, error) {
	dir, err := lookupDir()
	if err != nil {
		return nil, err
	}
	path, err := scriptPath(dir, "list_windows")
	if err != nil {
		return nil, err
	}
	buf, errBuf := new(bytes.Buffer), new(bytes.Buffer)
	cmd := exec.Command(path, app)
	cmd.Stdout = buf
	cmd.Stderr = errBuf
	if err := cmd.Run(); err != nil {
		return nil, scriptError("list_windows", err, errBuf.String())
	}
	return parseWindows(buf.Bytes())
}
```

(Add `"errors"` and `"strconv"` to `windows.go`'s imports.)

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```
feat: exec scripts and map their exit codes

atty looks up compiled scripts beside its own binary and turns exit 3
into a dedicated Accessibility permission message.
```

---

### Task 3: Rewire `main.go` — list, rank, `-title`, raise, close

**Files:**

- Modify: `main.go:27-35` (remove script consts), add `//go:generate` directives, ~72–107 (list), 109–131 (`-title`), 176–187 (close), 192–199 (model), 216–247 (`visibleRows`), 301–314 (`raiseAndExit`), 361 (`View`)

- [ ] **Step 1: Remove osascript consts and add generate directives**

Replace `main.go:27-35` (the `const` block holding `listScript`, `raiseScript`, `closeScript`) with:

```go
//go:generate swiftc list_windows.swift -o list_windows
//go:generate swiftc raise_window.swift -o raise_window
//go:generate swiftc close_window.swift -o close_window
```

- [ ] **Step 2: Replace the list block**

Replace `main.go` lines 72–107 (the `{ buf := ... }` block) with:

```go
	var selfID uint32
	var haveSelfID bool

	windows, err := listWindows(tty)
	if err != nil {
		return err
	}
	for _, w := range windows {
		if w.title == title {
			selfID, haveSelfID = w.id, true
		}
	}
	windows = filterSelf(windows, title)

	m.windows = windows
```

- [ ] **Step 3: Replace the `-title` flow**

Replace `main.go` lines 109–125 (up to the `osascript` raise) with:

```go
	if *flagTitle != "" {
		wanted := *flagTitle
		var found bool
		var id uint32
		for _, w := range m.windows {
			if found = w.title == wanted; found {
				id = w.id
				break
			}
		}
		if !found {
			return fmt.Errorf("no %s window with title %q", tty, wanted)
		}
		if err := runWindowScript("raise_window", tty, id); err != nil {
			return err
		}
```

Lines 126–132 (history Log, `setTitle`, `return nil`) stay untouched.

- [ ] **Step 4: Replace the history ranking block**

Replace `main.go` lines 134–161 (`recents` through the two-element swap) with:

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

- [ ] **Step 5: Replace the close-at-exit flow**

Replace `main.go` lines 182–187 (the osascript close) with:

```go
	if haveSelfID {
		if err := runWindowScript("close_window", tty, selfID); err != nil {
			return fmt.Errorf("close_window: %w", err)
		}
	}
```

(the surrounding `if !done || *flagNoClose { ... return nil }` stays; when atty's own window disappeared before selection, close is skipped instead of failing — the old osascript would have errored on a missing title match).

- [ ] **Step 6: Update the model and TUI accessors**

`model.windows` becomes `windows []window` in the struct (`main.go` model).

In `visibleRows` (line ~234): `strings.Contains(title, s)` becomes `strings.Contains(m.windows[i].title, s)`.

In `View` (line ~361): `collapseHome(m.windows[i])` becomes `collapseHome(m.windows[i].title)`.

- [ ] **Step 7: Replace `raiseAndExit`**

Replace `main.go` 301–314 with:

```go
func (m model) raiseAndExit() (tea.Model, tea.Cmd) {
	w := m.windows[m.cursor]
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
```

- [ ] **Step 8: Build and fix imports**

Remove now-unused imports (`bytes`, `strings` may survive — keep only what compiles). Run: `go build ./...`
Expected: success.

- [ ] **Step 9: Run all tests**

Run: `go test ./... && go vet ./...`
Expected: PASS / no findings.

- [ ] **Step 10: Commit**

```
feat: atty raises and closes by CGWindowID

All osascript invocations are replaced by execs of the compiled Swift
scripts; atty's own window is identified once at listing time for the
close-at-exit path.
```

---

### Task 4: End-to-end verify and acceptance sweep

**Files:**

- Modify: `docs/plans/20261127_issue-24_swift-window-scripts/00-index.md` (tick sub-plans)
- Modify: `docs/plans/20261127_issue-24_swift-window-scripts/02-atty.md` (tick)

- [ ] **Step 1: Compile scripts via the settled build flow**

Run: `go generate ./... && go build ./... && ls list_windows raise_window close_window atty`
Expected: four binaries, no errors.

- [ ] **Step 2: Exercise the real flow**

Run `./atty -tty <your-tty-app>` from a directory; select a window; confirm it raises. Then run `./atty -tty <app> -title <exact title>` and confirm the targeted window raises and atty exits. Then pair raise with `-close` away to confirm the tty window still closes (`-no-close` inverted behavior).

- [ ] **Step 3: Verify no osascript remains**

Run: `grep -rn "osascript" --include="*.go" --include="*.swift" . | grep -v docs/`
Expected: no matches. This satisfies acceptance criterion 1 of docs/issues/24.md.

- [ ] **Step 4: Verify remaining acceptance criteria**

Run: `./atty` with three or more windows of the same tty app, filter with `/`, raise a title containing spaces.
Expected: correct window raised every time — criterion 4 (parse + raise as before).

- [ ] **Step 5: Tick the sub-plan checkboxes (separate commit)**

Mark `- [ ]` → `- [x]` for 01 and 02 in `00-index.md` (01 only if executed in this session's chain of record), and update 01-scripts.md / 02-atty.md checkboxes that were executed. Commit message: `docs(plans): mark 01-scripts, 02-atty done in swift-window-scripts` (temp-file pattern).

- [ ] **Step 6: Final commit**

```
docs: verify issue 24 acceptance criteria end to end
```
