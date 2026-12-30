# Design

## Context

See `proposal.md` for motivation and scope.

Currently, `internal/ui/mainpane_content.go` configures Goldmark with `parser.WithAutoHeadingID()` and `fragmentLinkTransformer` (which rewrites `#heading` to `./#heading` so Glamour emits OSC 8 hyperlinks). `internal/ui/markdown_links.go` extracts `linkSpan` cell coordinates via `renderedLinkSpans` (before `removeLinkMarkers` strips OSC 8 escapes), and `openMarkdownLink` delegates to `resolveLinkTarget` which rejects any non-empty `u.Fragment` and sends all local files to `$VISUAL`/`$EDITOR`/`vi`.

Relevant architectural constraints from `openspec/config.yaml`:
- Strictly read-only, zero runtime `openspec` CLI calls, stat-based polling, and lock-free Git (`GIT_OPTIONAL_LOCKS=0`).
- Cross-platform path handling across macOS, Linux, and Windows (including symlinked roots and drive-letter casing).
- Must keep plain-text selection, TOC row offsets, and `Ctrl+F` search free of synthetic escape sequences.

## Goals / Non-Goals

**Goals:**
- Route relative Markdown links targeting tracked OpenSpec files (across `Changes`, `Specs`, `Archive`, `config.yaml`, and linked Git worktrees) directly inside `lazyopenspec`.
- Resolve `#fragment` anchors (same-document and cross-file) to exact rendered viewport rows using Goldmark's heading IDs without polluting displayed text or selection metadata.
- Provide a per-session Back/Forward navigation stack restoring exact panel, item, tab, Activity state, diff mode, and vertical scroll offset.
- Provide a keyboard- and mouse-accessible Link Picker modal (`L`) visually consistent with `Theme Picker` and `Session Switcher`.

**Non-Goals:**
- Parsing raw HTML `<a id="...">` / `<a name="...">` anchors outside standard Markdown headings.
- Navigating across unrelated sessions in the Session Switcher (routing is scoped to the active repository view and its linked worktrees).
- Modifying files or creating missing targets.

## Decisions

### 1. Unified link classification and tracked OpenSpec target resolution
**Decision:** Replace the `(string, bool, error)` return of `resolveLinkTarget` with a structured `resolvedLink` type (`kind`: `linkWeb`, `linkAnchor`, `linkLocal`; `url`/`path`, `fragment`) and add a separate `Model.resolveOpenSpecTarget(absPath string)` resolver that maps a local file path to a `(panelID, viewItemID, tabKey, ok)` tuple.

