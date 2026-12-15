package spec

import "testing"

func TestDeltaOperationsUseScenarioBodiesAndLocations(t *testing.T) {
	main := "## Requirements\n\n### Requirement: Login\nUsers SHALL authenticate.\n\n" +
		"#### Scenario: Login succeeds\n- **THEN** a session starts\n\n" +
		"#### Scenario: Challenge fails\n- **THEN** login fails\n"
	delta := "## MODIFIED Requirements\n\n### Requirement: Login\nUsers SHALL authenticate.\n\n" +
		"#### Scenario: Login succeeds\n- **THEN** a token is issued\n\n" +
		"```md\n#### Scenario: Example in a fence\n### Requirement: Example\n```\n\n" +
		"## REMOVED Requirements\n- ### Requirement: Legacy\n\n" +
		"## RENAMED Requirements\n- FROM: `### Requirement: Roles`\n- TO: `### Requirement: Permissions`\n"
	_, blocks, _, _ := parseMainSpec(main)
	ops := deltaOperationsFor(ConflictSource{File: "draft.md"}, delta, requirementContents(blocks))
	if len(ops) != 3 {
		t.Fatalf("operations: %+v", ops)
	}
	modified := ops[0]
	if modified.source.Line != 3 || modified.after.scenarios["Login succeeds"].line != 6 || len(modified.after.scenarios) != 1 {
		t.Fatalf("modified requirement: %+v, scenarios: %+v", modified, modified.after.scenarios)
	}
	if modified.before.scenarios["Login succeeds"].body == modified.after.scenarios["Login succeeds"].body ||
		modified.before.scenarios["Challenge fails"].body == "" {
		t.Fatal("scenario edit or omission was lost")
	}
	if ops[1].name != "Legacy" || ops[1].source.Line != 15 || ops[2].name != "Roles" || ops[2].renamed != "Permissions" || ops[2].source.Line != 18 {
		t.Fatalf("removal and rename: %+v", ops[1:])
	}
}
