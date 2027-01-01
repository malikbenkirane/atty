# Deviations from plan.md

## Task 1

- The plan's literal `renderTabs` always printed a leading space, but its
  own tests `TestRenderTabs` and `TestRenderTabsFirstActive` contradict
  that (the second expects no leading space before `▸` when the first tab
  is active). Implemented so the initial space is skipped when
  `bar.pos == 0`; both tests pass as written.

## Task 2

- The plan's `TestViewTabsInHeader` searched for the row `  vim a`, but
  with `bar.pos = 1` (bun tab active) the list is filtered to bun
  windows, so `vim a` never renders. Changed the row landmark to
  `  bun b`.
- Existing tests `TestRenderFooterTabs` and `TestRenderFooterSingleTab`
  (footer_test.go) asserted the old footer tab line and could not pass
  "unchanged" as the plan claimed; they were rewritten against
  `renderTabs` (`TestRenderTabsMultiWithCaboose`,
  `TestRenderTabsSingleHiddenFooter`). `TestRenderFooterFilterHints` now
  additionally asserts the footer contains no tab row.

## Task 3

- The plan guessed heights 9-12 cover the `listHeight < 1` trigger.
  Probed empirically: header with tabs plus footer spans 11 lines, so
  height 11 is the only trigger (4-10 hit the compact `budget < 1`
  frame, 12+ render normally). Loop set to `[]int{11}` with the probe
  recorded in the test comment.

## Task 4

- Manual TUI smoke check confirmed after execution (initially blocked by
  Alacritty not running): tabs under the banner, hints-only footer,
  active tab marked ▸ with dimmed inactive tabs, cycling follows the
  indicator, and the too-short frame drops the tab row.
- README check found no prose describing tab row position (only an
  unrelated mention of Alacritty tabs), so no README change.