- **Same-document anchors:** When `u.Scheme == "" && u.Host == "" && u.RawQuery == "" && u.Fragment != ""` and `u.Path` is `""`, `"."`, or `"./"`, classify as `linkAnchor` (matching `fragmentLinkTransformer`'s `./#fragment` output as well as bare `#fragment`).
- **Local files with optional fragments:** Allow `u.Fragment` on local file links (preserving URL unescaping via `url.Parse` and Windows volume handling). Stat the path as a regular file. If the path maps to a tracked OpenSpec file, route in-app and apply `fragment` after rendering; otherwise fall back to external editor launch with the file path (ignoring `#fragment`).
- **Worktree-aware path matching:** Normalize paths using a small helper (`canonicalPathKey`) that applies `filepath.EvalSymlinks` (falling back to `filepath.Clean`) and `normRootKey` (case-folding on Windows). Search `m.fileSession(m.docSource)` first, then remaining `m.repositoryMembers()`, matching against `snap.Config`, `snap.Specs`, `snap.Changes` artifacts, and `snap.Archive` artifacts, and translating `{sessionID, nativeID, panel}` to the combined view ID via `m.viewID(origin)` (handling deduplicated worktree specs and inherited drafts accurately).

**Alternative considered:** String-matching relative paths against `openspec/...` path prefixes. Rejected because linked worktrees, symlinks, and deduplicated `repositoryView` items make canonical file-path lookup against loaded session snapshots far more accurate and resilient.

### 2. Heading anchor-to-row resolution reusing `outlineRows` metadata rendering
**Decision:** Compute heading anchors on demand when a `#fragment` link is activated:
1. Parse the target Markdown source with Goldmark + `extension.GFM` + `extension.DefinitionList` + `parser.WithAutoHeadingID()` (the exact same parser configuration used in `mdRenderer.render`).
2. Walk `*ast.Heading` nodes in document order to collect `{id string, line int}` pairs where `id` comes from Goldmark's `id` attribute (e.g., `overview`, `overview-1`) and `line` is the 1-based source line number derived from the heading's `Lines()` byte offset.
3. Match the requested fragment (URL-unescaped, trimmed, case-insensitive) against collected heading IDs.
4. Convert the matched 1-based source line to its rendered viewport row by passing a single-entry `[]spec.OutlineEntry{{Line: line}}` through `m.renderer.outlineRows(...)` (using the target's `path`, `mod`, `src`, `width`, `theme`, `markdownDocKind`, and `widthMethod`), then add `m.tocRows` so the scroll target accounts for any expanded or collapsed TOC above the body.
5. For cross-file `path.md#fragment` jumps, store a pending anchor on `sessionState` (`pendingAnchor string`) consumed right inside `installMainContent` after the target document and its TOC are rendered (and if the fragment does not match, leave scroll at top and set `m.err`).

**Alternative considered:** Embedding permanent anchor OSC-8 markers inside `mdRenderer.render` on every render. Rejected because `outlineRows` already establishes a clean, cached metadata-render separation that guarantees zero interference with visible wrapping, selection, `Ctrl+F`, or copy.

### 3. Logical link extraction for the `L` Link Picker
**Decision:** Extend `renderedLinkSpans` (or add a companion `extractDocumentLinks` pass over the pre-stripped OSC-8 rendered string) to produce both:
- `docLinks []linkSpan` (unchanged hit-test spans for `Ctrl+Click`, shifted by `m.tocRows` in `withOutline`), and
- `docLinkItems []docLink` (`label`, `target`, `line` — one logical entry per link occurrence, collapsing wrapped lines of the same link into a clean single-line label, with `line` shifted by `m.tocRows` in `withOutline`).

When `L` is pressed:
- Open `m.showLinks = true` only when `len(m.docLinkItems) > 0` (and close any other overlay first).
- Pre-select the first `docLink` whose `line >= m.vp.YOffset()` (falling back to `0` if all links are above the viewport).
- Classify each link's kind badge (`spec`, `change`, `archive`, `config`, `anchor`, `editor`, `web`, `missing`) using the unified link resolver so users can see before opening whether a link stays in-app, opens `$EDITOR`, opens the browser, or is broken.
- Render the modal using `painter`, `th.selBg`, `▌` cursor bar, and `fitModalHints` (matching `Theme Picker` in `theme_picker.go`).

**Alternative considered:** Parsing links purely from Goldmark AST without rendered line numbers. Rejected because extracting from the rendered OSC-8 output guarantees 1:1 parity with `Ctrl+Click` links and gives exact rendered viewport line numbers for pre-selecting the first visible link.

### 4. Per-session Back / Forward navigation stack
**Decision:** Add `navBack []navLocation`, `navForward []navLocation`, and `pendingScroll *int` / `pendingAnchor string` on `sessionState`, capped at 64 entries per stack.
- `navLocation` stores: `fromActivity`, `activeActivity`, `panel`, `itemID`, `tabKey`, `diffMode`, `diffBase`, `diffTotal`, `scrollY`.
- Pushing a location occurs only when an in-app navigation (cross-file OpenSpec link or resolved same-document `#fragment`) actually succeeds; failed/missing links do not pollute history.
- Restoring a location checks whether the target still exists (either the Activity row/version or the item+tab in `unfilteredView()`, revealing via `filterReveal` if filtered). Stale entries are popped and skipped cleanly.
- Bind `backspace`, `ctrl+o`, and `alt+left` to Back, and `alt+right` to Forward when no modal, filter input, TOC focus, or keyboard selection is active. (Never bind `ctrl+i`, which terminals send identically to `tab`.)

### 5. Modal precedence & mouse routing
**Decision:** Integrate `m.showLinks` into the existing overlay pipeline alongside `showThemes`, `showSessions`, `showHelp`, and `search.open`:
- `handleKey`: dispatch `m.handleLinkPickerKey(msg)` at the top alongside other overlays.
- `handleWheel` / `handleClick` / `handleMotion` / `handleLinkClick`: route wheel and clicks to the Link Picker when `m.showLinks` is true, and suppress underlying drag/link-click handling.
- `render.go`: composite `m.renderLinkPicker(r)` with `overlayAt(...)` so OLED `#000000` background painting and ANSI edge preservation work automatically.

## Risks / Trade-offs

- **Wrapped OSC-8 hyperlinks across lines** → Glamour may emit a single OSC-8 span across `\n` or close/reopen per line depending on inline styles inside the link label. Extracting logical links should concatenate contiguous wrapped text segments of the same link occurrence while keeping distinct adjacent links with identical URLs separate (using plain-text gap detection between spans). Unit tests will verify wrapped links, formatted link labels, and duplicate-destination links.
- **Heading slug edge cases (punctuation, colons in `Requirement: Foo`, duplicate headings)** → Using Goldmark's own `parser.WithAutoHeadingID()` AST pass guarantees exact parity with GitHub/Goldmark slugification, including `requirement-foo` and `-1`/`-2` duplicate suffixes.
- **Symlinked temp dirs on macOS / drive-letter case on Windows** → `canonicalPathKey` resolving symlinks and applying `normRootKey` ensures `resolveOpenSpecTarget` matches cleanly across all three platforms.
- **Terminal variability for `alt+left` / `alt+right`** → `backspace` and `ctrl+o` serve as universal cross-terminal Back keys, while `alt+left` / `alt+right` provide optional browser-style ergonomics where terminals emit Alt-arrow sequences.
