# README demo: records lazyopenspec tracking two simulated repos (web-app and
# api-service) driven by scripts/swarm-sim.sh.
#
# Run via scripts/record-demo.ps1 (Windows) or scripts/record-demo.sh (macOS/Linux),
# which build lazyopenspec into dist/demo-work, start both simulators, run
# `vhs demo/demo.tape`, and compress dist/demo-raw.gif into docs/media/demo.gif.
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
Sleep 1.5s
Show

# 1. Watch Follow mode track live agent edits in web-app while api-service
#    accumulates unread edits in the background ([1/2 · +N new]).
Sleep 4.5s
Screenshot "docs/media/demo.png"

# 2. GitLab MR-style diff of the active file, then back to rendered markdown.
Type "d"
Sleep 3s
Type "d"
Sleep 800ms

# 3. Turn off Follow, open Activity [4] to show expandable v1..vN versions,
#    then toggle Step diff (d) and Total diff (D).
Type "f"
Sleep 400ms
Type "4"
Sleep 1.8s
Type "j"
Sleep 1.2s
Type "d"
Sleep 2.2s
Type "D"
Sleep 2.2s
Type "d"
Sleep 600ms

# 4. Open Theme Picker (t), live-preview Matte Industrial & Catppuccin Mocha,
#    then apply Matte Industrial.
Type "t"
Sleep 1.2s
Type "j"
Sleep 1.8s
Type "j"
Sleep 1s
Type "k"
Sleep 1.2s
Enter
Sleep 2s

# 5. Open Session Switcher (x) in Matte Industrial theme showing unread edits
#    on api-service, then quick-jump to session 2.
Type "x"
Sleep 2.5s
Type "2"
Sleep 3s

Hide
Type "q"
Sleep 500ms
