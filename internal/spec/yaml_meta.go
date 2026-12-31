package spec

import (
	"sort"
	"strconv"
	"strings"
)

// InitiativeRef identifies an initiative linked from a change's .openspec.yaml.
type InitiativeRef struct {
	Store string
	ID    string
}

// ChangeMeta holds structured metadata parsed from a change's .openspec.yaml.
type ChangeMeta struct {
	Schema        string
	Created       string
	Goal          string
	AffectedAreas []string
	Initiative    *InitiativeRef
}

// ArtifactSpec describes one artifact declared in a workflow schema.
type ArtifactSpec struct {
	ID        string
	Generates string
	Requires  []string
}

// ApplySpec describes the optional apply section of a workflow schema.
type ApplySpec struct {
	Requires []string
	Tracks   string
}

// SchemaSpec is a parsed OpenSpec workflow schema (schema.yaml).
type SchemaSpec struct {
	Name        string
	Description string
	Artifacts   []ArtifactSpec
	Apply       ApplySpec
}

// WorkspaceLink is a named repository link declared in .openspec-workspace/view.yaml.
type WorkspaceLink struct {
	Name string
	Path string
}

// WorkspaceView is a parsed .openspec-workspace/view.yaml document.
type WorkspaceView struct {
	Version int
	Name    string
	Links   []WorkspaceLink
}

type yamlLine struct {
	indent  int
	trimmed string // comment-stripped, whitespace-trimmed
	raw     string // original line without trailing \r (indent preserved)
}

func yamlLines(src string) []yamlLine {
	var out []yamlLine
	for line := range strings.SplitSeq(src, "\n") {
		line = strings.TrimSuffix(line, "\r")
		indent := countLeadingSpaces(line)
		cleaned := strings.TrimSpace(stripYAMLComment(line[indent:]))
		if cleaned == "" {
			continue
		}
		out = append(out, yamlLine{indent: indent, trimmed: cleaned, raw: line})
	}
	return out
}

func countLeadingSpaces(s string) int {
	n := 0
	for n < len(s) {
		switch s[n] {
		case ' ':
			n++
		case '\t':
			n += 2
		default:
			return n
		}
	}
	return n
}

// stripYAMLComment removes an inline '#' comment that appears outside quotes.
// In YAML, '#' starts a comment only at index 0 or when preceded by whitespace.
func stripYAMLComment(s string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inSingle:
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++ // escaped single quote ''
				} else {
					inSingle = false
				}
			}
		case inDouble:
			if c == '\\' && i+1 < len(s) {
				i++ // escaped char inside double quotes
			} else if c == '"' {
				inDouble = false
			}
		default:
			switch c {
			case '\'':
				inSingle = true
			case '"':
				inDouble = true
			case '#':
				if i == 0 || s[i-1] == ' ' || s[i-1] == '\t' {
					return strings.TrimRight(s[:i], " \t")
				}
			}
		}
	}
	return s
}

// splitYAMLKeyVal splits a YAML mapping line into key and raw value at the
// first ':' outside quotes.
func splitYAMLKeyVal(s string) (key, val string, ok bool) {
	inSingle := false
	inDouble := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inSingle:
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
				} else {
					inSingle = false
				}
			}
		case inDouble:
			if c == '\\' && i+1 < len(s) {
				i++
			} else if c == '"' {
				inDouble = false
			}
		default:
			switch c {
			case '\'':
				inSingle = true
			case '"':
				inDouble = true
			case ':':
				k := unquoteYAML(strings.TrimSpace(s[:i]))
				v := strings.TrimSpace(s[i+1:])
				return k, v, k != ""
			}
		}
	}
	return "", "", false
}

func isYAMLNull(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return false
	}
	return s == "~" || strings.EqualFold(s, "null")
}

func isBlockScalarIndicator(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	switch s[0] {
	case '|', '>':
		rest := strings.TrimLeft(s[1:], "+-0123456789")
		return rest == ""
	}
	return false
}

