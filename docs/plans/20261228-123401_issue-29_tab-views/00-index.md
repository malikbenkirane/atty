# Issue 29 - Tab-views index

Sub-plans (execution order):

- [ ] 01-classify-and-tabs — title classifier (PATH vs first-token command), `-app` flag parsing, model tab state with ALL/commands/PATH views
- [ ] 02-interaction-and-ui — `tab` keybinding in cursor and filter modes, per-tab remembered cursor, footer tab list with `⌷` glyph

Concurrent-eligible batches: `[01], [02]`

Why this order and split: 02 depends on the tab state 01 introduces; both touch `main.go`, so sequential single-session execution keeps edits atomic.
