# Deviations — issue 29 tab-views

## 02 Task 1: `TestSwitchTabEdges` expectations changed (0 -> 1)

The plan's test expects the cursor to become 0 after switching to the `bun`
view, but that view's only visible row is window index 1 (`bun b`). The code
(and the rest of the app: `updateCursorDown`, `clampCursor`, `raiseAndExit`
via `m.windows[m.cursor]`) treats the cursor as a window index; restoring 0
there would highlight no row and raise the wrong window. The plan's own
`restoreCursor` implementation resolves to 1 as well, so its test contradicted
its own code.

Implemented restore as: use the remembered cursor when it is a visible row of
the new view, otherwise fall back to the first visible row through the
existing `clampCursor`. Both assertions in `TestSwitchTabEdges` now expect 1.
