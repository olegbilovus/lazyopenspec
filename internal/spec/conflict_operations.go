package spec

import (
	"maps"
	"strings"
)

type conflictAction string

const (
	addRequirement    conflictAction = "Adds requirement"
	modifyRequirement conflictAction = "Edits requirement"
	removeRequirement conflictAction = "Removes requirement"
	renameRequirement conflictAction = "Renames requirement"
	removeSpec        conflictAction = "Deletes spec"
	editSpec          conflictAction = "Edits spec"
)

// ConflictSource points to an artifact in its original checkout.
type ConflictSource struct {
	Root, Change, Capability string
	File, Action             string
	Line                     int
	Deleted                  bool
	Before                   string // shared baseline for a deletion diff
}

type scenarioContent struct {
	body string
	line int
}

type requirementContent struct {
	body      string
	line      int
	scenarios map[string]scenarioContent
}

func splitRequirement(block reqBlock) *requirementContent {
	result := &requirementContent{line: block.line, scenarios: make(map[string]scenarioContent)}
	start, title, fence := 1, "", ""
	flush := func(end int) {
		body := strings.Trim(strings.Join(block.lines[start:end], "\n"), "\n")
		if title == "" {
			result.body = body
		} else {
			result.scenarios[title] = scenarioContent{body, block.line + start - 1}
		}
	}
	for i := 1; i < len(block.lines); i++ {
		line := block.lines[i]
		next, isFence := advanceFence(fence, line)
		if fence == "" && !isFence && scenarioRe.MatchString(line) {
			flush(i)
			start, title = i+1, scenarioName(line)
		}
		fence = next
	}
	flush(len(block.lines))
	return result
}

func requirementContents(blocks []reqBlock) map[string]*requirementContent {
	contents := make(map[string]*requirementContent, len(blocks))
	for _, block := range blocks {
		if name := cleanName(block.name); name != "" {
			contents[name] = splitRequirement(block)
		}
	}
	return contents
}

func equivalentRequirement(a, b *requirementContent) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.body == b.body && maps.EqualFunc(a.scenarios, b.scenarios, func(a, b scenarioContent) bool {
		return a.body == b.body
	})
}

type conflictOperation struct {
	source        ConflictSource
	action        conflictAction
	name, renamed string
	before, after *requirementContent
}

func (o conflictOperation) sameResult(other conflictOperation) bool {
	return o.action == other.action && o.name == other.name && o.renamed == other.renamed && equivalentRequirement(o.after, other.after)
}

func deltaOperationsFor(source ConflictSource, delta string, main map[string]*requirementContent) []conflictOperation {
	doc := parseDeltaDoc(delta)
	blocks := parseDeltaOps(delta)
	var result []conflictOperation
	for _, set := range []struct {
		action conflictAction
		blocks []reqBlock
	}{{addRequirement, blocks.added}, {modifyRequirement, blocks.modified}} {
		for _, block := range set.blocks {
			content := splitRequirement(block)
			if name := cleanName(block.name); name != "" && strings.TrimSpace(content.body) != "" {
				loc := source
				loc.Line = block.line
				result = append(result, conflictOperation{source: loc, action: set.action,
					name: name, before: main[name], after: content})
			}
		}
	}
	for _, removed := range doc.Removed {
		loc := source
		loc.Line = removed.Line
		result = append(result, conflictOperation{source: loc, action: removeRequirement, name: removed.Name, before: main[removed.Name]})
	}
	for _, rename := range doc.Renamed {
		loc := source
		loc.Line = rename.FromLine
		result = append(result, conflictOperation{source: loc, action: renameRequirement, name: rename.From, renamed: rename.To, before: main[rename.From]})
	}
	return result
}

func snapshotOperations(snapshot *Snapshot) []conflictOperation {
	main := make(map[string]map[string]*requirementContent, len(snapshot.Specs))
	var result []conflictOperation
	for _, change := range snapshot.Changes {
		for _, artifact := range change.Artifacts {
			if artifact.Kind != KindDelta {
				continue
			}
			capability := artifact.Capability()
			if _, ok := main[capability]; !ok {
				sp, _ := snapshot.FindSpec(capability)
				_, blocks, _, _ := parseMainSpec(sp.Content)
				main[capability] = requirementContents(blocks)
			}
			source := ConflictSource{Root: snapshot.Root, Change: change.ID, Capability: capability, File: artifact.Path}
			result = append(result, deltaOperationsFor(source, artifact.Content, main[capability])...)
		}
	}
	return result
}
