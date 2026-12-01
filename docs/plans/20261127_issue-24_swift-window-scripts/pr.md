# PR: Replace osascript with Swift window scripts (issue 24)

**Issue:** docs/issues/24.md
**Plans:** docs/plans/20261127_issue-24_swift-window-scripts/ (`01-scripts`, `02-atty`)
**Branch:** issue-24

## Summary

atty no longer shells out to `osascript`. Window enumeration, raising, and
closing are done by three small compiled Swift scripts (`list_windows`,
`raise_window`, `close_window`) that use the Accessibility APIs directly.
Windows are identified by stable `CGWindowID`s instead of positional indexes
or title strings, removing the race where a window opened or closed between
listing and raising.

**How it works:**

- Each script is a standalone Swift source at the repo root, built next to
  the atty binary by `//go:generate swiftc <file>.swift -o <name>`.
- `list_windows <app>` prints a bare JSON array of `{"id":<CGWindowID>,"title":<title>}`
  on stdout; `raise_window <app> <id>` and `close_window <app> <id>` perform
  the action and print nothing on success.
- `AXUIElement` windows are bridged to `CGWindowID`s via the private
  `_AXUIElementGetWindow` symbol declared locally in each script, so ids seen
  in the list are the same ids accepted by raise/close.
- Diagnostics go to stderr only. Shared exit-code contract: 0 = ok, 1 =
  not-found/API failure/usage error, 2 = ambiguous (documented, unreachable
  with numeric ids), 3 = `AXIsProcessTrusted()` false.
- `windows.go` owns the script contract: JSON parsing into `window` structs, self-window filtering, history-based
  ranking, script lookup beside the atty binary via
  `os.Executable()`, and exit-code mapping (exit 3 becomes a dedicated
  Accessibility permission message).

## Commits

- `feat: list_windows script prints JSON with CGWindowIDs`
- `feat: raise_window script raises by CGWindowID`
- `feat: close_window script closes by CGWindowID`
- `feat: parse script JSON and exec window scripts` (`windows.go`,
  `windows_test.go`)
- `feat: atty raises and closes by CGWindowID` (`main.go` rewiring)
- `docs(plans): mark 01-scripts, 02-atty done in swift-window-scripts`

## Files changed

- Create: `close_window.swift`, `windows.go`, `windows_test.go`
- Overwrite: `list_windows.swift`, `raise_window.swift`
- Modify: `main.go` (osascript consts removed, `//go:generate` directives
  added, list/title/ranking/close flows and TUI accessors switched to
  `window` structs), `title_test.go` (model literal)
- Build artifacts (generated, not hand-written): `list_windows`,
  `raise_window`, `close_window`, `atty`

## Verification done

- All three scripts compile with `swiftc`; smoke-tested against Ghostty
  (list, raise by id, raise of a bogus id `exit=1`) and a throwaway Terminal
  window closed by id (`exit=0`), followed by a not-found id (`exit=1`).
- `go test ./...` (11 tests), `go vet ./...`, `gofmt` clean.
- `go generate ./...` builds all three scripts; `go build -o atty .` builds
  atty next to them.
- End-to-end: `./atty -tty Ghostty -title "hx /Users/.../24"` raises the
  target window and exits 0; a missing title returns
  `no Ghostty window with title ...` and exit 1.
- `grep -rn osascript --include="*.go" --include="*.swift"` returns no
  matches outside docs — acceptance criterion 1 met.

## Known deviations from plan

- `windows.go` landed as one commit instead of two (parse + plumbing written
  together; both plans' tests included).
- `close_window.swift` uses `as! AXUIElement` guarded by a nil/unsuccess
  check: Swift 6 makes conditional downcasts to CF types a compile error, so
  the plan's `as?` form does not build.
- `window` fields stay unexported; `parseWindows` decodes through an
  internal tagged struct because `encoding/json` ignores unexported fields
  (the plan's json-tag form would silently produce zero values).
- `00-index.md` header and the plan files were committed in the first task
  commit — `jj split` is restricted in this repo.

## Manual follow-up

- Step 2 of plan `02-atty` Task 4 (interactive TUI raise with `/` filter and
  the `-close`/`-no-close` close-at-exit path) is left unticked: it needs a
  real terminal interaction and cannot be driven by the automation, and the
  path requires closing the window that invoked it.
