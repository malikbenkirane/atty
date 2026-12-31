# Manual testing checklist — strict-mru-ordering

Automated coverage is green (`go test ./... -count=1`, `go vet`), but the
sub-plans leave behavior that only shows in the real picker. Run all
steps inside a live Alacritty session with the macOS Accessibility
permission granted to the freshly built helper binaries. Start from a
clean cache if you want deterministic history:
copy the cache path from `atty -info`, move it aside between sessions.

## Setup (every session)

- [x] `go generate ./... && go install` so test candidates are current
- [x] Accessibility permission granted to `list_windows`,
      `raise_window`, `close_window`
- [x] At least three distinct Alacritty windows open, one with a
      duplicate title of another (e.g. two `zsh` windows)
- [x] Seed the history: open `atty`, raise window A, reopen, raise B,
      reopen, raise C — so the cache has a two-sided swing

## Sub-plan 01 — strict MRU ordering

- [x] Reopen `atty` after raising C: row 0 (cursor) shows C, row 1
      shows B — no swap visual, no need to check a second row
- [x] Enter raises C and `atty` exits; the launcher window closes
- [x] Reopen: B and C have swapped sides of the ordering (C most
      recent) — confirms the raise was logged like before
- [x] Two windows with identical timestamps (e.g. raised within the
      same second, or seeded by inserting rows directly):
      the most recently touched one sorts first, not alphabetically
- [x] A window with no history (new title) trails below every ranked
      window and stays in the scan order `list_windows` reports, not
      alphabetical (e.g. a `zsh` window after a `vim` window if that is
      the scan order)

## Sub-plan 02 — shift+enter

- [x] With row 0's title distinct from row 1's, press `shift+enter`:
      row 1's window is raised, `atty` exits, the raise is logged
- [x] Reopen and press `enter`: the window just raised by
      `shift+enter` is row 0 again (alt-tab swap semantics)
- [x] All windows share one title (dupes only): `shift+enter` does
      nothing (cursor stays, picker stays open)
- [x] In filter mode with a typed filter that doesn't match row 1's
      title, `shift+enter` still raises the penultimate distinct title
- [x] With no filter text, `shift+enter` equals cursor-mode behavior

## Sub-plan 03 — recency hint

- [x] Cursor row shows a dimmed `last accessed …` suffix when the
      title is ranked
- [x] Duplicate-title rows (same title as the cursor, visible without
      scrolling) show the same dimmed suffix
- [x] An unranked window row shows no suffix
- [x] A window not under the cursor shows no suffix
- [x] Ladder sanity: within a minute reads `Xs ago`; a few minutes old
      reads `Xm ago`; hours old reads `Xh ago`; days old reads `Xd ago`
      (requires a seeded cache row older than the wall clock, or coming
      back tomorrow); older than 7 days reads a short date like
      `Dec 23`
- [x] List scroll geometry unaffected: truncation indicators (`…
      above/below`) and footer anchors render as before
- [x] Footer hints show `shift+enter penultimate` in both navigation
      and filter modes
