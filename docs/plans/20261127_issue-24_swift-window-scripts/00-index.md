# Swift window scripts (issue 24) — Index

**Issue:** docs/issues/24.md

Sub-plans (execution order):

- [x] 01-scripts — three Swift scripts (`list_windows`, `raise_window`, `close_window`) with JSON output, `CGWindowID` identity, `_AXUIElementGetWindow` bridge, defined exit codes
- [x] 02-atty — atty rewiring: JSON parsing, script lookup, history ranking, raise/close by id, trust-denied message, `//go:generate swiftc` wiring, osascript removal

Concurrent-eligible batches: `[01-scripts], [02-atty]`

Why this order and split: the scripts sub-plan defines and proves the runtime contract (stdout shape, exit codes); atty's code depends on that contract, and keeping the two separate lets script smoke tests fail fast in isolation before any Go code changes. 02 depends on 01's contract but not on its session output mid-flight, so batches run sequentially.
