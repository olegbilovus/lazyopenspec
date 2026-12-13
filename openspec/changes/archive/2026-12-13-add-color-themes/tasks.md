# Tasks

## 1. Built-in Theme Registry and CLI Configuration

- [x] 1.1 Refactor `internal/ui/theme.go` to add the 7 built-in themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`), `DefaultTheme`, `ThemeNames()`, `IsValidTheme(name)`, and `newThemeByName(name, isDark)` (keeping `newTheme(isDark)` backward-compatible), and include `m.theme.name` in `mainpane.go` markdown/diff cache keys; verify with unit tests in `internal/ui/theme_test.go` covering every theme in light and dark modes
- [x] 1.2 Add `Options.Theme` and update `main.go` to resolve `--theme` with `LAZYOPENSPEC_THEME` fallback and validate unknown names (exiting with status code 2 and listing valid themes); verify with unit tests in `main_test.go` covering default, `--theme`, `LAZYOPENSPEC_THEME`, flag precedence, and invalid theme rejection

## 2. Interactive Theme Picker Overlay (`t`), Docs, and Demo

- [x] 2.1 Implement the `t` Theme Picker overlay in `internal/ui/theme.go`, `internal/ui/model.go`, and `internal/ui/render.go` showing color swatches and `*` active marker, live-previewing on `j`/`k`/arrows/wheel, confirming via `enter`/`1`–`9`/click, reverting on `esc`/`t`, preserving the selected theme across `tea.BackgroundColorMsg`, and adding `t` to `?` help; verify with unit tests in `internal/ui/theme_test.go` and `TestViewFitsTerminal` across all terminal sizes
- [x] 2.2 Update `README.md`, `docs/fork-changes.md`, and `demo/demo.tape` to document `--theme` / `LAZYOPENSPEC_THEME` / `t` and re-record `docs/media/demo.gif` and `docs/media/demo.png` via `scripts/record-demo.ps1` showing the Theme Picker switching to `matte-industrial`; verify visually by inspecting the generated frames

## 3. Verification

- [x] 3.1 Run `gofmt`, `go vet ./...`, `go build ./...`, `go test -race . ./internal/ui ./internal/diffx ./internal/gitx`, and `openspec validate add-color-themes --strict` and verify all checks and tests pass
