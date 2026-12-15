package spec

import (
	"slices"
	"strings"
)

type reqBlock struct {
	name          string
	key           string
	line          int
	lines         []string // body lines starting with "### Requirement: ...", trimmed of trailing blanks
	trailingBlank int      // original blank lines following this block in mainSpec
}

type renamePair struct {
	fromKey string
	toName  string
	toKey   string
}

type deltaOps struct {
	added    []reqBlock
	modified []reqBlock
	removed  []string
	renamed  []renamePair
}

func (d deltaOps) empty() bool {
	return len(d.added) == 0 && len(d.modified) == 0 && len(d.removed) == 0 && len(d.renamed) == 0
}

// ApplyDelta applies the delta operations (RENAMED, REMOVED, MODIFIED, ADDED)
// from deltaSpec onto mainSpec in memory and returns the projected main spec.
// Untouched sections and requirements from mainSpec are preserved verbatim so
// diffing mainSpec against the projected result only highlights actual changes.
// It returns ("", false) when deltaSpec contains no recognizable delta operations.
func ApplyDelta(mainSpec, deltaSpec string) (string, bool) {
	ops := parseDeltaOps(deltaSpec)
	if ops.empty() {
		return "", false
	}

	preamble, blocks, postamble, hasReqHeader := parseMainSpec(mainSpec)

	// 1. RENAMED
	for _, r := range ops.renamed {
		for i := range blocks {
			if blocks[i].key == r.fromKey {
				blocks[i].name = r.toName
				blocks[i].key = r.toKey
				if len(blocks[i].lines) > 0 {
					blocks[i].lines[0] = "### Requirement: " + r.toName
				}
				break
			}
		}
	}

	// 2. REMOVED
	for _, remKey := range ops.removed {
		blocks = slices.DeleteFunc(blocks, func(b reqBlock) bool { return b.key == remKey })
	}

	// 3. MODIFIED
	for _, mod := range ops.modified {
		if idx := slices.IndexFunc(blocks, func(b reqBlock) bool { return b.key == mod.key }); idx >= 0 {
			mod.trailingBlank = blocks[idx].trailingBlank
			blocks[idx] = mod
		} else {
			blocks = append(blocks, mod)
		}
	}

	// 4. ADDED
	for _, add := range ops.added {
		if idx := slices.IndexFunc(blocks, func(b reqBlock) bool { return b.key == add.key }); idx >= 0 {
			add.trailingBlank = blocks[idx].trailingBlank
			blocks[idx] = add
		} else {
			if len(blocks) > 0 && blocks[len(blocks)-1].trailingBlank == 0 {
				blocks[len(blocks)-1].trailingBlank = 1
			}
			blocks = append(blocks, add)
		}
	}

	var out []string
	out = append(out, preamble...)
	if !hasReqHeader && len(blocks) > 0 {
		if len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
		out = append(out, "## Requirements", "")
	}
	for i, b := range blocks {
		out = append(out, b.lines...)
		blanks := b.trailingBlank
		if i == len(blocks)-1 && len(postamble) > 0 && blanks == 0 {
			blanks = 1
		}
		for range blanks {
			out = append(out, "")
		}
	}
	out = append(out, postamble...)

	res := strings.Join(out, "\n")
	if strings.HasSuffix(strings.ReplaceAll(mainSpec, "\r\n", "\n"), "\n") && !strings.HasSuffix(res, "\n") {
		res += "\n"
	}
	return res, true
}

func normLines(src string) []string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.TrimSuffix(src, "\n")
	if src == "" {
		return nil
	}
	return strings.Split(src, "\n")
}

func advanceFence(fence, line string) (nextFence string, isFenceLine bool) {
	m := fenceRe.FindStringSubmatch(line)
	if m == nil {
		return fence, false
	}
	switch {
	case fence == "":
		return m[1], true
	case m[1][0] == fence[0] && len(m[1]) >= len(fence) && strings.TrimSpace(line[len(m[0]):]) == "":
		return "", true
	default:
		return fence, false
	}
}

func extractReqName(line string) (string, bool) {
	loc := requirementRe.FindStringIndex(line)
	if loc == nil {
		return "", false
	}
	name := strings.TrimSpace(line[loc[1]:])
	name = strings.TrimSuffix(name, "`")
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	return name, true
}

