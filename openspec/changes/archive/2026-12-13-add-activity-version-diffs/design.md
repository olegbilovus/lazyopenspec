# Design

## Context

See [proposal.md](proposal.md) for motivation and scope.

Currently:
- `Model.events` (`internal/ui/model.go`) is a flat slice of `spec.Event` metadata (`Time`, `Kind`, `Item`, `ID`, `Rel`, `Detail`) with no stored file content.
- `Model.lastList` only tracks `[panelChanges, panelSpecs, panelArchive]`; peeking an Activity event mutates `lastList` and `cursors[p]` so the main pane renders the live file from `m.snap`, making it impossible to view an older snapshot of a file or know whether the user is currently viewing via Activity vs directly via Specs/Changes.
- `Model.colorDiff()` (`internal/ui/mainpane.go`) only applies foreground color (`diffAdd`/`diffDel`/`diffHunk`) to raw `git diff` output.

## Goals / Non-Goals

**Goals:**
- Capture in-memory versions of every file created or edited during a session without writing temp files to disk and with bounded memory usage (e.g., max 50 versions per file, max 500 Activity entries).
- Present grouped file entries in `[4] Activity` that expand child version rows (`vN..v1`) when selected/clicked, while keeping non-file lifecycle events (`new change`, `archived`, `change removed`, `spec removed`) cleanly represented.
- Compute unified line diffs and inline word-level diffs in pure Go with zero external dependencies (works on macOS, Linux, Windows, and non-git repos).
- Render BOTH `git diff HEAD` (for Specs/Changes/Archive) and Activity version diffs through a single shared GitLab MR-style renderer that preserves terminal width invariants (`TestViewFitsTerminal`) and document text selection (`internal/ui/selection.go`).

**Non-Goals:**
- Side-by-side (split) diff rendering.
- Persisting Activity versions to temp files or across restarts.
- Computing diffs against git commits other than `HEAD` when in Specs/Changes/Archive.

## Decisions

### 1. Grouped Activity entries + in-memory `fileVersion` history
Introduce `activityEntry` and `fileVersion` in `internal/ui/activity.go`:
```go
type fileVersion struct {
    num     int       // 1-based monotonically increasing version number (v1, v2, ...)
    time    time.Time
    content string
    detail  string    // e.g. "tasks 4/10 -> 5/10", "edited", "initial"
}

type activityEntry struct {
    key      string        // unique stable key: e.g. "file:<item>:<id>:<rel>" or "ev:<seq>"
    event    spec.Event    // latest event metadata (Time, Kind, Item, ID, Rel, Detail)
    versions []fileVersion // oldest-first [v1, v2, ...]; empty for non-file events
    baseSpec string        // optional capability ID when Rel is a delta spec
}
```
- **Seeding active changes on initial load (`prev == nil`):**
  - When `applySnapshot` receives the very first snapshot (`prev == nil` and `next != nil`), collect all artifacts across `next.Changes` (excluding `next.Archive`), sort them newest-first by `ModTime` (tie-breaking by change ID then `Rel`), and populate `m.activity` with one `v1` entry per artifact (`detail: a.Rel`, `time: a.ModTime`) without advancing `m.lastSeen` (so the header still shows `watching` until a live edit occurs).
- **Capturing versions in `applySnapshot(next)`:**
  - Before swapping `m.snap = next`, `prev` holds the pre-edit snapshot contents (`prev.FindChange(id)` / `prev.FindSpec(id)`).
  - For each incoming `spec.Event` with a file (`e.Rel != ""` and `e.Kind != spec.EventRemoved`):
    - Look up or create the `activityEntry` matching `(e.Item, e.ID, e.Rel)` and move it to the top of `m.activity` (newest-edited first).
    - If this is a newly created `activityEntry` and `prev` already had content for that file (`prevContent != ""` and `prevContent != nextContent`): record `v1` with `prevContent` (`detail: "before edit"`, `time: prevModTime`) and `v2` with `nextContent` (`detail: e.Detail`, `time: e.Time`).
    - Otherwise (brand-new file, or subsequent edit to an existing entry): append a new version if `len(versions) == 0` or `nextContent != versions[len-1].content` (trimming oldest beyond `maxVersionsPerFile = 50`).
  - For non-file events (`new change`, `archived`, `change removed`, `spec removed`, removed artifact): prepend as a standalone `activityEntry` with `versions == nil`.
  - On `EventArchived`: just like our existing re-linking, update any existing `activityEntry` where `event.Item == spec.ItemChange && event.ID == name` to `ItemArchive` + `archID` (updating `key` consistently so future edits to a reused change name create a fresh entry).
  - Cap `len(m.activity) <= maxEvents` (500).

