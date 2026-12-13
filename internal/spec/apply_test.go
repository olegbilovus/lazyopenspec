package spec

import (
	"strings"
	"testing"
)

func TestApplyDelta(t *testing.T) {
	mainSpec := strings.Join([]string{
		"# user-auth Specification",
		"",
		"## Purpose",
		"Handles authentication.",
		"",
		"## Requirements",
		"",
		"### Requirement: Password login",
		"Users SHALL sign in with email and password.",
		"",
		"#### Scenario: Valid login",
		"- **WHEN** valid credentials are submitted",
		"- **THEN** a session is created",
		"",
		"### Requirement: Session expiry",
		"Sessions SHALL expire after 30 days.",
		"",
		"#### Scenario: Expired session",
		"- **WHEN** a session is older than 30 days",
		"- **THEN** it is rejected",
		"",
		"### Requirement: Legacy tokens",
		"Legacy tokens SHALL be accepted.",
		"",
	}, "\n")

	t.Run("ADDED only preserves all existing requirements untouched", func(t *testing.T) {
		delta := strings.Join([]string{
			"## ADDED Requirements",
			"",
			"### Requirement: MFA",
			"Users SHALL be able to enable TOTP MFA.",
			"",
			"#### Scenario: Valid TOTP",
			"- **WHEN** a valid code is entered",
			"- **THEN** login succeeds",
		}, "\n")
		proj, ok := ApplyDelta(mainSpec, delta)
		if !ok {
			t.Fatal("expected ok == true")
		}
		for _, keep := range []string{"### Requirement: Password login", "### Requirement: Session expiry", "### Requirement: Legacy tokens"} {
			if !strings.Contains(proj, keep) {
				t.Errorf("untouched requirement missing: %s\n%s", keep, proj)
			}
		}
		if !strings.Contains(proj, "### Requirement: MFA") {
			t.Errorf("added requirement missing:\n%s", proj)
		}
		if strings.Contains(proj, "## ADDED Requirements") {
			t.Errorf("delta header leaked into projected spec:\n%s", proj)
		}
	})

	t.Run("MODIFIED, REMOVED, RENAMED, and ADDED combined", func(t *testing.T) {
		delta := strings.Join([]string{
			"## RENAMED Requirements",
			"- FROM: `### Requirement: Session expiry`",
			"- TO: `### Requirement: Session timeout`",
			"",
			"## REMOVED Requirements",
			"- ### Requirement: Legacy tokens",
			"",
			"## MODIFIED Requirements",
			"",
			"### Requirement: Session timeout",
			"Sessions SHALL expire after 14 days.",
			"",
			"#### Scenario: Expired session",
			"- **WHEN** a session is older than 14 days",
			"- **THEN** it is rejected",
			"",
			"## ADDED Requirements",
			"",
			"### Requirement: Passkeys",
			"Users SHALL be able to sign in with passkeys.",
		}, "\n")
		proj, ok := ApplyDelta(mainSpec, delta)
		if !ok {
			t.Fatal("expected ok == true")
		}
		if !strings.Contains(proj, "### Requirement: Password login") {
			t.Errorf("untouched Password login should remain:\n%s", proj)
		}
		if strings.Contains(proj, "### Requirement: Legacy tokens") {
			t.Errorf("removed requirement still present:\n%s", proj)
		}
		if strings.Contains(proj, "### Requirement: Session expiry") {
			t.Errorf("old renamed heading still present:\n%s", proj)
		}
		if !strings.Contains(proj, "### Requirement: Session timeout\nSessions SHALL expire after 14 days.") {
			t.Errorf("renamed+modified requirement not applied:\n%s", proj)
		}
		if !strings.Contains(proj, "### Requirement: Passkeys") {
			t.Errorf("added requirement missing:\n%s", proj)
		}
	})

	t.Run("non-delta draft returns ok=false", func(t *testing.T) {
		if _, ok := ApplyDelta(mainSpec, "# Draft spec\n\nJust notes.\n"); ok {
			t.Error("expected ok == false when delta has no operation sections")
		}
	})
}
