# Spec Delta

## REMOVED Requirements

### Requirement: Working-tree diff view against HEAD
**Reason**: Moved to the dedicated `tui-diff-viewing` specification so `git-integration` remains focused on lock-free Git execution, status refresh, dirty markers, and merge-base detection.
**Migration**: See `openspec/specs/tui-diff-viewing/spec.md` (`Working-tree diff view against HEAD`).

### Requirement: Working-tree diff view against branch merge-base
**Reason**: Moved to the dedicated `tui-diff-viewing` specification so all main-pane diff views live in one capability.
**Migration**: See `openspec/specs/tui-diff-viewing/spec.md` (`Working-tree diff view against branch merge-base`).