func unquoteYAML(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		inner := s[1 : len(s)-1]
		var b strings.Builder
		b.Grow(len(inner))
		for i := 0; i < len(inner); i++ {
			if inner[i] == '\\' && i+1 < len(inner) {
				i++
				switch inner[i] {
				case 'n':
					b.WriteByte('\n')
				case 'r':
					b.WriteByte('\r')
				case 't':
					b.WriteByte('\t')
				case '"':
					b.WriteByte('"')
				case '\\':
					b.WriteByte('\\')
				default:
					b.WriteByte('\\')
					b.WriteByte(inner[i])
				}
				continue
			}
			b.WriteByte(inner[i])
		}
		return b.String()
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

func splitFlowItems(inner string) []string {
	var parts []string
	start := 0
	inSingle := false
	inDouble := false
	depth := 0
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		switch {
		case inSingle:
			if c == '\'' {
				if i+1 < len(inner) && inner[i+1] == '\'' {
					i++
				} else {
					inSingle = false
				}
			}
		case inDouble:
			if c == '\\' && i+1 < len(inner) {
				i++
			} else if c == '"' {
				inDouble = false
			}
		default:
			switch c {
			case '\'':
				inSingle = true
			case '"':
				inDouble = true
			case '[', '{':
				depth++
			case ']', '}':
				if depth > 0 {
					depth--
				}
			case ',':
				if depth == 0 {
					parts = append(parts, strings.TrimSpace(inner[start:i]))
					start = i + 1
				}
			}
		}
	}
	if tail := strings.TrimSpace(inner[start:]); tail != "" {
		parts = append(parts, tail)
	}
	return parts
}

func parseInlineList(raw string) ([]string, bool) {
	s := strings.TrimSpace(raw)
	if len(s) < 2 || s[0] != '[' || s[len(s)-1] != ']' {
		return nil, false
	}
	inner := strings.TrimSpace(s[1 : len(s)-1])
	if inner == "" {
		return nil, true
	}
	var out []string
	for _, item := range splitFlowItems(inner) {
		if isYAMLNull(item) {
			continue
		}
		if v := unquoteYAML(item); v != "" {
			out = append(out, v)
		}
	}
	return out, true
}

func parseInlineMap(raw string) (map[string]string, bool) {
	s := strings.TrimSpace(raw)
	if len(s) < 2 || s[0] != '{' || s[len(s)-1] != '}' {
		return nil, false
	}
	out := map[string]string{}
	inner := strings.TrimSpace(s[1 : len(s)-1])
	if inner == "" {
		return out, true
	}
	for _, entry := range splitFlowItems(inner) {
		k, v, ok := splitYAMLKeyVal(entry)
		if !ok {
			continue
		}
		out[k] = v
	}
	return out, true
}

// collectBlockScalar reads indented lines following a '|' or '>' indicator
// starting at index i, returning the joined text and the next unread index.
func collectBlockScalar(lines []yamlLine, start, parentIndent int) (string, int) {
	var parts []string
	i := start
	for i < len(lines) && lines[i].indent > parentIndent {
		parts = append(parts, strings.TrimSpace(lines[i].raw))
		i++
	}
	return strings.Join(parts, " "), i
}

// collectBlockList reads a YAML sequence of scalars ('- item') starting at i.
func collectBlockList(lines []yamlLine, start, parentIndent int) ([]string, int) {
	var out []string
	i := start
	for i < len(lines) {
		l := lines[i]
		if l.indent < parentIndent {
			break
		}
		if l.trimmed == "-" {
			i++
			continue
		}
		if !strings.HasPrefix(l.trimmed, "- ") && !strings.HasPrefix(l.trimmed, "-\t") {
			break
		}
		val := strings.TrimSpace(l.trimmed[1:])
		if !isYAMLNull(val) {
			if v := unquoteYAML(val); v != "" {
				out = append(out, v)
			}
		}
		i++
	}
	return out, i
}

