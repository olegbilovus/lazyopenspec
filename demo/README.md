# Demo

Record an updated `docs/media/demo.gif` and `docs/media/demo.png` (needs `vhs` 0.12+, `ttyd`, `ffmpeg`, `go`, and `bash`).

- **macOS / Linux:**
  ```sh
  scripts/record-demo.sh
  ```
- **Windows (PowerShell, with Git Bash installed):**
  ```powershell
  .\scripts\record-demo.ps1
  ```

Both scripts build `lazyopenspec` into `dist/demo-work/`, prepare the demo workspace via `scripts/demo-setup.sh` (`web-app` with project `config.yaml` and an uncommitted delta edit, linked Git worktree `web-app-auth` on `feat/session-tokens` introducing a cross-worktree conflict on `user-auth`, and `api-service` as a second independent repo), launch `scripts/swarm-sim.sh` and timed live edits, run `vhs demo/demo.tape` to capture `dist/demo-raw.gif` and `docs/media/demo.png`, compress the GIF with `ffmpeg` (12 fps, 64 colors, last frame held 2s) into `docs/media/demo.gif`, and clean up all temporary repos and background processes.

The tape showcases:
1. Live Follow mode, task progress, linked worktrees, and conflict/validation indicators
2. Unified `Problems` & cross-worktree conflict review (`p`) and jumping directly to the conflicting source (`enter`)
3. Word-wrapped GitLab MR-style diffs (`d`) with dual line numbers and inline word highlights
4. Specs (`[2]`): sticky syntax-highlighted `config.yaml` and pending spec deltas (`]`)
5. Activity (`[4]`): expandable `v1..vN` versions with Step (`d`) vs semantic Total (`D`) diffs
6. Responsive layout cycling (`v`: portrait → landscape → auto)
7. Live-preview Color Theme Picker (`t`)
8. Multi-session & linked-worktree Session Switcher (`x`) with unread badges
