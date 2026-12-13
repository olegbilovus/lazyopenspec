# Tasks

## 1. Re-link Archived Activity Events and Fallback Resolution

- [x] 1.1 Update `applySnapshot` in `internal/ui/model.go` to re-link prior `ItemChange` entries in `m.events` to `ItemArchive` + archived ID when `EventArchived` arrives (and re-peek the current Activity entry if `panelActivity` is focused), and verify with unit tests that earlier events (`proposal.md`, `tasks.md`, `specs/<cap>/spec.md`) point to the archived change while a later new change with the same name stays linked to `Changes`
- [x] 1.2 Extract `resolveEvent` and `deltaCapability` in `internal/ui/model.go` so `peekEvent` and `jumpTo` fall back from missing `ItemChange` entries to the newest matching archived change by name and fall back to `Specs` for delta-spec events (`specs/<cap>/spec.md`) when the archived delta is absent, and update `jumpTo` to keep focus in `panelActivity` when no target exists; verify with unit tests covering archive peek/jump, Specs fallback, and removed-target no-op jump

## 2. Verification

- [x] 2.1 Run `gofmt`, `go vet ./...`, `go build ./...`, `go test -race ./internal/ui ./internal/gitx .` (or `make check`), and `openspec validate fix-archived-activity-links --strict` and verify all checks and tests pass