// ParseChangeMeta parses structured metadata from a change's .openspec.yaml.
func ParseChangeMeta(src string) ChangeMeta {
	var meta ChangeMeta
	lines := yamlLines(src)
	for i := 0; i < len(lines); {
		l := lines[i]
		if l.indent != 0 || strings.HasPrefix(l.trimmed, "-") {
			i++
			continue
		}
		key, val, ok := splitYAMLKeyVal(l.trimmed)
		if !ok {
			i++
			continue
		}
		i++
		switch key {
		case "schema":
			if meta.Schema == "" && !isYAMLNull(val) {
				meta.Schema = unquoteYAML(val)
			}
		case "created":
			if meta.Created == "" && !isYAMLNull(val) {
				meta.Created = unquoteYAML(val)
			}
		case "goal":
			if meta.Goal == "" {
				if isBlockScalarIndicator(val) {
					meta.Goal, i = collectBlockScalar(lines, i, l.indent)
				} else if !isYAMLNull(val) {
					meta.Goal = unquoteYAML(val)
				}
			}
		case "affected_areas":
			if list, ok := parseInlineList(val); ok {
				meta.AffectedAreas = list
			} else if val == "" {
				var list []string
				list, i = collectBlockList(lines, i, l.indent)
				meta.AffectedAreas = list
			}
		case "initiative":
			var store, id string
			if m, ok := parseInlineMap(val); ok {
				if raw, ok := m["store"]; ok && !isYAMLNull(raw) {
					store = unquoteYAML(raw)
				}
				if raw, ok := m["id"]; ok && !isYAMLNull(raw) {
					id = unquoteYAML(raw)
				}
			} else if val == "" {
				for i < len(lines) && lines[i].indent > l.indent {
					if mk, mv, ok := splitYAMLKeyVal(lines[i].trimmed); ok {
						switch mk {
						case "store":
							if !isYAMLNull(mv) {
								store = unquoteYAML(mv)
							}
						case "id":
							if !isYAMLNull(mv) {
								id = unquoteYAML(mv)
							}
						}
					}
					i++
				}
			}
			if store != "" || id != "" {
				meta.Initiative = &InitiativeRef{Store: store, ID: id}
			}
		}
	}
	return meta
}

// ParseConfigSchema leniently extracts the top-level "schema:" scalar from
// openspec/config.yaml or config.yml without validating unrelated fields.
func ParseConfigSchema(src string) string {
	for line := range strings.SplitSeq(src, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if countLeadingSpaces(line) != 0 {
			continue
		}
		cleaned := strings.TrimSpace(stripYAMLComment(line))
		if cleaned == "" || strings.HasPrefix(cleaned, "-") {
			continue
		}
		key, val, ok := splitYAMLKeyVal(cleaned)
		if !ok || key != "schema" {
			continue
		}
		if !isYAMLNull(val) {
			if v := unquoteYAML(val); v != "" {
				return v
			}
		}
	}
	return ""
}

// ParseSchemaYAML parses a workflow schema.yaml file. It returns ok=false when
// no valid artifacts (with both id and generates) are found.
func ParseSchemaYAML(src string) (SchemaSpec, bool) {
	var spec SchemaSpec
	lines := yamlLines(src)
	for i := 0; i < len(lines); {
		l := lines[i]
		if l.indent != 0 || strings.HasPrefix(l.trimmed, "-") {
			i++
			continue
		}
		key, val, ok := splitYAMLKeyVal(l.trimmed)
		if !ok {
			i++
			continue
		}
		i++
		switch key {
		case "name":
			if !isYAMLNull(val) {
				spec.Name = unquoteYAML(val)
			}
		case "description":
			if isBlockScalarIndicator(val) {
				spec.Description, i = collectBlockScalar(lines, i, l.indent)
			} else if !isYAMLNull(val) {
				spec.Description = unquoteYAML(val)
			}
		case "artifacts":
			var arts []ArtifactSpec
			arts, i = parseSchemaArtifacts(lines, i, l.indent)
			spec.Artifacts = arts
		case "apply":
			var ap ApplySpec
			if m, ok := parseInlineMap(val); ok {
				if raw, ok := m["requires"]; ok {
					if list, ok := parseInlineList(raw); ok {
						ap.Requires = list
					}
				}
				if raw, ok := m["tracks"]; ok && !isYAMLNull(raw) {
					ap.Tracks = unquoteYAML(raw)
				}
			} else if val == "" {
				ap, i = parseSchemaApply(lines, i, l.indent)
			}
			spec.Apply = ap
		}
	}
	valid := spec.Artifacts[:0]
	for _, a := range spec.Artifacts {
		if a.ID != "" && a.Generates != "" {
			valid = append(valid, a)
		}
	}
	spec.Artifacts = valid
	return spec, len(spec.Artifacts) > 0
}

