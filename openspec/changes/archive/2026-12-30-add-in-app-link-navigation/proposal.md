# Proposal

## Why

Markdown links inside OpenSpec documents currently fall back to `$EDITOR` even when pointing to another tracked OpenSpec file (failing outright in read-only containers or environments without an editor), always reject `#fragment` heading anchors as unsupported, and require `Ctrl+Click` which many terminals, tmux, and SSH sessions intercept or keyboard-only users cannot trigger. Routing OpenSpec links and `#fragment` anchors directly inside `lazyopenspec` with a navigation history stack and a keyboard-accessible Link Picker turns cross-linked specs, designs, and proposals into a seamless hypertext reading experience.

## What Changes

- **In-app routing for tracked OpenSpec links**: When a relative Markdown link resolves to any tracked OpenSpec file in the active repository view (main specs, active change artifacts, archived change artifacts, or project config, including linked Git worktrees), navigate directly to that item and tab inside the viewer instead of launching `$EDITOR`, revealing filter-hidden items when needed. Continue launching `$EDITOR` for local files outside tracked OpenSpec artifacts and the host browser for `http`/`https` links.
- **Navigation history stack (`Back` / `Forward`)**: Record the prior reading location (panel, item, tab, Activity state, diff mode, and vertical scroll offset) before each successful in-app link or `#fragment` jump. Add `backspace`, `ctrl+o`, and `alt+left` to navigate back and `alt+right` to navigate forward.
- **`#fragment` heading anchor resolution**: Support both same-document anchors (`#heading`) and cross-file anchors (`../other/spec.md#heading`) by resolving fragments against Goldmark auto-generated heading IDs and scrolling directly to the target rendered row (accounting for any prepended table of contents).
- **Keyboard Link Picker (`L`)**: Add a centered, theme-consistent overlay opened with `L` whenever the active document contains rendered Markdown links, listing each link's visible label, resolved target, and destination kind (`spec`/`change`/`archive`/`config`, `anchor`, `editor`, `web`, or `missing`), pre-selecting the first link in or after the visible viewport, and supporting `j`/`k`/arrows, `g`/`G`, `1`–`9` quick-open, `enter`, mouse click/wheel, and `esc`/`L`/outside click dismissal.
- **Discoverability**: Advertise `L links` and `backspace back` in contextual footer hints when applicable, and update `?` Help, `README.md`, and `docs/fork-changes.md`.

## Capabilities

### New Capabilities

_(none)_

### Modified Capabilities

- `tui-document-viewing`: Extend Markdown link handling with in-app OpenSpec file routing, `#fragment` heading anchor scrolling, back/forward navigation history, and a keyboard-accessible Link Picker modal.

## Impact

- **Keyboard shortcuts**:
  - `L`: Opens the Markdown Link Picker overlay when the active document contains rendered links (no-op otherwise).
  - `backspace`, `ctrl+o`, `alt+left`: Navigate back through in-app link history.
  - `alt+right`: Navigate forward through in-app link history.
  - No existing keybindings are replaced or shadowed (`l` remains focus-main; `ctrl+i`/`tab` remains panel cycling).
- **CLI flags**: None added or changed.
- **Cross-platform behavior (macOS, Linux, Windows)**:
  - Path resolution and tracked-artifact matching normalize path separators, symlinked roots (e.g., macOS `/var` → `/private/var`), and Windows drive-letter casing via existing `filepath.Clean`/`EvalSymlinks`/`normRootKey` helpers.
  - `backspace` and `ctrl+o` work reliably across macOS, Linux, and Windows terminals even when Option/Alt arrow chords (`alt+left`/`alt+right`) or `Ctrl+Click` are intercepted by the terminal or multiplexer.
  - External browser and `$VISUAL`/`$EDITOR`/`vi` launching for non-OpenSpec targets remains unchanged per platform.
- **Out of scope**:
  - Mutating or writing any files in `openspec/`, creating missing link targets, or shelling out to the `openspec` CLI (strictly preserving the read-only, zero-CLI viewer model).
  - Cross-session jumping into unrelated repositories outside the active repository/worktree view.
  - Inline preview tooltips or arbitrary HTML `<a name="...">` custom anchor parsing beyond Goldmark Markdown headings.
- **Affected code & docs**: `internal/ui/markdown_links.go`, `internal/ui/mainpane.go`, `internal/ui/mainpane_content.go`, `internal/ui/outline.go`, `internal/ui/outline_render.go`, `internal/ui/session.go`, `internal/ui/model.go`, `internal/ui/model_key.go`, `internal/ui/model_mouse.go`, `internal/ui/render.go`, `internal/ui/render_status.go`, `internal/ui/render_help.go`, new link-picker / anchor / navigation-history helpers and tests under `internal/ui/`, plus `README.md` and `docs/fork-changes.md`.
