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

Both scripts build `lazyopenspec` into `dist/demo-work/`, start `scripts/swarm-sim.sh` on two simulated repositories (`web-app` and `api-service`), run `vhs demo/demo.tape` to capture `dist/demo-raw.gif` and `docs/media/demo.png`, shrink the GIF with `ffmpeg` (12 fps, 64 colors, last frame held 2s) into `docs/media/demo.gif`, and clean up the temporary repos and simulator processes.

Because the simulator is randomized, re-run if a take looks quiet.
