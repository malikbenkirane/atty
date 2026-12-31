# AGENTS.md

## What this is

`atty` is a small single-module Go TUI (bubbletea v2) for switching between Alacritty windows on macOS. It lives mostly in `package main` at the repo root, plus `migrations/` (`package migrations`). Two unusual pieces: compiled Swift helper binaries and an embedded SQLite migration.

## Commands

```bash
go test ./...        # pure unit tests, fast, no cgo (sqlite is glebarez pure-Go)
go vet ./...
go generate ./...    # compiles the Swift helpers: go:generate in main.go shells to swiftc
go install           # install to $GOPATH/bin
```

## Non-obvious things an agent will otherwise discover by trial and error

- **Swift helper binaries are committed.** `//go:generate swiftc ...` directives in `main.go` compile `list_windows.swift`, `raise_window.swift`, `close_window.swift` into extensionless binaries next to the sources. Tests do NOT run go generate, so stale .swift edits need `go generate ./...` manually; the runtime error from `scriptPath` (windows.go) if a binary is missing says "run go generate ./..., then rebuild".
- **macOS Accessibility permission**: compiled swift helper binaries need Accessibility permission granted in System Settings; scripts exit with code 3 in that case and `scriptError` (windows.go) maps that to a user-shaped error.
- **Self-identification**: `atty` renames its own window to a random `atty-<hex>` title via `setTitle` (ANSI OSC 0 escape, in `title.go`) in order to hide itself from the list; the window it launched from is then closed on selection (unless `-no-close`).
- **migrations are embedded**: new migrations go in `migrations/` as goose `AddMigrationContext` funcs; cache is SQLite (glebarez pure-Go driver, WAL mode) at `os.UserCacheDir()/atty/cache.db`.
- **Window IDs vs window titles**: titles are what's stored/compared everywhere (history, filter, `-title` flag); CGWindowID (`uint32`) is only used to actually raise/close via the Swift scripts. Duplicate titles are possible and known (see docs/issues).
- **Recency ranking**: order of the list is strict MRU — `accessed_at DESC, rowid DESC` per title, no alphabetical tie-break anywhere in the ranked block; unranked windows trail in `list_windows` scan order. There is no swap; the issue-5 behavior was removed (docs/issues/34.md). The cursor row and duplicates of its title render a dimmed `last accessed` hint (hint.go), whose ladder is capped at 7 days then falls back to a short date.
- **Filter syntax**: `/` or space separates AND-composed substring terms; `space` becomes `/` in filter mode.

## Code layout (each approximate, all in package main unless noted)

- `main.go` — flags, bubbletea model, all Update/View logic
- `windows.go` — runs the Swift helper scripts, parses the JSON window list, sorting, script error wrapping
- `cache.go` — `initCache`, goose migration wiring, `repo` interface
- `title.go` — title collapse helper (`~` for home dir), `setTitle`
- `view.go` — view geometry helpers (line counting, scroll window)
- `banner.go` — the big ANSI art string

## Project docs

- `docs/issues/` — one markdown file per issue (open and `docs/issues/closed/`); numbered, plain prose
- `docs/plans/<slug>/` — implementation plans in the `writing-plans` style: `plan.md` (task-by-task with `- [ ]` checkboxes for supervised plan execution), `pr.md`, and `deviations.md` when implementation drifted from plan.
- README.md is user-facing docs; keep it in sync if flags/keys change.

## Workflow

- jj VCS (`.jj/`), not git, for version control here.
- Small test suite sits next to sources (`*_test.go` in package main); test names like `TestCollapseHomeWith` for helpers with the `_With` injectable variant, so tests don't depend on real `$HOME`.
- All tests run in well under a second; there is no lint or CI configuration in the repo.
