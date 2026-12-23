package spec

import "strings"

// OutlineEntry identifies a section of a spec by its source line. Rename
// destinations refer to the same entry as their source.
type OutlineEntry struct {
	Kind, Name, Destination, Operation string
	Line, DestinationLine              int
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