### 2. Flattened Activity display rows with single-expanded accordion
Keep Activity navigation (`j`/`k`, arrows, mouse click, scroll offsets) simple and rock-solid by computing a flat `[]activityRow` projection from `m.activity`:
```go
type activityRow struct {
    entryIdx   int // index in m.activity
    versionIdx int // -1 for parent row; >= 0 for child version row (displayed newest-first: vN..v1)
}
```
- Store `expandedActivityKey string` on `Model` (empty when collapsed).
- Whenever the user selects or clicks a parent `activityRow` that has `len(entry.versions) > 0`, set `m.expandedActivityKey = entry.key` (auto-expanding its `vN..v1` child rows directly underneath, collapsing any previously expanded entry so the list stays tidy and easy to scan).
- Moving down with `j` from an expanded parent steps naturally into `vN`, `v(N-1)`, …, `v1`, and then into the next parent row! Clicking any child version row selects that exact version.
- Cursor anchor preservation: store `selectedActivityRow` as `(entryKey, versionNum)` so when new events arrive and reorder `m.activity`, `applySnapshot` restores the cursor to the exact same `(entryKey, versionNum)` row (or stays at row 0 if the user was at the top).

### 3. Main pane viewing context: Activity version vs live item
Add an `activityView` pointer/state on `Model` (or `fromActivity bool` + active `(entryKey, versionNum)`) updated when `m.focus == panelActivity` (and cleared when the user explicitly focuses `panelChanges`, `panelSpecs`, or `panelArchive` via `1`/`2`/`3`, `tab`, mouse click on those panels, or `enter` jump from Activity):
- **When viewing from Activity (`fromActivity == true` and selected entry has versions):**
  - **Normal mode (`diffMode == false`):** Render the selected `fileVersion.content` as markdown in the main pane (cached by `entryKey + versionNum + width + style`), showing a version badge like `[v2 of 3]` (or `[v3 of 3 · latest]`) in the tab bar.
  - **Diff mode (`diffMode == true`):** Compute the in-memory diff synchronously (fast on <100 KB markdown) and render via the GitLab MR renderer:
    - If `versionIdx > 0` (`vK` with `K > 1`): diff `versions[versionIdx-1].content` → `versions[versionIdx].content`, badge `[diff: v(K-1) → vK]`.
    - If `versionIdx == 0` (`v1`):
      - If `e.Rel` is a delta spec (`specs/<cap>/spec.md`) and `m.snap.FindSpec(cap)` exists: apply the delta operations (`RENAMED`, `REMOVED`, `MODIFIED`, `ADDED`) onto `mainSpec.Content` in memory via `spec.ApplyDelta(mainSpec.Content, v1.content)` to obtain `projected` (preserving all untouched requirements verbatim), and diff `mainSpec.Content` → `projected` with badge `[diff vs specs/<cap>/spec.md]`. If `v1` has no delta sections yet, fall back to diffing `""` → `v1.content` (`[diff: initial v1]`).
      - Else: diff `""` → `v1.content`, badge `[diff: initial v1]`.
- **When viewing from `Specs`, `Changes`, or `Archive` (`fromActivity == false`):**
  - Normal mode and `d` (`git diff HEAD`) continue working exactly as before, EXCEPT `colorDiff` now delegates to the shared GitLab MR diff renderer!
  - Note: pressing `enter` on an Activity row still jumps focus to the target panel (`panelChanges` / `panelArchive` / `panelSpecs`), which clears `fromActivity` and returns to normal live-file / `git diff HEAD` viewing.