func extractAltReqName(line string) (string, bool) {
	if idx := strings.Index(strings.ToLower(line), "requirement:"); idx >= 0 {
		name := strings.TrimSpace(line[idx+len("requirement:"):])
		name = strings.Trim(name, "` ")
		if name != "" {
			return name, true
		}
	}
	return "", false
}

func normReqKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func finishBlock(b *reqBlock) reqBlock {
	end := len(b.lines)
	for end > 0 && strings.TrimSpace(b.lines[end-1]) == "" {
		end--
	}
	b.trailingBlank = len(b.lines) - end
	b.lines = b.lines[:end]
	return *b
}

func parseMainSpec(src string) (preamble []string, blocks []reqBlock, postamble []string, hasReqHeader bool) {
	raw := normLines(src)
	fence := ""
	state := 0 // 0=preamble, 1=in Requirements, 2=postamble
	var cur *reqBlock

	for i, line := range raw {
		nextFence, isFence := advanceFence(fence, line)
		outside := fence == "" && !isFence
		fence = nextFence

		switch state {
		case 0:
			preamble = append(preamble, line)
			if outside && strings.HasPrefix(line, "## ") && strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(line, "## ")), "Requirements") {
				hasReqHeader = true
				state = 1
			}
		case 1:
			if outside && strings.HasPrefix(line, "## ") {
				if cur != nil {
					blocks = append(blocks, finishBlock(cur))
					cur = nil
				}
				state = 2
				postamble = append(postamble, line)
				continue
			}
			if outside && requirementRe.MatchString(line) {
				if cur != nil {
					blocks = append(blocks, finishBlock(cur))
				}
				name, _ := extractReqName(line)
				cur = &reqBlock{name: name, key: normReqKey(name), line: i + 1, lines: []string{line}}
				continue
			}
			if cur != nil {
				cur.lines = append(cur.lines, line)
			} else {
				// Blank lines or intro lines between "## Requirements" and first requirement.
				preamble = append(preamble, line)
			}
		case 2:
			postamble = append(postamble, line)
		}
	}
	if cur != nil {
		blocks = append(blocks, finishBlock(cur))
	}
	return preamble, blocks, postamble, hasReqHeader
}

func parseDeltaOps(src string) deltaOps {
	var ops deltaOps
	raw := normLines(src)
	fence := ""
	section := ""
	var cur *reqBlock
	pendingFrom := ""

	flushCur := func() {
		if cur == nil {
			return
		}
		b := finishBlock(cur)
		b.trailingBlank = 0
		switch section {
		case "ADDED":
			ops.added = append(ops.added, b)
		case "MODIFIED":
			ops.modified = append(ops.modified, b)
		}
		cur = nil
	}

	for i, line := range raw {
		nextFence, isFence := advanceFence(fence, line)
		outside := fence == "" && !isFence
		fence = nextFence

		if outside {
			if m := sectionRe.FindStringSubmatch(line); m != nil {
				flushCur()
				section = strings.ToUpper(m[1])
				pendingFrom = ""
				continue
			}
			if strings.HasPrefix(line, "## ") {
				flushCur()
				section = ""
				pendingFrom = ""
				continue
			}
		}

		switch section {
		case "ADDED", "MODIFIED":
			if outside && requirementRe.MatchString(line) {
				flushCur()
				name, _ := extractReqName(line)
				cur = &reqBlock{name: name, key: normReqKey(name), line: i + 1, lines: []string{line}}
				continue
			}
			if cur != nil {
				cur.lines = append(cur.lines, line)
			}
		case "REMOVED":
			if outside && (requirementRe.MatchString(line) || removedAltRe.MatchString(line)) {
				if name, ok := extractAltReqName(line); ok {
					ops.removed = append(ops.removed, normReqKey(name))
				}
			}
		case "RENAMED":
			if outside {
				switch {
				case renameFromRe.MatchString(line):
					if name, ok := extractAltReqName(line); ok {
						pendingFrom = normReqKey(name)
					}
				case renameToRe.MatchString(line) && pendingFrom != "":
					if name, ok := extractAltReqName(line); ok {
						ops.renamed = append(ops.renamed, renamePair{
							fromKey: pendingFrom,
							toName:  name,
							toKey:   normReqKey(name),
						})
						pendingFrom = ""
					}
				}
			}
		}
	}
	flushCur()
	return ops
}
