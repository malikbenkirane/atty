# Group window views behind tab-cycled navigation

## Summary

The picker lists every window of the terminal emulator in one flat list,
so finding all vim windows or all path-titled windows means retyping the
same `/` filter in every session. This change groups the visible rows
into views and cycles them with `tab` (forward) and `shift+tab`
(backward, both wrap, both work while the `/` prompt is open):

- `ALL` — every window (start mode).
- One view per command passed to a new `-app comma,separated` flag,
  matched exactly and case-sensitively against the title's first token.
- `PATH` — titles that are a single whitespace-free token resolving to
  an existing path (`os.Stat`); a failing raw stat retries once with a
  leading `~` expanded to `$HOME`.

Views are mutually exclusive (PATH claims path titles first), empty
views are hidden, and the cycle wraps.

## Details

- `tabs.go` holds the classifier (`isPathTitle` with its injectable
  `isPathTitleWith` home-expansion retry, `firstToken`), the tab list
  construction (`newTabs`), and the tab bar (`tabBar`): position, wrap
  around `advance` and `retreat`, per-tab cursor storage.
- `visibleRows` intersects the active view's membership with the `/`
  filter over the title text as displayed (`collapseHomeWith`), so
  per-view filtering matches what the list shows, e.g. `~`.
- `switchTab` / `switchTabBack` are the two points of view switching:
  each stores the cursor of the view being left and restores the cursor
  of the entered view.
- `tab` and `shift+tab` are bound in both key handlers, so switching
  works while the `/` prompt is open, with the prompt and typed filter
  text surviving.
- The footer carries the tab line (` ⌷ ALL | vim | PATH`) with glyph
  marking, a `tab/shift+tab view` hint in both modes, and blank-line
  padding anchoring the two footer lines to the terminal's bottom row.
  Single-view footers skip the tab line but keep the hints.

## Testing

- `tabs_test.go` covers the classifier including `~` expansion, tab list
  construction, both cycling directions with cursor memory, view-aware
  row narrowing per tab kind, switch cursor restore at view edges, and
  both filter-mode bindings.
- `footer_test.go` covers the tab line with glyph, combined hints in
  normal and filter mode, single-tab footers, and the footer being
  padded to the terminal's bottom row.
- `go vet` and `gofmt` clean; full `go test` suite passes.

## Notes

- One deviation from the original plan is documented in
  `docs/plans/20261228-123401_issue-29_tab-views/deviations.md`.
- Post-review fixes (PATH showing everything, `~` titles dropping out,
  filter/raw-text mismatch, missing reverse cycling, floating footer)
  are addressed by
  `docs/plans/20261229-115339_issue-29_tab-view-fixes/`; their
  deviations, if any, live next to that plan.
- Manual acceptance sweep (footer anchoring at several terminal sizes,
  `tab`/`shift+tab` cycling with the prompt open, per-view cursor
  memory in a live Alacritty) succeeded in a real terminal session.
