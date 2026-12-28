# Deviations from plan (issue 19)

Executed 2026-12-28. All three tasks follow the plan as amended by the
review commit (`277afc92`); no behavioral deviations. Minor changes:

1. **`view.go:40`, max instead of if-clamp.**
   `start = max(pos-height/2, 0)` replaces the plan's
   `if start < 0 { start = 0 }`. gopls flagged the if-clamp as
   modernizable (minmax hint); semantics are identical. The
   end-of-range clamp (`if end > len(v)`) remains an if-block as in
   the plan, since it adjusts two variables.

2. **`strings` import timing in `view_test.go`.**
   The plan's Task 1 test snippet imported `"strings"` although no
   Task 1 test uses it (unnecessary-import compile error). Imported
   it in Task 2 instead, when the `TestView*` tests land.

3. **`TestViewKeepsCursorVisible`, removed redundant empty check.**
   The plan's test first asserted `out != ""`; the following
   `strings.Contains` failure already prints the full output, so the
   separate check adds nothing.
