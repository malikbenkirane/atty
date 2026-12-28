# Clamp the picker's title list to the terminal height

## Summary

When many Alacritty windows are open, the picker rendered every window
title regardless of terminal height, pushing the help footer off screen
and letting the cursor land on rows the user could not see. The list is
now clamped so the banner and footer always stay visible, and the cursor
row is always on screen.

## What changed

- `View` (main.go) renders the header and footer into separate buffers
  and measures their actual line counts (`countLines`), so the budget
  for list rows adapts automatically if the banner or footer format
  ever changes (no hardcoded line counts).
- Only a cursor-centered window of titles is rendered (`visibleWindow`),
  with `… N above` / `… N below` indicators when rows are hidden.
- When the terminal cannot fit even header + footer, the list is
  replaced by a `window not tall enough` message.
- Terminal height is tracked on the model from `tea.WindowSizeMsg`, so
  resizing updates the truncation on the next render; the first frame
  (before any size message) falls back to rendering everything.
- Truncation is display-only: filtering, `-title` matching, cursor
  logic, history, and raise behavior are unchanged.
- Degenerate case: the budget minus the two reserved indicator lines is
  still `window not tall enough` when the terminal only fits header and
  footer with a single remaining row.

## Testing

- New `view_test.go`: `countLines` edge cases; `visibleWindow` at
  middle/top/bottom/budget-1/short/empty/unknown-cursor; `View` at
  height 20 against 50 windows asserts both indicators, viewport
  boundaries, and cursor visibility at indices 0/25/49; too-short
  terminal message; short list not truncated.
- Full suite plus `go build`, `go vet`, `gofmt` clean.

## Criteria

Closes issue 19 (`docs/issues/19.md`): all six acceptance criteria are
covered by tests. The only untested area is manual confirmation of the
ANSI banner sizing in a live terminal.

## Commits

- `2f63a699` feat(view): track terminal height; add viewport helpers
- `d5a9da93` feat(view): clamp title list to terminal height
- `ba603c53` docs(changelog): note height clamping in v0.2.0
- `docs/plans/19-clamp-list-to-terminal-height/`: implementation plan,
  execution deviations, and this file
