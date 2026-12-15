package spec

import (
	"path/filepath"
	"strings"
	"testing"
)

const conflictReq = "### Requirement: Login\nUsers SHALL authenticate.\n\n"
const conflictSuccess = "#### Scenario: Success\n- **THEN** a session starts\n\n"
const conflictFailure = "#### Scenario: Failure\n- **THEN** sign-in fails\n\n"
const conflictOther = "### Requirement: Logout\nUsers SHALL sign out.\n\n#### Scenario: Success\n- **THEN** the session ends\n"
const conflictMain = "## Requirements\n\n" + conflictReq + conflictSuccess + conflictFailure + conflictOther

func conflictDraft(id, delta string) Change {
	c := Change{ID: id}
	if delta != "" {
		c.Artifacts = []Artifact{{Kind: KindDelta, Rel: "specs/auth/spec.md", Path: id + "/specs/auth/spec.md", Content: delta}}
	}
	return c
}

func conflictSnapshot(root, main string, changes ...Change) *Snapshot {
	s := &Snapshot{Root: root, Dir: filepath.Join(root, "openspec"), Exists: true, Changes: changes}
	if main != "" {
		s.Specs = []Spec{{ID: "auth", Path: filepath.Join(s.Dir, "specs", "auth", "spec.md"), Content: main}}
	}
	return s
}

func TestActiveDeltaConflicts(t *testing.T) {
	change := func(block string) string { return "## MODIFIED Requirements\n\n" + block }
	editSuccess := strings.ReplaceAll(conflictSuccess, "a session starts", "a token is issued")
	editFailure := strings.ReplaceAll(conflictFailure, "sign-in fails", "an alert appears")
	add := "## ADDED Requirements\n\n" + strings.ReplaceAll(conflictReq, "Login", "Passkeys") + conflictSuccess
	rename := "## RENAMED Requirements\n- FROM: `### Requirement: Login`\n- TO: `### Requirement: Passkeys`\n"
	for _, test := range []struct{ name, left, right, message, action string }{
		{"same scenario", change(conflictReq + editSuccess + conflictFailure), change(conflictReq + strings.ReplaceAll(conflictSuccess, "session", "challenge") + conflictFailure), `"Success"`, "Edits scenario"},
		{"scenario removal", change(conflictReq + conflictFailure), change(conflictReq + editSuccess + conflictFailure), `"Success"`, "Drops scenario"},
		{"replacement warning", change(conflictReq + editSuccess + conflictFailure), change(conflictReq + conflictSuccess + editFailure), "overwrite", "Edits requirement"},
		{"removal", "## REMOVED Requirements\n### Requirement: Login\n", change(conflictReq + editSuccess), "same requirement", "Removes requirement"},
		{"rename source", rename, change(conflictReq + editSuccess), "same requirement", `to "Passkeys"`},
		{"rename destination", rename, add, "same requirement name", `to "Passkeys"`},
		{"duplicate addition", add, add, "same requirement", "Adds requirement"},
		{"different requirement", change(conflictReq + editSuccess), change(conflictOther), "", ""},
		{"unfinished draft", change(""), change(conflictReq + editSuccess), "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			a, b := conflictDraft("left", test.left), conflictDraft("right", test.right)
			for _, snapshots := range [][]*Snapshot{
				{conflictSnapshot("left", conflictMain, a, b)},
				{conflictSnapshot("left", conflictMain, a), conflictSnapshot("right", conflictMain, b)},
			} {
				snapshots[0].Archive = []Change{conflictDraft("archived", test.right)}
				report := DetectConflicts(snapshots, nil)
				if test.message == "" {
					if len(report.Conflicts) != 0 {
						t.Fatalf("unexpected conflicts: %+v", report.Conflicts)
					}
					continue
				}
				if len(report.Conflicts) != 1 || !strings.Contains(report.Conflicts[0].Message, test.message) ||
					!strings.Contains(report.Conflicts[0].Sources[0].Action, test.action) {
					t.Fatalf("unexpected conflicts: %+v", report.Conflicts)
				}
			}
		})
	}
}

func TestDirectSpecDeletionNeedsConfirmedAbsence(t *testing.T) {
	delta := "## MODIFIED Requirements\n" + conflictReq + conflictSuccess
	left := conflictSnapshot("left", conflictMain, conflictDraft("draft", delta))
	right := conflictSnapshot("right", "")
	base := SharedBaseline{FirstRoot: left.Root, SecondRoot: right.Root, Specs: map[string]string{"auth": conflictMain}}
	if report := DetectConflicts([]*Snapshot{left, right}, []SharedBaseline{base}); len(report.Conflicts) != 0 {
		t.Fatalf("unconfirmed absence: %+v", report)
	}
	base.MissingSpecs = map[string]map[string]bool{right.Root: {"auth": true}}
	report := DetectConflicts([]*Snapshot{left, right}, []SharedBaseline{base})
	if len(report.Conflicts) != 1 || !report.Conflicts[0].Sources[1].Deleted || report.Conflicts[0].Sources[1].Before != conflictMain {
		t.Fatalf("expected navigable deletion conflict: %+v", report)
	}
}

func TestInheritedDraftsAndDirectEdits(t *testing.T) {
	delta := "## MODIFIED Requirements\n" + conflictReq + conflictSuccess + conflictFailure
	left := conflictSnapshot("left", conflictMain, conflictDraft("shared", delta))
	right := conflictSnapshot("right", conflictMain, conflictDraft("shared", delta))
	base := SharedBaseline{FirstRoot: left.Root, SecondRoot: right.Root, Specs: map[string]string{"auth": conflictMain},
		Drafts: map[string]map[string]string{"shared": {"auth": delta}}}
	check := func(drafts, conflicts int, message string) {
		t.Helper()
		report := DetectConflicts([]*Snapshot{left, right}, []SharedBaseline{base})
		if len(report.Drafts) != drafts || len(report.Conflicts) != conflicts || conflicts > 0 && !strings.Contains(report.Conflicts[0].Message, message) {
			t.Fatalf("unexpected report: %+v", report)
		}
	}
	check(1, 0, "")
	left.Changes[0] = conflictDraft("shared", strings.ReplaceAll(delta, "session", "token"))
	check(0, 0, "")
	right.Changes[0] = conflictDraft("shared", strings.ReplaceAll(delta, "session", "challenge"))
	check(0, 1, `"Success"`)
	right.Changes = nil
	right.Specs[0].Content = strings.ReplaceAll(conflictMain, "session starts", "challenge starts")
	check(0, 1, `"Success"`)
}
