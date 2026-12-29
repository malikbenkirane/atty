# Deviations — 01-path-tab

## Task 3: `TestFilterMatchesDisplayText` assertion corrected ([0] -> [0 1])

The plan's mid-case asserts that `filterText = "user/user"` leaves only the
path-titled window visible. Splitting `"user/user"` on `/` yields the terms
`user` and `user`; the raw title `vim user` matches both terms just like the
displayed `~/user` does, so `[0 1]` is the correct result under the plan's
own `visibleRows` implementation — the expectation contradicted the code.
The second assertion now expects `[0 1]`; the purpose of the task (filter
against `collapseHomeWith` display text) is unchanged and covered by the
`~` case.
