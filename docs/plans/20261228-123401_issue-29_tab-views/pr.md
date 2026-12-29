# Group window views behind tab-cycled navigation

## Summary

The picker lists every window of the terminal emulator in one flat list,
so finding all vim windows or all path-titled windows means retyping the
same `/` filter in every session. This change groups the visible rows
into views and cycles them with `tab`:

- `ALL` — every window (start mode).
- One view per command passed to a new `-app comma,separated` flag,
  matched exactly and case-sensitively against the title's first token.
- `PATH` — titles that are a single whitespace-free token resolving to an
  existing path (`os.Stat`).

Views are mutually exclusive (PATH claims path titles first), empty
views are hidden, and the cycle wraps.

## Details

- `tabs.go` holds the classifier (`isPathTitle`, `firstToken`), the tab
  list construction (`newTabs`), and the tab bar (`tabBar`): position,
  wrap-around `advance`, and per-tab cursor storage. It has its own test
  file; no new dependencies, standard library only.
- `visibleRows` intersects the active view's membership with the existing
  `/` filter, so per-view filtering composes with multi-segment
  (`a/b/c`) filters. Models without a tab bar behave as ALL, keeping
  existing tests and call sites valid.
- `switchTab` is the single point of view switching: it stores the cursor
  of the view being left and restores the cursor of the entered view
  (remembered row when still visible, first visible row otherwise).
- `tab` is bound in both key handlers, so switching also works while the
  `/` prompt is open, with the prompt and typed filter text surviving.
- The footer gains a tab line (` ⌷ ALL | vim | PATH`) with the active
  view marked by the cursor-slot glyph, plus a `tab view` hint, only when
  more than one view exists; single-view footers are unchanged.

## Testing

- `tabs_test.go` covers the classifier, first-token extraction, tab list
  construction (flag order, dedup, empty-view dropping, PATH presence),
  tab bar cycling with cursor memory, view-aware row narrowing, switch
  cursor restore at view edges, and the filter-mode `tab` binding.
- `footer_test.go` covers the tab line with glyph and the single-tab
  footer staying unchanged.
- `go vet` and `gofmt` clean; full `go test` suite passes.

## Notes

- One deviation from the plan is documented in
  `docs/plans/20261228-123401_issue-29_tab-views/deviations.md`:
  `TestSwitchTabEdges` expected the cursor to become 0 when entering a
  view whose first visible row is window index 1; the cursor is a window
  index throughout the app, so restoring the first *visible row* (via
  `clampCursor`) is the consistent behavior.
- Manual acceptance sweep (footer rendering, `tab` cycling with the
  prompt open, per-view cursor memory in a live Alacritty) still needs
  a real terminal session.
