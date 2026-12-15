package spec

import (
	"regexp"
	"strings"
)

// The structural parsers below keep what the count parsers in parse.go throw
// away (names, line numbers, requirement text, scenario counts) so validation
// can point at the offending line. They are deliberately separate from
// ParseDelta/ParseSpec, which must stay in lock-step with the CLI's counts.

var (
	headerRe   = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*$`)
	metadataRe = regexp.MustCompile(`^\*\*[^*]+\*\*:`)
)

type nameAt struct {
	Name string
	Line int
}

type reqInfo struct {
	Name      string
	Line      int
	Text      string
	Scenarios int

	ScenarioNames []string
}

func (r *reqInfo) absorb(line string, textOpen *bool) {
	if headerRe.MatchString(line) {
		*textOpen = false
		r.addScenario(line)
		return
	}
	text := strings.TrimSpace(line)
	if *textOpen && r.Text == "" && text != "" && !metadataRe.MatchString(text) {
		r.Text = text
	}
}

func (r *reqInfo) addScenario(line string) {
	if !scenarioRe.MatchString(line) {
		return
	}
	r.Scenarios++
	r.ScenarioNames = append(r.ScenarioNames, scenarioName(line))
}

func scenarioName(line string) string {
	title := strings.TrimSpace(strings.TrimLeft(line, "#"))
	if len(title) >= len("scenario:") && strings.EqualFold(title[:len("scenario:")], "scenario:") {
		title = strings.TrimSpace(title[len("scenario:"):])
	}
	return title
}

func cleanName(s string) string {
	s = strings.TrimSpace(s)
	if t := strings.TrimRight(s, "#"); t != s && (t == "" || t[len(t)-1] == ' ' || t[len(t)-1] == '\t') {
		s = strings.TrimSpace(t)
	}
	return s
}

func foldName(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

type sectionInfo struct {
	Line    int
	Entries int
}

type renamePairAt struct {
	From, To         string
	FromLine, ToLine int
}

type deltaDoc struct {
	Sections map[string]*sectionInfo
	Added    []reqInfo
	Modified []reqInfo
	Removed  []nameAt
	Renamed  []renamePairAt
	LoneFrom []nameAt
	LoneTo   []nameAt
}

func parseDeltaDoc(src string) deltaDoc {
	d := deltaDoc{Sections: map[string]*sectionInfo{}}
	section := ""
	var cur *reqInfo
	textOpen := false
	var pendingFrom *nameAt

	flushReq := func() {
		if cur == nil {
			return
		}
		switch section {
		case "ADDED":
			d.Added = append(d.Added, *cur)
		case "MODIFIED":
			d.Modified = append(d.Modified, *cur)
		}
		cur = nil
	}
	flushFrom := func() {
		if pendingFrom != nil {
			d.LoneFrom = append(d.LoneFrom, *pendingFrom)
			pendingFrom = nil
		}
	}

	numberedLines(src, func(n int, line string) {
		if m := sectionRe.FindStringSubmatch(line); m != nil {
			flushReq()
			flushFrom()
			section = strings.ToUpper(m[1])
			if d.Sections[section] == nil {
				d.Sections[section] = &sectionInfo{Line: n}
			}
			return
		}
		if strings.HasPrefix(line, "## ") {
			flushReq()
			flushFrom()
			section = ""
			return
		}
		switch section {
		case "ADDED", "MODIFIED":
			if requirementRe.MatchString(line) {
				flushReq()
				if name, ok := extractReqName(line); ok {
					cur = &reqInfo{Name: cleanName(name), Line: n}
					textOpen = true
					d.Sections[section].Entries++
				}
				return
			}
			if cur != nil {
				cur.absorb(line, &textOpen)
			}
		case "REMOVED":
			if requirementRe.MatchString(line) || removedAltRe.MatchString(line) {
				if name, ok := extractAltReqName(line); ok {
					d.Removed = append(d.Removed, nameAt{cleanName(name), n})
					d.Sections[section].Entries++
				}
			}
		case "RENAMED":
			switch {
			case renameFromRe.MatchString(line):
				if name, ok := extractAltReqName(line); ok {
					flushFrom()
					pendingFrom = &nameAt{cleanName(name), n}
					d.Sections[section].Entries++
				}
			case renameToRe.MatchString(line):
				if name, ok := extractAltReqName(line); ok {
					to := cleanName(name)
					if pendingFrom != nil {
						d.Renamed = append(d.Renamed, renamePairAt{
							From: pendingFrom.Name, To: to, FromLine: pendingFrom.Line, ToLine: n,
						})
						pendingFrom = nil
					} else {
						d.LoneTo = append(d.LoneTo, nameAt{to, n})
						d.Sections[section].Entries++
					}
				}
			}
		}
	})
	flushReq()
	flushFrom()
	return d
}

type mainDoc struct {
	PurposeLine      int
	PurposeText      string
	RequirementsLine int
	Reqs             []reqInfo
	Misplaced        []nameAt
	DeltaHeaders     []nameAt
}

func parseMainDoc(src string) mainDoc {
	var d mainDoc
	const (
		none = iota
		inPurpose
		inRequirements
	)
	state := none
	purposeLevel := 0
	var cur *reqInfo
	textOpen := false
	var purpose []string

	flush := func() {
		if cur != nil {
			d.Reqs = append(d.Reqs, *cur)
			cur = nil
		}
	}

	numberedLines(src, func(n int, line string) {
		if sectionRe.MatchString(line) {
			flush()
			state = none
			d.DeltaHeaders = append(d.DeltaHeaders, nameAt{strings.TrimSpace(strings.TrimPrefix(line, "## ")), n})
			return
		}
		if requirementRe.MatchString(line) {
			flush()
			name, ok := extractReqName(line)
			switch {
			case !ok:
			case state != inRequirements:
				d.Misplaced = append(d.Misplaced, nameAt{cleanName(name), n})
			default:
				cur = &reqInfo{Name: cleanName(name), Line: n}
				textOpen = true
			}
			return
		}
		if hm := headerRe.FindStringSubmatch(line); hm != nil {
			level, title := len(hm[1]), hm[2]
			switch {
			case strings.EqualFold(title, "Purpose") && d.PurposeLine == 0:
				flush()
				state, purposeLevel, d.PurposeLine = inPurpose, level, n
			case strings.EqualFold(title, "Requirements") && level == 2:
				flush()
				state = inRequirements
				if d.RequirementsLine == 0 {
					d.RequirementsLine = n
				}
			case state == inRequirements && level >= 3:
				// Scenarios are "####"; any other non-requirement "###" ends the block.
				if cur != nil {
					textOpen = false
					switch {
					case level == 3:
						flush()
					default:
						cur.addScenario(line)
					}
				}
			case state == inPurpose && level > purposeLevel:
			default:
				flush()
				state = none
			}
			return
		}
		text := strings.TrimSpace(line)
		switch state {
		case inPurpose:
			if text != "" {
				purpose = append(purpose, text)
			}
		case inRequirements:
			if cur != nil && textOpen && cur.Text == "" && text != "" && !metadataRe.MatchString(text) {
				cur.Text = text
			}
		}
	})
	flush()
	d.PurposeText = strings.Join(purpose, "\n")
	return d
}
