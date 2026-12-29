# Deviations — 02-footer-and-cycling

## Task 1: `TestSwitchTabBack` expectation corrected (1 -> 0)

The plan asserts that after two `switchTabBack` calls `bar.cursor[1]` is 1.
But `switchTabBack` calls `restoreCursor` after each retreat, which — because
the vim view had no remembered cursor — resets the model cursor to the first
visible row of the entered view (0). The second retreat therefore stores 0,
exactly like a forward `switchTab` would. The plan contradicted its own
prescribed `switchTabBack` implementation; the assertion now expects 0.

## Task 2: `tea.KeyShiftTab` does not exist

The plan's note anticipated this: bubbletea v2 v2.0.9 has no `KeyShiftTab`
constant. A shift+tab press arrives as `tea.KeyPressMsg{Code: tea.KeyTab,
Mod: uv.ModShift}` (uv = `github.com/charmbracelet/ultraviolet`, whose
`String()` renders `shift+tab`). The test builds that message directly and
`go.mod` promotes ultraviolet to a direct dependency via `go mod tidy`.
The handler bindings use the string `"shift+tab"` as planned.

## Task 3: `view_test.go` hint assertion updated

The plan only listed `footer_test.go`, but `TestViewTruncatesLongList`
(view_test.go:142) also asserts the normal-mode hint string; it was updated
to `tab/shift+tab view` alongside the two footer tests.

## Task 4: footer anchored test uses `m.View().Content` and expects 11->12

`View()` returns a `tea.View`, not a string, and the repo pattern is
`m.View().Content` (as in view_test.go). Also, with the two test windows and
a multi-tab footer the unpadded render already occupies 11 lines, not the 6
the plan predicted; the assertion targets `countLines == 12` regardless.
The padding implementation follows the plan verbatim.
