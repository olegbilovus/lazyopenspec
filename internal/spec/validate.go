package spec

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

type Level int

const (
	LevelError Level = iota
	LevelWarning
)

func (l Level) String() string {
	if l == LevelError {
		return "error"
	}
	return "warning"
}

type SubjectKind int

const (
	SubjectChange SubjectKind = iota
	SubjectSpec
)

type Problem struct {
	Level   Level
	Subject SubjectKind
	ID      string
	File    string
	Line    int
	Message string
}

func (p Problem) Location() string {
	if p.Line > 0 {
		return fmt.Sprintf("%s:%d", p.File, p.Line)
	}
	return p.File
}

const minPurposeLen = 50

var (
	shallRe            = regexp.MustCompile(`\b(SHALL|MUST)\b`)
	purposePlaceholder = regexp.MustCompile(`(?i)^(tbd|todo)\b|update purpose after archive`)
)

var deltaOrder = []string{"ADDED", "MODIFIED", "REMOVED", "RENAMED"}

func Validate(s *Snapshot) []Problem {
	return validateSnapshot(s, nil)
}

func validateSnapshot(s, previous *Snapshot) []Problem {
	oldSpecs := make(map[string]string)
	oldChanges := make(map[string][]Artifact)
	oldProblems := make(map[SubjectKind]map[string][]Problem)
	if previous != nil {
		for _, sp := range previous.Specs {
			oldSpecs[sp.ID] = sp.Content
		}
		for _, c := range previous.Changes {
			oldChanges[c.ID] = c.Artifacts
		}
		for _, p := range previous.Problems {
			if oldProblems[p.Subject] == nil {
				oldProblems[p.Subject] = make(map[string][]Problem)
			}
			oldProblems[p.Subject][p.ID] = append(oldProblems[p.Subject][p.ID], p)
		}
	}
	var out []Problem
	changedSpecs := make(map[string]bool)
	for _, sp := range s.Specs {
		old, ok := oldSpecs[sp.ID]
		delete(oldSpecs, sp.ID)
		if ok && old == sp.Content {
			out = append(out, oldProblems[SubjectSpec][sp.ID]...)
		} else {
			changedSpecs[sp.ID] = true
			out = append(out, validateSpec(sp)...)
		}
	}
	for id := range oldSpecs {
		changedSpecs[id] = true
	}
	for _, c := range s.Changes {
		old, ok := oldChanges[c.ID]
		if ok && slices.Equal(old, c.Artifacts) && !slices.ContainsFunc(c.Artifacts, func(a Artifact) bool {
			return a.Kind == KindDelta && changedSpecs[a.Capability()]
		}) {
			out = append(out, oldProblems[SubjectChange][c.ID]...)
		} else {
			out = append(out, validateChange(s, c)...)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		switch {
		case a.Subject != b.Subject:
			return a.Subject < b.Subject
		case a.ID != b.ID:
			return a.ID < b.ID
		case a.Level != b.Level:
			return a.Level < b.Level
		case a.File != b.File:
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	return out
}

type reporter struct {
	kind SubjectKind
	id   string
	out  []Problem
}

func (r *reporter) add(level Level, file string, line int, format string, args ...any) {
	r.out = append(r.out, Problem{
		Level: level, Subject: r.kind, ID: r.id, File: file, Line: line,
		Message: fmt.Sprintf(format, args...),
	})
}

func validateChange(s *Snapshot, c Change) []Problem {
	r := &reporter{kind: SubjectChange, id: c.ID}
	for _, a := range c.Artifacts {
		if a.Kind == KindOther {
			continue
		}
		if strings.TrimSpace(a.Content) == "" {
			r.add(LevelWarning, a.Rel, 0, "file is empty")
			continue
		}
		if a.Kind == KindDelta {
			validateDelta(s, r, a)
		}
	}
	return r.out
}

func validateDelta(s *Snapshot, r *reporter, a Artifact) {
	file := a.Rel
	d := parseDeltaDoc(a.Content)
	if len(d.Sections) == 0 {
		r.add(LevelError, file, 0, "no delta operations found (expected ## ADDED, MODIFIED, REMOVED or RENAMED Requirements)")
		return
	}
	for _, op := range deltaOrder {
		if sec := d.Sections[op]; sec != nil && sec.Entries == 0 {
			r.add(LevelError, file, sec.Line, "%s section has no requirements", op)
		}
	}

	for _, set := range []struct {
		op   string
		reqs []reqInfo
	}{{"ADDED", d.Added}, {"MODIFIED", d.Modified}} {
		for _, q := range set.reqs {
			checkRequirementText(r, file, q)
			if q.Scenarios == 0 {
				r.add(LevelError, file, q.Line, "requirement %q must have at least one scenario (#### Scenario:)", q.Name)
			}
		}
	}

	conflicted := deltaConflicts(r, file, d)

	// Compare against the main spec the way `openspec archive` applies it:
	// renames, then removals, then modifications, then additions.
	main, found := s.FindSpec(a.Capability())
	if !found {
		reportNewCapability(r, file, d)
		return
	}
	checkAgainstMain(r, file, main, d, conflicted)
}

func deltaConflicts(r *reporter, file string, d deltaDoc) map[string]bool {
	flagged := map[string]bool{}
	type use struct {
		op   string
		line int
	}
	uses := map[string][]use{}
	seenIn := map[string]map[string]int{}

	note := func(op, name string, line int) {
		if seenIn[op] == nil {
			seenIn[op] = map[string]int{}
		}
		if first, dup := seenIn[op][name]; dup {
			r.add(LevelError, file, line, "duplicate requirement %q in %s (first at line %d)", name, op, first)
			flagged[name] = true
			return
		}
		seenIn[op][name] = line
		uses[name] = append(uses[name], use{op, line})
	}
	for _, q := range d.Added {
		note("ADDED", q.Name, q.Line)
	}
	for _, q := range d.Modified {
		note("MODIFIED", q.Name, q.Line)
	}
	for _, q := range d.Removed {
		note("REMOVED", q.Name, q.Line)
	}
	for _, q := range d.Renamed {
		note("RENAMED FROM", q.From, q.FromLine)
	}

	names := make([]string, 0, len(uses))
	for n := range uses {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		us := uses[n]
		if len(us) < 2 {
			continue
		}
		last := us[len(us)-1]
		for _, u := range us {
			if u.line > last.line {
				last = u
			}
		}
		var ops []string
		for _, u := range us {
			ops = append(ops, u.op)
		}
		if len(ops) == 2 && slices.Contains(ops, "MODIFIED") && slices.Contains(ops, "RENAMED FROM") {
			// Reported below with a more specific message.
			flagged[n] = true
			continue
		}
		r.add(LevelError, file, last.line, "requirement %q appears in more than one section (%s)", n, strings.Join(ops, ", "))
		flagged[n] = true
	}

	added := map[string]bool{}
	for _, q := range d.Added {
		added[q.Name] = true
	}
	renamedFrom := map[string]string{}
	for _, p := range d.Renamed {
		renamedFrom[p.From] = p.To
		if added[p.To] {
			r.add(LevelError, file, p.ToLine, "RENAMED TO %q collides with an ADDED requirement", p.To)
			flagged[p.To] = true
		}
	}
	for _, q := range d.Modified {
		if to, ok := renamedFrom[q.Name]; ok {
			r.add(LevelError, file, q.Line, "MODIFIED must use the new name %q of the rename, not %q", to, q.Name)
			flagged[q.Name] = true
		}
	}
	for _, p := range d.LoneFrom {
		r.add(LevelError, file, p.Line, "RENAMED FROM %q has no matching TO", p.Name)
	}
	for _, p := range d.LoneTo {
		r.add(LevelError, file, p.Line, "RENAMED TO %q has no matching FROM", p.Name)
	}
	return flagged
}

func checkRequirementText(r *reporter, file string, q reqInfo) {
	switch {
	case q.Text == "":
		r.add(LevelError, file, q.Line, "requirement %q has no text", q.Name)
	case !shallRe.MatchString(q.Text):
		r.add(LevelWarning, file, q.Line, "requirement %q should contain SHALL or MUST in its first line", q.Name)
	}
}

// reportNewCapability flags operations that need an existing main spec. The
// CLI lets REMOVED through (there is nothing to remove), so it is not flagged.
func reportNewCapability(r *reporter, file string, d deltaDoc) {
	const msg = "%s %q needs an existing main spec; only ADDED is allowed for a new capability"
	for _, q := range d.Modified {
		r.add(LevelError, file, q.Line, msg, "MODIFIED", q.Name)
	}
	for _, p := range d.Renamed {
		r.add(LevelError, file, p.FromLine, msg, "RENAMED", p.From)
	}
}

func checkAgainstMain(r *reporter, file string, main Spec, d deltaDoc, conflicted map[string]bool) {
	have := map[string]bool{}
	folded := map[string]string{}
	scenarios := map[string][]string{}
	for _, q := range parseMainDoc(main.Content).Reqs {
		have[q.Name] = true
		folded[foldName(q.Name)] = q.Name
		scenarios[q.Name] = q.ScenarioNames
	}
	missing := func(op, name string, line int) {
		msg := fmt.Sprintf("%s requirement %q was not found in main spec %s", op, name, main.ID)
		if near, ok := folded[foldName(name)]; ok && near != name {
			msg += fmt.Sprintf(" (did you mean %q? names must match exactly)", near)
		}
		r.add(LevelError, file, line, "%s", msg)
	}

	for _, p := range d.Renamed {
		if !have[p.From] {
			missing("RENAMED", p.From, p.FromLine)
		}
		scenarios[p.To] = scenarios[p.From]
		delete(have, p.From)
		if have[p.To] {
			r.add(LevelError, file, p.ToLine, "RENAMED TO %q already exists in main spec %s", p.To, main.ID)
		}
		have[p.To] = true
	}
	for _, q := range d.Removed {
		// Removing something that is not there is harmless, so only a header
		// that differs by case or spacing (which archive refuses) is reported.
		if !have[q.Name] {
			if near, ok := folded[foldName(q.Name)]; ok && near != q.Name {
				missing("REMOVED", q.Name, q.Line)
			}
		}
		delete(have, q.Name)
	}
	for _, q := range d.Modified {
		if conflicted[q.Name] {
			continue
		}
		if !have[q.Name] {
			missing("MODIFIED", q.Name, q.Line)
			continue
		}
		// A MODIFIED block replaces the whole requirement, so archive refuses
		// to silently drop scenarios the main spec still has.
		if omitted := omittedScenarios(scenarios[q.Name], q.ScenarioNames); len(omitted) > 0 {
			r.add(LevelError, file, q.Line, "MODIFIED requirement %q omits scenario(s) the main spec still has: %s", q.Name, strings.Join(omitted, ", "))
		}
	}
	for _, q := range d.Added {
		if have[q.Name] && !conflicted[q.Name] {
			r.add(LevelError, file, q.Line, "ADDED requirement %q already exists in main spec %s; use MODIFIED to change it", q.Name, main.ID)
		}
		have[q.Name] = true
	}
}

func omittedScenarios(current, next []string) []string {
	kept := map[string]bool{}
	for _, n := range next {
		kept[foldName(n)] = true
	}
	var out []string
	for _, n := range current {
		if !kept[foldName(n)] {
			out = append(out, fmt.Sprintf("%q", n))
		}
	}
	return out
}

func validateSpec(sp Spec) []Problem {
	r := &reporter{kind: SubjectSpec, id: sp.ID}
	const file = "spec.md"
	if strings.TrimSpace(sp.Content) == "" {
		r.add(LevelWarning, file, 0, "file is empty")
		return r.out
	}
	d := parseMainDoc(sp.Content)

	for _, h := range d.DeltaHeaders {
		r.add(LevelError, file, h.Line, "%q belongs in a change's delta spec, not in a main spec", h.Name)
	}
	for _, m := range d.Misplaced {
		r.add(LevelError, file, m.Line, "requirement %q is outside the ## Requirements section", m.Name)
	}

	switch {
	case d.PurposeLine == 0:
		r.add(LevelError, file, 0, "missing ## Purpose section")
	case d.PurposeText == "":
		r.add(LevelError, file, d.PurposeLine, "Purpose section is empty")
	case purposePlaceholder.MatchString(d.PurposeText):
		r.add(LevelWarning, file, d.PurposeLine, "Purpose is still a placeholder; describe what this capability is for")
	default:
		if n := utf8.RuneCountInString(d.PurposeText); n < minPurposeLen {
			r.add(LevelWarning, file, d.PurposeLine, "Purpose is too brief (%d characters; at least %d expected)", n, minPurposeLen)
		}
	}

	switch {
	case d.RequirementsLine == 0:
		r.add(LevelError, file, 0, "missing ## Requirements section")
	case len(d.Reqs) == 0:
		r.add(LevelError, file, d.RequirementsLine, "spec must have at least one requirement")
	}
	for _, q := range d.Reqs {
		checkRequirementText(r, file, q)
		if q.Scenarios == 0 {
			r.add(LevelError, file, q.Line, "requirement %q must have at least one scenario (#### Scenario:)", q.Name)
		}
	}
	return r.out
}
