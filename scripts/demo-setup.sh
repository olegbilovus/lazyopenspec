#!/usr/bin/env bash
# Prepares the demo workspace for demo/demo.tape:
#   - web-app (main branch): fixture repo with real config.yaml + uncommitted diff
#   - web-app-auth (linked worktree on feat/session-tokens): conflicting change
#     `rotate-session-tokens` targeting user-auth / Session expiry
#   - api-service (main branch): second independent repo for multi-session tracking
#
# Also supports `--live-edits <work-dir>` to emit two timed atomic edits to
# harden-session-security's delta spec so Activity always showcases v1..v3
# version history with Step (d) and semantic Total (D) diffs.
set -euo pipefail

here="$(cd "$(dirname "$0")/.." && pwd)"

atomic() {
	local tmp
	tmp="$(dirname "$1")/.$(basename "$1").$$.$RANDOM.tmp"
	cat >"$tmp"
	mv -f "$tmp" "$1"
}

if [ "${1:-}" = "--live-edits" ]; then
	work="${2:?work dir required}"
	delta="$work/web-app/openspec/changes/harden-session-security/specs/user-auth/spec.md"

	# Wait for VHS to launch lazyopenspec and complete the initial v1 snapshot.
	sleep 6
	if [ -f "$delta" ]; then
		awk '
			{ print }
			/^#### Scenario: Session list contents/ {
				getline; print
				getline; print
				getline; print
				print "- **AND** sessions from unknown locations display a security warning badge"
			}
		' "$delta" | atomic "$delta"
	fi

	# Second live edit right before Act 5 opens [4] Activity, guaranteeing a v3
	# delta spec at the top of Activity for Step (d) and semantic Total (D) diffs.
	sleep 15
	if [ -f "$delta" ]; then
		awk '
			/^## MODIFIED Requirements/ {
				print "### Requirement: Concurrent session limit"
				print "The system SHALL enforce a maximum of 5 active sessions per account and revoke the oldest session automatically when a new sign-in exceeds the limit."
				print ""
				print "#### Scenario: Sixth device signs in"
				print "- **WHEN** a user with 5 active sessions signs in from a sixth device"
				print "- **THEN** the oldest session is revoked and logged in the security audit trail"
				print ""
			}
			{ print }
		' "$delta" | atomic "$delta"
	fi
	exit 0
fi

work="${1:?work dir required}"
web="$work/web-app"
wt="$work/web-app-auth"
api="$work/api-service"

init_repo() {
	local dir="$1"
	rm -rf "$dir"
	mkdir -p "$dir"
	cp -Rp "$here/testdata/fixture/." "$dir/"
	git -C "$dir" init -q -b main
	git -C "$dir" add -A
	git -C "$dir" -c user.name=sim -c user.email=sim@example.com commit -qm "baseline"
}

# 1. Primary repo (web-app) with a realistic openspec/config.yaml.
init_repo "$web"
cat <<'EOF' | atomic "$web/openspec/config.yaml"
schema: spec-driven

context: |
  Tally web application (Go API + TypeScript SPA, PostgreSQL 17).
  All auth and export changes require explicit failure scenarios.
  Keep specs concise, testable, and aligned with production SLAs.

rules:
  proposal:
    - Include a clear Why section and list every affected capability
    - Flag breaking API or schema migrations explicitly
  specs:
    - Use SHALL or MUST on the first line of every requirement
    - Preserve existing scenarios when modifying a requirement
  tasks:
    - Keep top-level tasks atomic and verifiable with automated tests
EOF
git -C "$web" add openspec/config.yaml
git -C "$web" -c user.name=sim -c user.email=sim@example.com commit -qm "docs: add openspec project config"

# 2. Linked Git worktree (web-app-auth) on feat/session-tokens with a change
#    named `rotate-session-tokens` (sorts last alphabetically so `1` + `G`
#    always selects it) that conflicts with `harden-session-security` on
#    user-auth / Session expiry.
git -C "$web" worktree add -q -b feat/session-tokens "$wt"
rm -rf "$wt/openspec/changes/harden-session-security" \
       "$wt/openspec/changes/add-csv-export-filters" \
       "$wt/openspec/changes/add-due-dates" \
       "$wt/openspec/changes/add-task-search" \
       "$wt/openspec/changes/add-workspace-invites"

