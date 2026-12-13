# Tasks

## 1. Clickable Row 3 & Row 4 Header Layout and Hit Testing

- [x] 1.1 Refactor `tabBar` / `tabWindow`, `changeHeader` row 3, and `specHeader` row 3 in `internal/ui/mainpane.go` to return shared `[]headerHit` display-column bounds alongside the rendered strings, and add `clickMainHeader(row, relX int)` and `selectSpecDeltaTab(t target)` (handling visible file/delta tabs, `‹`/`›` overflow arrows, present `✓ proposal`/`✓ design`/`✓ specs`/`✓ tasks` chips while ignoring `○` chips, and `Δ pending:` change IDs on main specs), verifying exact hitboxes with unit tests across change tabs, spec pending deltas, fresh/git markers, and narrow/overflowing widths
- [x] 1.2 Wire row 3 and row 4 left-clicks in `handleClick` and row 4 mouse-wheel tab cycling (`!m.sel.dragging`) in `handleWheel` in `internal/ui/model.go` (clearing `fromActivity` and selection while focusing `panelMain` and preserving `diffMode`), update `README.md` mouse notes, and verify with `internal/ui` model tests across landscape, portrait, and zoomed layouts

## 2. Verification

- [x] 2.1 Run `gofmt`, `go vet ./...`, `go build ./...`, `go test -race ./internal/ui ./internal/diffx ./internal/gitx .`, and `openspec validate add-clickable-file-tabs --strict` and verify all checks and tests pass
