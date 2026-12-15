package spec

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Conflict struct {
	Capability, Requirement, Message string
	Sources                          [2]ConflictSource
}

// DraftMatch represents two identical active copies of an inherited draft.
type DraftMatch struct {
	FirstRoot, SecondRoot, Change string
}

type ConflictReport struct {
	Conflicts []Conflict
	Drafts    []DraftMatch
}

// SharedBaseline describes the common ancestry of two readable checkouts.
// MissingSpecs lists independently confirmed absences, by checkout and spec.
type SharedBaseline struct {
	FirstRoot, SecondRoot string
	Specs                 map[string]string
	Drafts                map[string]map[string]string // change ID -> capability -> delta content
	MissingSpecs          map[string]map[string]bool
}

func DetectConflicts(snapshots []*Snapshot, baselines []SharedBaseline) ConflictReport {
	var report ConflictReport
	operations := make([][]conflictOperation, len(snapshots))
	for i, snap := range snapshots {
		operations[i] = snapshotOperations(snap)
		report.compare(operations[i], operations[i], true, nil)
	}
	for i, left := range snapshots {
		for j := i + 1; j < len(snapshots); j++ {
			right := snapshots[j]
			baseline := baselineFor(baselines, left.Root, right.Root)
			if baseline == nil {
				report.compare(operations[i], operations[j], false, nil)
				continue
			}
			report.compareWithBaseline(left, right, operations[i], operations[j], *baseline)
		}
	}
	slices.SortStableFunc(report.Conflicts, func(a, b Conflict) int {
		return cmp.Or(cmp.Compare(a.Capability, b.Capability), cmp.Compare(a.Requirement, b.Requirement), cmp.Compare(a.Message, b.Message))
	})
	return report
}

func baselineFor(baselines []SharedBaseline, left, right string) *SharedBaseline {
	for i, baseline := range baselines {
		if left == baseline.FirstRoot && right == baseline.SecondRoot || left == baseline.SecondRoot && right == baseline.FirstRoot {
			return &baselines[i]
		}
	}
	return nil
}

type conflictTarget struct{ capability, requirement string }

type conflictKey struct {
	capability, requirement, leftRoot, leftChange, rightRoot, rightChange string
}

func (r *ConflictReport) compare(left, right []conflictOperation, sameCheckout bool, inherited map[string]map[string][]conflictOperation) {
	byTarget := make(map[conflictTarget][]int)
	byCapability := make(map[string][]int)
	for i, o := range right {
		capability := o.source.Capability
		byCapability[capability] = append(byCapability[capability], i)
		byTarget[conflictTarget{capability, o.name}] = append(byTarget[conflictTarget{capability, o.name}], i)
		if o.renamed != "" && o.renamed != o.name {
			key := conflictTarget{capability, o.renamed}
			byTarget[key] = append(byTarget[key], i)
		}
	}
	seen := make(map[conflictKey]bool)
	for i, a := range left {
		candidates := candidateOperations(a, byTarget, byCapability)
		for _, j := range candidates {
			b := right[j]
			if sameCheckout && (i >= j || a.source.Change == b.source.Change) {
				continue
			}
			if c, ok := comparePair(a, b, inherited); ok {
				key := conflictKey{c.Capability, c.Requirement, a.source.Root, a.source.Change, b.source.Root, b.source.Change}
				if !seen[key] {
					seen[key] = true
					r.Conflicts = append(r.Conflicts, c)
				}
			}
		}
	}
}

func candidateOperations(a conflictOperation, byTarget map[conflictTarget][]int, byCapability map[string][]int) []int {
	capability := a.source.Capability
	if a.action == removeSpec {
		return byCapability[capability]
	}
	candidates := slices.Clone(byTarget[conflictTarget{capability, a.name}])
	if a.renamed != "" && a.renamed != a.name {
		candidates = append(candidates, byTarget[conflictTarget{capability, a.renamed}]...)
	}
	if a.name != "" {
		candidates = append(candidates, byTarget[conflictTarget{capability, ""}]...)
	}
	slices.Sort(candidates)
	return slices.Compact(candidates)
}

