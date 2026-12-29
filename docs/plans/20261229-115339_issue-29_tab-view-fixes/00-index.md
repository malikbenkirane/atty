# Tab view fixes — Index

Sub-plans (execution order):

- [x] 01-path-tab — repair PATH tab membership, `~`-expanded stat retry, filter against displayed titles
- [x] 02-footer-and-cycling — bottom-anchored footer, `shift+tab` reverse cycling, hint wording, PR-doc integration

Concurrent-eligible batches: none; both sub-plans touch `main.go`, run them sequentially.

Why this order and split: 01 repairs the view logic (membership, filter source) that 02's footer renders and that cycling navigates; both touch `main.go`, so sequential execution in one session is the safe unit.

Cross-cutting notes:

- Each sub-plan is a normal single plan run through `supervised-plan-execution`.
- After the last sub-plan's deviations are recorded, update the PR doc of the
  original feature: `docs/plans/20261228-123401_issue-29_tab-views/pr.md`
  (Task 7 of sub-plan 02; exact content is provided there).

Issue: docs/issues/29.md
