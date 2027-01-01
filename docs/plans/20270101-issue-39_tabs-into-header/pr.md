# Tab row moves from footer into header

Fixes #39

## Summary

- The tab row now renders in the header, directly under the banner, instead of sitting in the footer above the hints.
- Active-tab indication is replaced: the active tab is undimmed and prefixed `▸ `, inactive tabs render dimmed (`\x1b[2m`). Separators remain ` | `.
- Fixed-height line count is unchanged: one line moved from the footer to the header, not added. The no-tabs layout (banner + blank header, blank + hints footer) is byte-for-byte identical to before.
- The degenerate too-short frames behave deliberately: the `budget < 1` frame uses a compact header without the tab row, while the `listHeight < 1` frame (triggered at height 11 with tabs) keeps the full header including the tab row.

## Why

Issue 39: the footer had to carry the tab row plus hints plus the filter prompt, which crowded the bottom of the screen and visually separated the tabs from the banner. Placing the tabs under the banner groups the app identity with its view switcher and leaves the footer to hints/filter input only.

## Testing

- New `tabs_render_test.go`: tab rendering glyph tests (active/inactive dimming, single-tab suppression), header placement and footer-leak layout tests, compact-header too-short test.
- Guard test pins the `listHeight < 1` frame keeping the tab row (calibrated: height 11 with tabs, probed empirically across heights 4-16).
- `footer_test.go` rewritten for the new location: footer asserts hints only, no tab row; header tab tests cover multi-tab and single-tab bars.
- Existing no-bar layout tests pass unchanged. `go test ./...` and `go vet ./...` clean.

## Review notes

- Deviations from the plan (wrong test landmarks, plan code contradicting its own tests, calibrated trigger height) are documented in `deviations.md`.
- Manual smoke test passed against a running Alacritty: tabs under the banner, hints-only footer, `▸` on the active tab with dimmed inactive tabs, tab/shift+tab cycling follows the indicator, and the too-short frame drops the tab row until the terminal is regrown.
