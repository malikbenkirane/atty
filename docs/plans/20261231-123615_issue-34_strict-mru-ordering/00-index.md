# Strict MRU ordering (issue 34) — Index

**Issue:** docs/issues/34.md

Sub-plans (execution order):

- [x] 01-ordering-core — rowid tie-break in `MostRecent`, sort without
      alphabetical fallback, swap removed
- [x] 02-shift-enter — Shift+Enter raises the second-most-recent distinct
      title, logged like any raise
- [x] 03-recency-hint — cursor + duplicate rows show dimmed `last accessed`
      hint, ladder format `now/Xm/Xh/Xd` → short date past 7d
- [x] 04-docs-sweep — README, AGENTS.md, CHANGELOG updates, full test run

Concurrent-eligible batches: none (02 and 03 both edit `main.go` model
logic; strict sequential execution `01 → 02 → 03 → 04`).

Why this order and split: 01 is the data+sort foundation everything else
consumes; 02 and 03 are independent features of the picker but share
`main.go` model/render code, so they stay sequential; 04 is pure docs and
must see final behavior.
