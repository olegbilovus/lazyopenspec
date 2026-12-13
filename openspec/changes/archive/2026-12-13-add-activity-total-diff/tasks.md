# Tasks

## 1. Activity Step vs Total Diff Base (`D`) and Clickable Diff Badge

- [x] 1.1 Add `diffTotal` state and `D` keybinding in `internal/ui/model.go` (enabling diff in Total mode if diff is off in Activity, flipping Step ↔ Total if diff is on, and leaving non-Activity panels untouched), update `activityDiffTexts` and `syncMainActivity` in `internal/ui/mainpane.go` so Total mode diffs `versions[0] → vK` on regular files and projects `vK` onto `openspec/specs/<cap>/spec.md` via `spec.ApplyDelta` on delta specs, and verify with unit tests in `internal/ui/activity_test.go`
- [x] 1.2 Make the right-aligned `[diff: ...]` badge in `tabBarLayout` (`internal/ui/mainpane.go`) clickable via `headerHit{toggleDiffTotal: true}` to flip Step ↔ Total without leaving Activity mode, add `D total` / `D step` footer hints and `?` help entry in `internal/ui/render.go`, update `README.md`, and verify with unit tests in `internal/ui/activity_test.go`

## 2. Verification

- [x] 2.1 Run `gofmt`, `go vet ./...`, `go build ./...`, `go test -race ./internal/ui ./internal/diffx ./internal/gitx .`, and `openspec validate add-activity-total-diff --strict` and verify all checks and tests pass
