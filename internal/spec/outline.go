package spec

import "strings"

// OutlineEntry identifies a section of a spec or Markdown document by its
// source line. Rename destinations refer to the same entry as their source.
type OutlineEntry struct {
	Kind, Name, Destination, Operation string
	Line, DestinationLine              int
	TasksDone, TasksTotal              int
}

// ParseOutline extracts navigable entries without changing the count parsers.
// Line numbers are one-based and distinguish repeated names.
func ParseOutline(src string, delta bool) []OutlineEntry {
	var entries []OutlineEntry
	section := ""
	inRequirement := false
	var pending *OutlineEntry
	numberedLines(src, func(n int, line string) {
		if delta {
			if m := sectionRe.FindStringSubmatch(line); m != nil {
				section = strings.ToUpper(m[1])
				entries = append(entries, OutlineEntry{Kind: "group", Name: section, Operation: section, Line: n})
				inRequirement, pending = false, nil
				return
			}
			if strings.HasPrefix(line, "## ") {
				section, inRequirement, pending = "", false, nil
				return
			}
		} else if strings.HasPrefix(line, "## ") {
			section = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			inRequirement = false
			return
		}
		if delta && section == "RENAMED" {
			switch {
			case renameFromRe.MatchString(line):
				if name, ok := extractAltReqName(line); ok {
					pending = &OutlineEntry{Kind: "rename", Name: cleanName(name), Operation: section, Line: n}
				}
			case renameToRe.MatchString(line):
				if name, ok := extractAltReqName(line); ok && pending != nil {
					pending.Destination, pending.DestinationLine = cleanName(name), n
					entries = append(entries, *pending)
					pending = nil
				}
			}
			return
		}
		eligible := (!delta && strings.EqualFold(section, "Requirements")) || (delta && (section == "ADDED" || section == "MODIFIED" || section == "REMOVED"))
		if !eligible {
			return
		}
		if requirementRe.MatchString(line) || (delta && section == "REMOVED" && removedAltRe.MatchString(line)) {
			name, ok := extractAltReqName(line)
			inRequirement = ok
			if ok {
				entries = append(entries, OutlineEntry{Kind: "requirement", Name: cleanName(name), Operation: section, Line: n})
			}
			return
		}
		if strings.HasPrefix(line, "### ") {
			inRequirement = false
			return
		}
		if inRequirement && scenarioRe.MatchString(line) {
			entries = append(entries, OutlineEntry{Kind: "scenario", Name: cleanName(scenarioName(line)), Operation: section, Line: n})
		}
	})
	return entries
}

// ParseMarkdownOutline extracts ## sections and ### subsections outside fenced
// code blocks. When withTasks is true (tasks.md), top-level checkboxes are
// counted with taskRe (matching ParseTasks) and attributed to the active ##
// section.
func ParseMarkdownOutline(src string, withTasks bool) []OutlineEntry {
	const maxLineBytes = 4 * 1024 * 1024
	var entries []OutlineEntry
	activeSection := -1
	fence := ""
	for n := 1; src != ""; n++ {
		var line string
		line, src, _ = strings.Cut(src, "\n")
		if len(line) >= maxLineBytes {
			return entries
		}
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\r"), "\r")
		if withTasks && activeSection >= 0 {
			if m := taskRe.FindStringSubmatch(line); m != nil {
				entries[activeSection].TasksTotal++
				if strings.EqualFold(m[1], "x") {
					entries[activeSection].TasksDone++
				}
			}
		}
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				fence = m[1]
			case m[1][0] == fence[0] && len(m[1]) >= len(fence) && strings.TrimSpace(line[len(m[0]):]) == "":
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		switch {
		case strings.HasPrefix(line, "## "):
			if name := cleanName(strings.TrimPrefix(line, "## ")); name != "" {
				entries = append(entries, OutlineEntry{Kind: "section", Name: name, Line: n})
				activeSection = len(entries) - 1
			} else {
				activeSection = -1
			}
		case strings.HasPrefix(line, "### "):
			if name := cleanName(strings.TrimPrefix(line, "### ")); name != "" {
				entries = append(entries, OutlineEntry{Kind: "subsection", Name: name, Line: n})
			}
		case strings.HasPrefix(line, "# "):
			activeSection = -1
		}
	}
	return entries
}