func comparePair(a, b conflictOperation, inherited map[string]map[string][]conflictOperation) (Conflict, bool) {
	if a.source.Change != "" && a.source.Change == b.source.Change {
		draft, shared := inherited[a.source.Change]
		if shared && draft == nil {
			return Conflict{}, false
		}
		base := draft[a.source.Capability]
		if slices.ContainsFunc(base, a.sameResult) || slices.ContainsFunc(base, b.sameResult) {
			return Conflict{}, false
		}
		for _, o := range base {
			if o.after != nil && a.name == o.name && b.name == o.name {
				a.before, b.before = o.after, o.after
				break
			}
		}
	}
	c := Conflict{Capability: a.source.Capability, Requirement: a.name, Sources: [2]ConflictSource{describeOperation(a), describeOperation(b)}}
	switch {
	case a.action == removeSpec || b.action == removeSpec:
		c.Requirement = ""
		c.Message = "A worktree deletes this spec while another changes it."
		return c, a.action != b.action
	case a.renamed != "" && (a.renamed == b.name || a.renamed == b.renamed):
		c.Requirement = a.renamed
		c.Message = "Both operations target the same requirement name."
	case b.renamed != "" && b.renamed == a.name:
		c.Message = "Both operations target the same requirement name."
	case a.name != b.name:
		return Conflict{}, false
	case a.action == modifyRequirement && b.action == modifyRequirement:
		return compareModifications(c, a, b)
	case a.action == editSpec || b.action == editSpec:
		c.Message = "Both worktrees edit the spec outside its requirement blocks."
		return c, a.action == b.action && !a.sameResult(b)
	case a.action == removeRequirement && b.action == removeRequirement:
		return Conflict{}, false
	case a.action == addRequirement && b.action == addRequirement && a.source.Change == "" && b.source.Change == "" && a.sameResult(b):
		return Conflict{}, false
	default:
		c.Message = "Both operations affect the same requirement."
	}
	return c, true
}

func describeOperation(o conflictOperation) ConflictSource {
	s := o.source
	s.Action = string(o.action)
	if o.renamed != "" {
		s.Action += fmt.Sprintf(" %q to %q", o.name, o.renamed)
	}
	return s
}

func compareModifications(c Conflict, a, b conflictOperation) (Conflict, bool) {
	if equivalentRequirement(a.after, b.after) {
		return Conflict{}, false
	}
	if names := overlappingScenarios(a, b); len(names) > 0 {
		quoted := make([]string, len(names))
		for i, name := range names {
			quoted[i] = fmt.Sprintf("%q", name)
		}
		c.Message = "Overlapping scenario changes in " + strings.Join(quoted, ", ") + "."
		c.Sources[0] = describeScenario(a, names[0])
		c.Sources[1] = describeScenario(b, names[0])
		return c, true
	}
	if a.source.Change != "" || b.source.Change != "" {
		c.Message = "A full requirement replacement can overwrite the other edit."
		return c, true
	}
	c.Message = "Both worktrees edit the requirement text."
	return c, a.before != nil && b.before != nil && a.before.body != a.after.body && b.before.body != b.after.body && a.after.body != b.after.body
}

func overlappingScenarios(a, b conflictOperation) []string {
	if a.before == nil || b.before == nil {
		return nil
	}
	var names []string
	seen := make(map[string]bool)
	for _, scenarios := range []map[string]scenarioContent{a.before.scenarios, a.after.scenarios} {
		for name := range scenarios {
			if !seen[name] && scenarioChanged(a, name) && scenarioChanged(b, name) && !sameScenario(a.after, b.after, name) {
				names = append(names, name)
				seen[name] = true
			}
		}
	}
	slices.Sort(names)
	return names
}

func scenarioChanged(op conflictOperation, name string) bool {
	return !sameScenario(op.before, op.after, name)
}

func sameScenario(a, b *requirementContent, name string) bool {
	left, leftOK := a.scenarios[name]
	right, rightOK := b.scenarios[name]
	return leftOK == rightOK && left.body == right.body
}

func describeScenario(op conflictOperation, name string) ConflictSource {
	source := op.source
	scenario, present := op.after.scenarios[name]
	_, existed := op.before.scenarios[name]
	switch {
	case !present:
		source.Action = fmt.Sprintf("Drops scenario %q", name)
	case !existed:
		source.Action = fmt.Sprintf("Adds scenario %q", name)
		source.Line = scenario.line
	default:
		source.Action = fmt.Sprintf("Edits scenario %q", name)
		source.Line = scenario.line
	}
	return source
}
