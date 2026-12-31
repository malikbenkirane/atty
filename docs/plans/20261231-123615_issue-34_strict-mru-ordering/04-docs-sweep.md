# 04 — Docs sweep Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use supervised-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Issue:** docs/issues/34.md

**Goal:** README, AGENTS.md and CHANGELOG describe strict MRU ordering, the removed swap, `shift+enter`, and the recency hint; full suite green. Plans directory stays untouched (history), per issue 34 [**docs**] — but the issue-29 plan's stale splice-site reference is annotated here because sub-plan 01 removed the swap it leans on.

**Architecture:** Doc-only change plus one stale-reference fix in a past plan's task text; no code.

**Tech Stack:** Markdown.

---

### Task 1: README

**Files:**
- Modify: `README.md:12-13` and the key table at `README.md:48`

- [ ] **Step 1: Update the feature bullets**

Replace line 12–13:

```markdown
- **Raise & switch**: Press `enter` to raise the selected window; the window `atty` was launched from is closed automatically (disable with `-no-close`)
- **Recency ordering**: Window selection history is stored in a local SQLite cache, and windows you used recently are listed first
```

with:

```markdown
- **Raise & switch**: Press `enter` to raise the selected window, or `shift+enter` to raise the window raised just before the last one (second-most-recent distinct title); the window `atty` was launched from is closed automatically (disable with `-no-close`)
- **Recency ordering**: Window selection history is stored in a local SQLite cache, and windows are listed strictly most-recent-first — ties between equally recent accesses resolve by access sequence, never alphabetically; windows without history trail in scan order. While the cursor is on a row, a dimmed `last accessed …` hint shows on that row and on any duplicate of its title
```

- [ ] **Step 2: Update the key table**

After line 48 (`| `enter` | Raise selected Alacritty window |`), add:

```markdown
| `shift+enter` | Raise the second-most-recent distinct title |
```

- [ ] **Step 3: Commit with caveman-commit**

Message:

```
docs(readme): strict MRU and shift+enter
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 2: AGENTS.md recency-ranking note

**Files:**
- Modify: `AGENTS.md:23`

- [ ] **Step 1: Rewrite the bullet**

Replace line 23:

```markdown
- **Recency ranking**: order of list is most-recent-first from the cache, and main.go swaps the top two entries — don't fight that swap when changing list presentation.
```

with:

```markdown
- **Recency ranking**: order of the list is strict MRU — `accessed_at DESC, rowid DESC` per title, no alphabetical tie-break anywhere in the ranked block; unranked windows trail in `list_windows` scan order. There is no swap; the issue-5 behavior was removed (docs/issues/34.md). The cursor row and duplicates of its title render a dimmed `last accessed` hint (hint.go), whose ladder is capped at 7 days then falls back to a short date.
```

- [ ] **Step 2: Commit with caveman-commit**

Message:

```
docs(agents): recorded strict MRU list contract
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 3: CHANGELOG

**Files:**
- Modify: `CHANGELOG.md` (new section above `## [v0.2.0]`)

- [ ] **Step 1: Add the section**

Insert above `## [v0.2.0]`:

```markdown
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
```

And add the link definition alongside the others (alphabetically after issues/29 reference if present, otherwise after the existing block):

```markdown
[`docs/issues/34.md`]: docs/issues/34.md
```

- [ ] **Step 2: Annotate the stale issue-29 splice site**

In `docs/plans/20261228-123401_issue-29_tab-views/01-classify-and-tabs.md` line 453, keep the text but prepend a one-line note paragraph directly above the step it decorates:

```markdown
> NOTE (2026-12-31): the two-row swap referenced below was removed by
> docs/issues/34.md; treat "after the two-row swap" as "after recency
> sorting".
```

(This is an annotation on a forward-looking plan, not a history edit — the note keeps a future executor from restoring the removed swap.)

- [ ] **Step 3: Commit with caveman-commit**

Message:

```
docs(changelog): strict MRU ordering release notes
```

Commit sequence per `core-commands`, then `jj new`.

---

### Task 4: issue 34 close-out check and full suite

**Files:**
- Modify: none (verification only)

- [ ] **Step 1: Run everything**

Run: `go test ./... -count=1 && go vet ./... && go build ./...`
Expected: PASS, no findings

- [ ] **Step 2: Verify acceptance criteria**

Walk docs/issues/34.md acceptance criteria one by one: strict MRU with rowid ties (sub-plan 01 tests), no alphabetical in ranked block (windows_test.go), no swap + issue-5 banner (already on disk), shift+enter logging like a raise (sub-plan 02), hint on cursor + duplicates with omitted unranked (sub-plan 03), `MostRecent` returning `titleAccess` (pre-existing shape, unchanged by the plans — repository tests assert ordering), docs updated (this sub-plan). Do not close issue 34 here: closing is a separate decision by the maintainer, recorded by moving the file to `docs/issues/closed/` in its own change.

- [ ] **Step 3: Commit (no-op change, skip if nothing to commit)**

If `jj status` shows no working-copy changes in this task, commit nothing; do not create an empty change. Mark the task done with unchecked commit step in the plan file.

---

### Task 5: mark sub-plan done in index

**Files:**
- Modify: `docs/plans/20261231-123615_issue-34_strict-mru-ordering/00-index.md`

- [ ] **Step 1: Tick the checkbox**

Change `- [ ] 04-docs-sweep` to `- [x] 04-docs-sweep` in `00-index.md`.

- [ ] **Step 2: Commit**

Message (core-commands sequence):

```
docs(plans): mark 04-docs-sweep done in strict-mru-ordering
```
