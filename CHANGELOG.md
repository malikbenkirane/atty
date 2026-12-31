# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Unreleased

### Added

- `shift+enter` raises the window raised just before the last one (the
  second-most-recent distinct title), logged like any raise
  ([`docs/issues/34.md`]).
- A dimmed `last accessed …` recency hint renders on the cursor row and on
  duplicates of its title; format is `now`/`Xm`/`Xh`/`Xd`, capped at 7
  days and then a short date ([`docs/issues/34.md`]).

### Changed

- Window ordering is strict MRU: same-second accesses now resolve
  deterministically by access sequence (rowid) instead of arbitrarily,
  and no part of the ranked order falls back to alphabetical ordering;
  windows without history trail in scan order ([`docs/issues/34.md`]).
- The picker no longer swaps its first two rows: the cursor starts on the
  true most-recent window, superseding
  [`docs/issues/5.md`] (press `shift+enter` for the previous behavior's
  intent) ([`docs/issues/34.md`]).

### Fixed

- `initCache` now surfaces migration-run errors instead of silently
  dropping them ([`docs/issues/34.md`]).

## [v0.2.0]

### Changed

- Window titles in the picker now display a leading home directory as `~`;
  `-title` matching, filtering, and history still use the original title
  ([`docs/issues/17.md`]).
- The picker now clamps the window-title list to the terminal height so the
  header and footer stay visible; when the terminal is too short it prints
  `window not tall enough` instead of the list
  ([`docs/issues/19.md`]).

## [v0.1.1]

### Added

- `-title` flag: raise the Alacritty window with the given title directly
  and exit, without the interactive picker; exits non-zero with an error on
  stderr when no window matches ([`docs/issues/12.md`]).
- `-info` flag: print the SQLite cache location and exit without launching
  the TUI.
- SQLite access-history cache that logs raised windows to a database in the
  user's cache directory ([`docs/issues/1.md`]).
- `access_history` table and migrations tooling (goose/v3, go-sqlite
  dependencies) ([`docs/issues/1.md`]).
- ASCII art banner displayed at the top of the TUI (`banner.go`) and a
  regenerated `demo.gif` reflecting current behavior
  ([`docs/issues/3.md`]).

### Changed

- The raise and close AppleScript selectors now match the window name
  exactly (`name is`) instead of `name contains`, so a picked title that
  is a prefix of another window's title no longer raises or closes the
  wrong window ([`docs/issues/8.md`], [`docs/issues/9.md`]).
- Windows in the UI are now sorted by most recently seen; windows without
  cached history keep the existing sort order ([`docs/issues/1.md`]).
- The picker now starts with the cursor on the window raised just before
  the last one, by swapping the first two recency-sorted entries in the
  display list ([`docs/issues/5.md`]).

### Fixed

- Cache scan now reads `accessed_at` as int64 ([`docs/issues/1.md`]).

[`docs/issues/1.md`]: docs/issues/1.md
[`docs/issues/3.md`]: docs/issues/3.md
[`docs/issues/5.md`]: docs/issues/5.md
[`docs/issues/8.md`]: docs/issues/8.md
[`docs/issues/9.md`]: docs/issues/9.md
[`docs/issues/12.md`]: docs/issues/12.md
[`docs/issues/17.md`]: docs/issues/17.md
[`docs/issues/19.md`]: docs/issues/19.md
[`docs/issues/34.md`]: docs/issues/34.md
