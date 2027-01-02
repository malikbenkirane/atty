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
