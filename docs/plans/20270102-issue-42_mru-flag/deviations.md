# Deviations from plan

1. **mru_test.go format verbs**: the plan's `TestPickMRUPicksNewestLive`
   and `TestPickMRUSkipsStale` used `%q` on `w.id`, which is a `uint32`.
   `go vet` rejects the mismatch, so those two `t.Fatalf` calls use
   `%d` for the window id instead. Test logic unchanged.

2. **Smoke test prereq unmet**: the manual macOS happy-path check
   (`atty -mru` with an Alacritty window and Accessibility permission)
   could not run in the implementation session: no Alacritty instance
   was running. The error path was verified (`atty -tty Terminal -mru`
   exits 1 with the staged `no recent … window still open (history has
   N entries)` message). The raise path still needs a manual `atty -mru`
   run with Alacritty up.
