# README demo: showcases lazyopenspec's most valuable features across two repos
# (web-app + linked worktree web-app-auth on feat/session-tokens, and api-service):
#   1. Live Follow mode, task progress, linked worktrees, and conflict/error badges
#   2. Unified Problems & Conflicts tab (p) + cross-worktree source jump (enter)
#   3. Word-wrapped GitLab MR-style diff (d) with dual line numbers & word highlights
#   4. Specs panel: sticky syntax-highlighted config.yaml + pending spec deltas (])
#   5. Activity expandable v1..vN versions with Step (d) vs semantic Total (D) diff
#   6. Responsive layout cycling (v: portrait -> landscape -> auto)
#   7. Live-preview Color Theme Picker (t)
#   8. Multi-session & worktree Session Switcher (x) with unread badges
#
# Run via scripts/record-demo.ps1 (Windows) or scripts/record-demo.sh (macOS/Linux).
Output "dist/demo-raw.gif"

Set FontFamily "Cascadia Mono, Menlo, Consolas, monospace"
Set FontSize 14
Set Width 1420
Set Height 780
Set Padding 20
Set LineHeight 1.15
Set TypingSpeed 50ms
Set CursorBlink false
Set Theme "Catppuccin Mocha"

Env COLORTERM "truecolor"

# Launch straight into the TUI (works identically in bash, zsh, and pwsh).
Hide
Type "cd dist/demo-work" Enter
Sleep 300ms
Type "lazyopenspec web-app api-service --follow" Enter
Wait+Screen@15s /Activity/
Sleep 1.8s
Show

# 1. Watch Follow mode track live edits in web-app while web-app-auth worktree
#    surfaces `2 worktrees` + `1 conflict` and api-service accumulates `+N new`.
Sleep 4.2s
Screenshot "docs/media/demo.png"

# 2. Turn off Follow, jump to `rotate-session-tokens` [feat/session-tokens] at
#    the bottom of Changes, open Problems (`p`) to inspect the cross-worktree
#    conflict, and jump (`enter`) straight to the conflicting source on `main`.
Type "f"
Sleep 350ms
Type "1"
Sleep 250ms
Type "G"
Sleep 1.2s
Type "p"
Sleep 2.4s
Enter
Sleep 1.8s

# 3. Toggle word-wrapped GitLab MR-style diff (`d`) against HEAD on that source.
Type "d"
Sleep 2.8s
Type "d"
Sleep 600ms

# 4. Specs (`[2]`): view sticky syntax-highlighted `config.yaml`, then jump to
#    `user-auth` (`G`) and open its pending delta tab side-by-side (`]`).
Type "2"
Sleep 250ms
Type "g"
Sleep 1.8s
Type "G"
Sleep 1.1s
Type "]"
Sleep 1.8s

# 5. Activity (`[4]`): expand captured `v1..vN` versions of the latest edited
#    artifact, then toggle Step diff (`d`) and semantic Total diff (`D`).
Type "4"
Sleep 250ms
Type "g"
Sleep 1.5s
Type "d"
Sleep 2.4s
Type "D"
Sleep 2.4s
Type "d"
Sleep 600ms

# 6. Cycle responsive layout (`v`): flip into stacked portrait layout, then
#    cycle back to `auto` landscape.
Type "v"
Sleep 1.8s
Type "v"
Sleep 350ms
Type "v"
Sleep 500ms

# 7. Open Theme Picker (`t`), live-preview Matte Industrial & Catppuccin Mocha,
#    and apply Matte Industrial.
Type "t"
Sleep 1s
Type "j"
Sleep 1.3s
Type "j"
Sleep 900ms
Type "k"
Sleep 1s
Enter
Sleep 1.2s

# 8. Open Session Switcher (`x`) showing linked worktree `local` counts, wrapped
#    paths, and unread `+N new` edits on api-service, then quick-jump (`2`).
Type "x"
Sleep 2.4s
Type "2"
Sleep 2.6s

Hide
Type "q"
Sleep 500ms