### 4. Pure-Go diff engine and GitLab MR-style renderer (`internal/diffx` + `internal/ui/diffrender.go`)
Add a small, zero-dependency pure-Go package `internal/diffx`:
- `Unified(oldLabel, newLabel, oldText, newText string, contextLines int) string`:
  - Computes line-level diff via standard LCS / Myers DP (with prefix/suffix trimming so common unchanged headers/footers are O(N) and typical markdown files diff in <1 ms).
  - Emits standard unified diff hunks (`@@ -oldStart,oldCount +newStart,newCount @@`) with 3 lines of context (identical format to `git diff`).
- `Parse(unified string) ParsedDiff`:
  - Parses any unified diff (from `git diff` OR `diffx.Unified`) into structured `Hunk`s and `Line`s carrying `Kind` (`Context`, `Add`, `Del`), `OldLine`, `NewLine`, `Text`, plus aggregate `Added` / `Removed` counts.
- `WordDiff(delLine, addLine string) (delSpans, addSpans []Span)`:
  - Tokenizes paired `-`/`+` lines into word/punctuation/whitespace tokens and finds matching tokens via LCS so modified words get crisp inline spans without noisy character-by-character scatter.

Render in `internal/ui/diffrender.go` (`renderGitLabDiff(parsed, headerPath, sourceBadge, width, theme)`):
- **Header bar:** ` <path>   +<added> -<removed>   [<sourceBadge>] ` styled with subtle header background + muted bottom divider.
- **Hunk separator:** full-width subtle tinted row (`@@ ... @@`).
- **Diff lines:**
  - Gutter: `fmt.Sprintf("%4s %4s │ ", oldNum, newNum)` (blank oldNum on `+`, blank newNum on `-`), styled muted with matching row tint.
  - Sign + content: `+ ` / `- ` / `  ` followed by line text, padded to full viewport width `w` with soft green background (`diffAddBg`) on `+` lines and soft red background (`diffDelBg`) on `-` lines, and stronger green/red background (`diffAddWord` / `diffDelWord`) on inline changed spans!
  - Long lines: wrap cleanly to fit `w` (continuing the row background tint on wrapped continuation lines with blank gutter) so every line has display width `<= w` (`TestViewFitsTerminal` holds at every terminal size!).
- **Theme palette (`internal/ui/theme.go`):** Add light/dark adaptive colors for:
  - `diffAddBg` (light `#E6F6EC`, dark `#163222`)
  - `diffAddWord` (light `#B6E7C8`, dark `#245A3B`)
  - `diffDelBg` (light `#FCE8EC`, dark `#3B1820`)
  - `diffDelWord` (light `#F5B8C4`, dark `#6B2736`)
  - `diffHunkBg` (light `#EAF1FA`, dark `#1B2838`)
  - `diffHeaderBg` (light `#EFEFEF`, dark `#22272E`)

## Risks / Trade-offs

- **Memory growth on long sessions with very active agents** → Mitigation: cap at 50 versions per file and 500 Activity entries (only storing new versions when file content actually changed), keeping worst-case memory to a few megabytes.
- **Large files in line-level DP diff** → Mitigation: strip common leading/trailing identical lines before running DP; if remaining changed slice exceeds a safe threshold (e.g. `oldLen * newLen > 2_000_000`), fall back to a clean block replacement hunk so the UI never stalls on huge generated files.
- **Selecting text inside GitLab diff view** → Mitigation: `internal/ui/selection.go` uses `ansi.Strip` and `ansi.Cut`, so highlighting and copying text inside the GitLab diff works automatically out of the box.
- **Interaction with `follow` mode (`f`)** → Mitigation: when `follow` is active, `followEvent` selects the live item in `Changes`/`Specs`/`Archive` (`fromActivity = false`), so `follow` mode keeps behaving identically to today while still recording every version into Activity behind the scenes.
