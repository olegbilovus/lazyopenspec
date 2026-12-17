# Tasks

## 1. Keyboard text selection

- [x] 1.1 Add cursor movement, anchoring, and viewport reveal to the Markdown and diff views. Verify with UI model tests for a scrolled start, a range extending past the viewport, reversed movement, and wide or combined characters.
- [x] 1.2 Use the existing selection rendering and clipboard path for keyboard copy. Verify with an injected clipboard that plain Markdown, one-character selections, and wrapped diff code copy correctly, and that an unanchored cursor produces no write. Keep the existing mouse selection tests passing.
- [x] 1.3 Clear keyboard selection on `Esc`, focus or view changes, resize, and live edits. Verify with key and reload messages that the first `Esc` keeps main-pane focus, the next returns to the list, and a stale range cannot be copied.
- [x] 1.4 Document the selection workflow in Help and the README and add contextual footer hints. Verify the mode's key hints and that the controls remain readable in the 60×16 Help view.

## 2. Direct Problems navigation

- [x] 2.1 Open the existing Problems tab with `p` from Changes, Specs, and their main-pane previews. Verify through keyboard-driven UI tests that it handles validation-only and conflict-only items, opens a cross-worktree source with `Enter`, and preserves focus and tab for a clean item.
- [x] 2.2 Document `p` in Help and the README and show a contextual footer hint when Problems is available. Verify the hint in the compact layout and its absence for a clean item.

## 3. Integration verification

- [x] 3.1 With `ttyd` available, launch the built viewer in a browser at 1280×720 using a temporary repository with linked worktrees and a conflict whose source has a wrapped diff line. Exercise the normal layout and a 60×16 terminal using only keys. Open Problems, inspect a source diff, copy a passage, confirm the pasted text omits diff chrome and joins soft wraps, and return to Changes. Repeat selection in Markdown and edit the fixture during selection to confirm that the cursor and range disappear. Check mouse drag copy in the same fixture.
- [x] 3.2 Run `gofmt` on the changed Go files, `go vet ./...`, and `go test -race ./...`. Review the diff for scope and verify the change with `openspec validate keyboard-only-tui --strict`.