rot="$wt/openspec/changes/rotate-session-tokens"
mkdir -p "$rot/specs/user-auth"
printf 'schema: spec-driven\ncreated: %s\n' "$(date +%F)" | atomic "$rot/.openspec.yaml"
cat <<'EOF' | atomic "$rot/proposal.md"
## Why

Enterprise teams need automatic refresh-token rotation with a 24-hour idle window so long debugging sessions do not expire mid-workflow.

## What Changes

- Rotate session cookies on privilege elevation and every 6 hours
- Adjust `Session expiry` idle timeout to 24 hours and absolute lifetime to 14 days

## Impact

- Affected specs: `user-auth`
EOF
cat <<'EOF' | atomic "$rot/tasks.md"
## 1. Token rotation

- [x] 1.1 Add token family tracking to session store
- [x] 1.2 Rotate cookie on role or password change
- [x] 1.3 Detect reused refresh tokens and revoke family
- [ ] 1.4 Update session expiry window configuration
- [ ] 1.5 Add integration tests for rotation race conditions
EOF
cat <<'EOF' | atomic "$rot/specs/user-auth/spec.md"
## MODIFIED Requirements

### Requirement: Session expiry
Sessions SHALL expire after 24 hours without activity and MUST expire no later than 14 days after creation, rotating the token identifier on each renewal.

#### Scenario: Expired session
- **WHEN** a request arrives with a session cookie last used more than 24 hours ago
- **THEN** the system deletes the session and redirects to the login page

#### Scenario: Activity extends session
- **WHEN** a request arrives with a session last used within 24 hours and under 14 days old
- **THEN** the request succeeds and the session's last-used time is updated
EOF
git -C "$wt" add -A
git -C "$wt" -c user.name=sim -c user.email=sim@example.com commit -qm "feat(auth): draft rotate-session-tokens"

# 3. Uncommitted working-tree edit in web-app on harden-session-security so `d`
#    (git diff HEAD) always renders a rich, word-wrapped GitLab MR-style diff
#    with inline word highlights.
cat <<'EOF' | atomic "$web/openspec/changes/harden-session-security/specs/user-auth/spec.md"
## ADDED Requirements

### Requirement: Session revocation
Users SHALL be able to list every active session across devices and revoke any single session immediately, and every revoked session MUST be rejected on its next authenticated API or browser request.

#### Scenario: Revoke another device
- **WHEN** a user revokes a session belonging to another device from the Active sessions page
- **THEN** the next request using that session is rejected with HTTP 401 and redirected to the login page

#### Scenario: Session list contents
- **WHEN** a user opens the Active sessions page
- **THEN** each session shows its creation time, last-used time, IP region, and user agent
- **AND** the current session is labelled "This device"

## MODIFIED Requirements

### Requirement: Session expiry
Sessions SHALL expire after 12 hours without activity and MUST expire no later than 7 days after creation regardless of activity, clearing both cookie and server-side store entries.

#### Scenario: Idle timeout
- **WHEN** a request arrives with a session last used more than 12 hours ago
- **THEN** the system deletes the session and redirects to the login page

#### Scenario: Activity extends idle window
- **WHEN** a request arrives with a session last used 11 hours ago
- **THEN** the request succeeds and the session's last-used time is updated

#### Scenario: Absolute lifetime reached
- **WHEN** a request arrives with a session created more than 7 days ago, even if it was used within the last hour
- **THEN** the system deletes the session and redirects to the login page

## REMOVED Requirements

### Requirement: Remember me
**Reason**: Long-lived sessions were flagged as high risk in pentest PT-2026-09 (finding H-2).
**Migration**: None for users; all sessions now follow the standard expiry rules. The `remember_me` column is dropped in the following release.

## RENAMED Requirements

- FROM: `### Requirement: Password login`
- TO: `### Requirement: Password authentication`
EOF

# 4. Second independent repository (api-service) for multi-session switching.
init_repo "$api"
