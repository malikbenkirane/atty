# Strict MRU window ordering, shift+enter, and recency hints

## Summary

The picker currently orders windows by recency but ties and rank edges
behave arbitrarily: same-second accesses have no guaranteed order, the
 ranked block falls back to alphabetical comparison between equal ranks,
and the first two rows are swapped after sorting so the cursor does not
actually start on the truly most-recent window (docs/issues/5.md work
around). This change makes the order strict MRU end to end and adds two
convenience features on top of it:

- **Strict MRU ordering**: `MostRecent` orders by
  `accessed_at DESC, rowid DESC`, so same-second accesses resolve
  deterministically by access sequence. `sortWindows` becomes a stable,
  rank-only sort: no alphabetical tie-break anywhere in the ranked
  block, and windows without history keep the `list_windows` scan order
  instead of alphabetical order. The issue-5 top-two swap is removed;
  row 0 and the picker cursor now start on the true most-recent title.
- **`shift+enter`**: raises the second-most-recent *distinct* title
  (the first list row whose title differs from row 0), logged through
  the same `history.Log` path as any raise, so sides swap on the next
  open (alt-tab semantics). Works in both navigation and filter mode.
- **Recency hint**: while the cursor rests on a ranked title, a dimmed
  `last accessed …` suffix renders on that row and every visible
  duplicate of its title. The ladder is `Xs`/`Xm`/`Xh`/`Xd`, capped at
  7 days and then a short date (`Mar 3`); unranked titles get no hint.

## Details

- `cache.go`: `initCache` splits into an injectable
  `initCacheWith(ctx, baseDir)` (testable without `os.UserCacheDir`)
  and now surfaces migration-run errors instead of silently dropping
  them; `MostRecent` gains the rowid tie-break.
- `windows.go`: `sortWindows` drops `strings.Compare` and uses
  `slices.SortStableFunc` over a rank value only; new
  `secondDistinctIndex` helper finds the shift+enter target row.
- `main.go`: the startup recency block builds
  `map[string]time.Time` of access timestamps for the hint and freezes
  `now` and `altIndex` together with the ordering (both startup
  frozen); `raiseAndExit` splits into `raiseAndExitAt(index)` so both
  the Enter and shift+enter paths log and raise identically.
- `hint.go`: pure ladder formatter `lastAccessedHint(now, accessed)`
  and per-title duplicate-aware `rowHint(i)`.
- Docs: README feature bullets and key table, AGENTS.md recency
  contract note, CHANGELOG Unreleased section, and a NOTE annotation on
  the issue-29 plan whose text still references the removed two-row
  swap.

## Testing

- `cache_test.go`: `initCacheWith` round-trip and
  `TestMostRecentSameSecond` (logs `a`,`b`,`c`, expects `c,b,a`;
  asserted repeatedly with `-count=5`).
- `windows_test.go`: `TestSortByRank` replaces the old alphabetical
  contract, `TestSortUnrankedScanOrder` proves unranked windows keep
  scan order, plus `secondDistinctIndex` cases including empty and
  single-row lists.
- `hint_test.go`: full ladder table (seconds through past-horizon
  dates), clock-skew guard, and duplicate/unranked/non-cursor `rowHint`
  rows.
- `view_test.go` footer assertion updated for the new hint strings.
- `go vet` clean; full `go test ./... -count=1` passes; Swift helpers
  rebuild with `go generate ./...` as a no-op sanity check.

## Notes

- Known accepted regression: pressing `enter` on the just-raised window
  re-raises it (row 0 is the true most recent). `shift+enter` is the
  intended substitute (docs/issues/34.md Q3.1 option 2).
- Deviations from the plan (snippet fixes for `repo.Log`'s actual
  return, rounding the day ladder, `rowHint` bounds guards) are
  recorded in `deviations.md` next to this file.
- Deviations from the plan (snippet fixes for `repo.Log`'s actual
  return, rounding the day ladder, `rowHint` bounds guards, and the
  maintainer-requested seconds ladder instead of a bare `now`) are
  recorded in `deviations.md` next to this file.
- All acceptance criteria in `docs/issues/34.md` are ticked, including
  the manual in-Alacritty checklist
  (`docs/plans/20261231-123615_issue-34_strict-mru-ordering/manual-testing.md`).
  Closing the issue (moving it to `docs/issues/closed/`) is left as a
  separate maintainer change.
