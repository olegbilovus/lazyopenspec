# Tasks

## 1. Selection State, Highlighting, and Plain-Text Extraction

- [x] 1.1 Add document-space selection types (`docPos`, `selection`) and viewport content rect calculation (`mainViewportRect`) in `internal/ui`, and verify with unit tests that coordinates normalize forward/backward drags and map accurately across landscape, portrait, and zoomed layouts
- [x] 1.2 Add ANSI-aware selection highlight rendering (`applySelection`) using a light/dark selection style in `internal/ui/theme.go` and plain-text extraction (`extractSelection`) using `x/ansi` with trailing-space trimming, and verify with unit tests covering single-line, multi-line, wide/Unicode runes, styled markdown, and diff lines

## 2. Mouse Drag Interaction, Edge Scrolling, and Live-Edit Cancellation

- [x] 2.1 Handle `tea.MouseClickMsg`, `tea.MouseMotionMsg`, `tea.MouseReleaseMsg`, and wheel-while-dragging in `internal/ui/model.go` so left-click-drag highlights strictly within the main viewport, dragging past top/bottom edges or wheeling scrolls and extends selection, and plain clicks clear prior selection without copying; verify with `internal/ui` model tests
- [x] 2.2 Wire selection cancellation into `syncMain()` whenever `contentKey` changes (live file edits, target/tab switches, diff toggles, terminal resizes) and into side-panel/chrome clicks, and verify with unit tests that an incoming `loadedMsg` updating the viewed file clears an active selection
- [x] 2.3 Update `esc` handling in `internal/ui/model.go` so pressing `esc` clears an active selection first and returns to the driving list on the next `esc`, and verify with unit tests

## 3. Clipboard Integration, Copy Feedback, and Documentation

- [x] 3.1 Implement cross-platform clipboard copy helper emitting `tea.SetClipboard` (OSC 52) plus best-effort native OS clipboard fallback (`clip` with UTF-16LE on Windows, `pbcopy` on macOS, `wl-copy`/`xclip`/`xsel` on Linux), trigger it automatically on mouse release of a non-empty drag and on `y`, and verify with unit tests that release and `y` emit copy commands while plain clicks do not
- [x] 3.2 Add timed footer copy confirmation feedback (e.g., `Copied N lines` / `Copied N chars` expiring after 2 seconds without overriding `m.err`), update footer hints, help overlay (`?`), and `README.md` key/mouse notes, and verify with unit tests (including `TestViewFitsTerminal` across all sizes)

## 4. Verification

- [x] 4.1 Run `gofmt`, `go vet ./...`, `go test -race ./...` (or `make check`), and `openspec validate add-document-text-selection --strict` and verify all checks and UI tests pass
