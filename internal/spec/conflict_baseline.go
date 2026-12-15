package spec

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

func (r *ConflictReport) compareWithBaseline(left, right *Snapshot, a, b []conflictOperation, base SharedBaseline) {
	inherited := make(map[string]map[string][]conflictOperation)
	for _, change := range left.Changes {
		caps, known := base.Drafts[change.ID]
		if !known {
			continue
		}
		i := slices.IndexFunc(right.Changes, func(other Change) bool { return other.ID == change.ID })
		if i < 0 {
			continue
		}
		if sameDraft(change, right.Changes[i]) {
			inherited[change.ID] = nil
			r.Drafts = append(r.Drafts, DraftMatch{FirstRoot: left.Root, SecondRoot: right.Root, Change: change.ID})
			continue
		}
		parsed := make(map[string][]conflictOperation, len(caps))
		for capability, delta := range caps {
			parsed[capability] = deltaOperationsFor(ConflictSource{}, delta, nil)
		}
		inherited[change.ID] = parsed
	}
	leftOps := append(slices.Clone(a), directSpecOperations(left, base)...)
	rightOps := append(slices.Clone(b), directSpecOperations(right, base)...)
	r.compare(leftOps, rightOps, false, inherited)
}

func sameDraft(a, b Change) bool {
	return a.Schema == b.Schema && slices.EqualFunc(a.Artifacts, b.Artifacts, func(a, b Artifact) bool {
		return a.Rel == b.Rel && strings.ReplaceAll(a.Content, "\r\n", "\n") == strings.ReplaceAll(b.Content, "\r\n", "\n")
	})
}

func directSpecOperations(snap *Snapshot, base SharedBaseline) []conflictOperation {
	var result []conflictOperation
	for _, sp := range snap.Specs {
		if previous := base.Specs[sp.ID]; previous != sp.Content {
			source := ConflictSource{Root: snap.Root, File: sp.Path, Capability: sp.ID}
			result = append(result, directSpecEdits(source, previous, sp.Content)...)
		}
	}
	for _, capability := range slices.Sorted(maps.Keys(base.MissingSpecs[snap.Root])) {
		previous, tracked := base.Specs[capability]
		if tracked && base.MissingSpecs[snap.Root][capability] {
			path := filepath.Join(snap.Dir, "specs", filepath.FromSlash(capability), "spec.md")
			result = append(result, conflictOperation{action: removeSpec, source: ConflictSource{
				Root: snap.Root, Capability: capability, File: path, Before: previous, Deleted: true,
			}})
		}
	}
	return result
}

func directSpecEdits(source ConflictSource, previous, current string) []conflictOperation {
	preOld, old, postOld, _ := parseMainSpec(previous)
	preNew, new, postNew, _ := parseMainSpec(current)
	before, after := requirementContents(old), requirementContents(new)
	var ops []conflictOperation
	for _, name := range slices.Sorted(maps.Keys(after)) {
		a, b := before[name], after[name]
		if equivalentRequirement(a, b) {
			continue
		}
		loc := source
		loc.Line = b.line
		action := modifyRequirement
		if a == nil {
			action = addRequirement
		}
		ops = append(ops, conflictOperation{source: loc, action: action, name: name, before: a, after: b})
	}
	for _, name := range slices.Sorted(maps.Keys(before)) {
		if after[name] == nil {
			ops = append(ops, conflictOperation{source: source, action: removeRequirement, name: name, before: before[name]})
		}
	}
	beforeText, afterText := outsideRequirements(preOld, postOld), outsideRequirements(preNew, postNew)
	if beforeText != afterText {
		ops = append(ops, conflictOperation{source: source, action: editSpec, after: &requirementContent{body: afterText}})
	}
	return ops
}

func outsideRequirements(preamble, postamble []string) string {
	return strings.TrimSpace(strings.Join(preamble, "\n")) + "\x00" + strings.TrimSpace(strings.Join(postamble, "\n"))
}
