# Deviations — 20261231-123615_issue-34_strict-mru-ordering

Implementation followed all four sub-plans closely; deviations are small
and confined to snippet fixes plus one defensive helper change.

## 01-ordering-core

- Task 1 test snippet used `if _, err := r.Log("one")`, but `repo.Log`
  returns only `error` — fixed to `if err := r.Log("one")`. The snippet
  also imported `reflect` without using it; import moved to Task 2 where
  the same-second test uses it.
- Nothing else deviated: `initCacheWith` split, `Up` error check, rowid
  tie-break, stable rank-only `sortWindows`, and swap removal all applied
  as written.

## 02-shift-enter

- Applied as written (helper, model field `altIndex`, startup computation,
  `raiseAndExitAt` split, `shift+enter` in both key handlers, footer
  hints). One test outside the plan needed updating:
  `view_test.go` asserted the old footer string
  (`/ filter  tab/shift+tab view  q quit`), which the plan's rename of
  the hint invalidated; updated to the new string.
- Manual verification (task step 7) was not run: requires launching the
  TUI inside Alacritty with macOS Accessibility permission granted.

## 03-recency-hint

- The plan's day branch used `int(d.Hours()/24)` (truncation), which
  failed the plan's own test for `7d − 1m` ("6d" vs expected "7d").
  Changed to `int(math.Round(d.Hours()/24))` in `hint.go`.
- `rowHint(i)` got bounds guards (`i < 0 || i >= len(m.windows)` and a
  checked `m.cursor`) not in the plan snippet; the row loop and tests
  always pass valid indexes, this just stops a cursor/length race from
  panicking.
- Manual verification (task step 3) was not run (same reason as 02).

## 04-docs-sweep

- Applied as written (README, AGENTS.md, CHANGELOG Unreleased section
  with link definition, issue-29 splice-site note). Task 4 had no
  working-copy changes, so per the plan no commit was made for it.
- Issue 34 itself was not closed/moved, as the plan instructs: closing
  is the maintainer's call, in its own change.

## Post-plan change (maintainer request)

- `lastAccessedHint` no longer returns `last accessed now` for
  sub-minute accesses; it shows `Xs ago` instead (0s for future/skew),
  per maintainer request. Tests, CHANGELOG, pr.md, and
  manual-testing.md updated to the `Xs`/`Xm`/`Xh`/`Xd` ladder.
