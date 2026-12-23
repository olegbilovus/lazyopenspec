# Design

## Context

Glamour renders Markdown into wrapped terminal text; the viewport click handler currently starts selection and has no link hit testing. The editor action already suspends the TUI and launches a user-selected executable. See the proposal and spec for scope.

## Goals / Non-Goals

**Goals:** Map displayed link spans to their destinations through wrapping and scrolling, retain normal selection, and launch the appropriate user-requested external application.

**Non-Goals:** A general file browser, in-app file preview, link activation in diffs, and execution of arbitrary URI schemes.

## Decisions

- Track link destinations alongside rendered display coordinates, accounting for grapheme widths, wrapping, viewport offsets, resizing and live re-rendering. Use the Markdown parser's interpretation rather than regexes, and test inline links, reference links and autolinks. Avoid matching rendered text alone because labels can repeat.
- Recognize Ctrl+left-click only on a link in the Markdown preview; preserve plain click and drag selection. Terminal support is not universal, so document limitations and use the integration fixture to assess whether the interaction needs a follow-up change.
- Resolve local paths against the actual source artifact directory, not the current process or active session root. Decode URL-escaped paths; reject unsupported schemes, missing paths, directories and fragments that cannot be honored instead of silently opening the wrong location. For historical Activity views, resolve against the source artifact path and use current filesystem content.
- Reuse editor resolution and TUI suspension for local files. For HTTP(S), invoke the platform browser opener with the URL as a separate argument, without shell interpolation; handle launch errors. The browser runs on the TUI host, which may be remote when using ttyd or SSH.
- Make launch behavior injectable in tests to avoid opening real editors and browsers. Keep link metadata synchronized with the rendered content and invalidate it when the view changes.

## Risks / Trade-offs

- [Terminal intercepts Ctrl+click or does not report modifiers] → Verify ttyd and available native terminals, document observed limitations, and revisit the gesture after testing.
- [Rendered link coordinates drift after wrapping or resize] → Exercise repeated labels, narrow widths, Unicode, scrolling and live updates with model tests and a fixture.
- [User-supplied links could invoke unintended handlers] → Limit web schemes to HTTP(S), treat paths as arguments, and never invoke a shell with link text.
- [Browser launch on a remote host cannot open a local browser] → Explain host-side behavior in help or documentation and report launch failures.