func parseSchemaArtifacts(lines []yamlLine, start, parentIndent int) ([]ArtifactSpec, int) {
	var out []ArtifactSpec
	i := start
	for i < len(lines) {
		l := lines[i]
		if l.indent < parentIndent {
			break
		}
		if l.indent == parentIndent && !strings.HasPrefix(l.trimmed, "-") {
			break
		}
		if l.trimmed != "-" && !strings.HasPrefix(l.trimmed, "- ") && !strings.HasPrefix(l.trimmed, "-\t") {
			i++
			continue
		}
		itemIndent := l.indent
		var art ArtifactSpec
		rest := strings.TrimSpace(l.trimmed[1:])
		i++
		if rest != "" {
			if k, v, ok := splitYAMLKeyVal(rest); ok {
				i = applyArtifactField(&art, k, v, lines, i, itemIndent+2)
			}
		}
		for i < len(lines) && lines[i].indent > itemIndent {
			fl := lines[i]
			k, v, ok := splitYAMLKeyVal(fl.trimmed)
			i++
			if !ok {
				continue
			}
			i = applyArtifactField(&art, k, v, lines, i, fl.indent)
		}
		out = append(out, art)
	}
	return out, i
}

func applyArtifactField(art *ArtifactSpec, key, val string, lines []yamlLine, nextIdx, fieldIndent int) int {
	switch key {
	case "id":
		if !isYAMLNull(val) {
			art.ID = unquoteYAML(val)
		}
	case "generates":
		if !isYAMLNull(val) {
			art.Generates = unquoteYAML(val)
		}
	case "requires":
		if list, ok := parseInlineList(val); ok {
			art.Requires = list
		} else if val == "" {
			var list []string
			list, nextIdx = collectBlockList(lines, nextIdx, fieldIndent)
			art.Requires = list
		}
	}
	return nextIdx
}

func parseSchemaApply(lines []yamlLine, start, parentIndent int) (ApplySpec, int) {
	var ap ApplySpec
	i := start
	for i < len(lines) && lines[i].indent > parentIndent {
		l := lines[i]
		k, v, ok := splitYAMLKeyVal(l.trimmed)
		i++
		if !ok {
			continue
		}
		switch k {
		case "tracks":
			if !isYAMLNull(v) {
				ap.Tracks = unquoteYAML(v)
			}
		case "requires":
			if list, ok := parseInlineList(v); ok {
				ap.Requires = list
			} else if v == "" {
				var list []string
				list, i = collectBlockList(lines, i, l.indent)
				ap.Requires = list
			}
		}
	}
	return ap, i
}

// ParseWorkspaceView parses .openspec-workspace/view.yaml, ignoring null/empty
// link targets and returning links sorted deterministically by name.
func ParseWorkspaceView(src string) WorkspaceView {
	var view WorkspaceView
	links := map[string]string{}
	lines := yamlLines(src)
	for i := 0; i < len(lines); {
		l := lines[i]
		if l.indent != 0 || strings.HasPrefix(l.trimmed, "-") {
			i++
			continue
		}
		key, val, ok := splitYAMLKeyVal(l.trimmed)
		if !ok {
			i++
			continue
		}
		i++
		switch key {
		case "version":
			if !isYAMLNull(val) {
				if n, err := strconv.Atoi(unquoteYAML(val)); err == nil {
					view.Version = n
				}
			}
		case "name":
			if !isYAMLNull(val) {
				view.Name = unquoteYAML(val)
			}
		case "links":
			if m, ok := parseInlineMap(val); ok {
				for lk, lv := range m {
					if lk == "" || isYAMLNull(lv) {
						delete(links, lk)
						continue
					}
					if p := unquoteYAML(lv); p != "" {
						links[lk] = p
					} else {
						delete(links, lk)
					}
				}
			} else if val == "" {
				for i < len(lines) && lines[i].indent > l.indent {
					if lk, lv, ok := splitYAMLKeyVal(lines[i].trimmed); ok {
						if isYAMLNull(lv) {
							delete(links, lk)
						} else if p := unquoteYAML(lv); p != "" {
							links[lk] = p
						} else {
							delete(links, lk)
						}
					}
					i++
				}
			}
		}
	}
	if len(links) > 0 {
		view.Links = make([]WorkspaceLink, 0, len(links))
		for name, path := range links {
			view.Links = append(view.Links, WorkspaceLink{Name: name, Path: path})
		}
		sort.Slice(view.Links, func(i, j int) bool { return view.Links[i].Name < view.Links[j].Name })
	}
	return view
}
