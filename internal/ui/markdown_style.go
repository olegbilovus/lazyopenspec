package ui

import (
	"fmt"
	"image/color"
	"regexp"
	"strings"

	glamouransi "charm.land/glamour/v2/ansi"
	"github.com/charmbracelet/x/ansi"
	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// markdownDocKind classifies a Markdown artifact so Glamour styling and
// OpenSpec semantic highlighting match the document's role.
type markdownDocKind int

const (
	mdDocGeneric markdownDocKind = iota
	mdDocTasks
	mdDocSpec
	mdDocDelta
)

const (
	losPrefix        = "los://"
	losTaskDoneStart = "los://task-done-start"
	losTaskDoneEnd   = "los://task-done-end"
	losDeltaAdded    = "los://delta-added"
	losDeltaModified = "los://delta-modified"
	losDeltaRemoved  = "los://delta-removed"
	losDeltaRenamed  = "los://delta-renamed"
	losDeltaEnd      = "los://delta-end"
	losKwNormStart   = "los://kw-norm-start"
	losKwNormEnd     = "los://kw-norm-end"
	losKwScenStart   = "los://kw-scen-start"
	losKwScenEnd     = "los://kw-scen-end"
)

var (
	normativeKwRe       = regexp.MustCompile(`\b(?:SHALL NOT|MUST NOT|SHALL|MUST)\b`)
	scenarioKwRe        = regexp.MustCompile(`\b(?:WHEN|THEN|AND)\b`)
	leadingScenarioKwRe = regexp.MustCompile(`^\s*(WHEN|THEN|AND)\b`)
)

func mainMarkdownKind(t target, tb tab) markdownDocKind {
	if !t.ok || tb.problems || tb.history || tb.deletion {
		return mdDocGeneric
	}
	if t.panel == panelSpecs && t.spec.ID == spec.ConfigID {
		return mdDocGeneric
	}
	switch {
	case t.panel == panelSpecs && tb.key == "spec.md":
		return mdDocSpec
	case t.panel == panelSpecs && strings.HasPrefix(tb.key, "Δ "):
		return mdDocDelta
	case strings.HasPrefix(tb.key, "!source:"):
		if !isMarkdownTab(tb.path) {
			return mdDocGeneric
		}
		if strings.HasPrefix(tb.label, "Δ ") {
			return mdDocDelta
		}
		return mdDocSpec
	}
	if _, isDelta := deltaCapability(tb.key); isDelta {
		return mdDocDelta
	}
	if strings.EqualFold(tb.key, "tasks.md") {
		return mdDocTasks
	}
	return mdDocGeneric
}

func activityMarkdownKind(entry activityEntry) markdownDocKind {
	if entry.event.Item == spec.ItemSpec && entry.event.ID == spec.ConfigID {
		return mdDocGeneric
	}
	if _, isDelta := deltaCapability(entry.event.Rel); isDelta {
		return mdDocDelta
	}
	if entry.event.Item == spec.ItemSpec {
		return mdDocSpec
	}
	if strings.EqualFold(entry.event.Rel, "tasks.md") {
		return mdDocTasks
	}
	return mdDocGeneric
}

func searchDocMarkdownKind(doc searchDocument) markdownDocKind {
	if doc.config {
		return mdDocGeneric
	}
	if doc.panel == panelSpecs && doc.artifact == "spec.md" {
		return mdDocSpec
	}
	if _, isDelta := deltaCapability(doc.artifact); isDelta {
		return mdDocDelta
	}
	if strings.EqualFold(doc.artifact, "tasks.md") {
		return mdDocTasks
	}
	return mdDocGeneric
}

func outlineModeMarkdownKind(mode outlineMode) markdownDocKind {
	switch mode {
	case outlineMainSpec:
		return mdDocSpec
	case outlineDeltaSpec:
		return mdDocDelta
	case outlineTasks:
		return mdDocTasks
	default:
		return mdDocGeneric
	}
}

func colorHex(c color.Color) string {
	if c == nil {
		return ""
	}
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02X%02X%02X", r>>8, g>>8, b>>8)
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }
func uintPtr(u uint) *uint    { return &u }

func colorPtr(c color.Color) *string {
	hex := colorHex(c)
	if hex == "" {
		return nil
	}
	return &hex
}

// markdownStyleConfig derives a complete Glamour StyleConfig from the active
// theme palette and polarity so every built-in theme renders cohesive Markdown
// typography and syntax highlighting.
func (t theme) markdownStyleConfig(kind markdownDocKind) glamouransi.StyleConfig {
	ticked := "[✓] "
	if kind == mdDocTasks {
		ticked = "✓ "
	}
	return glamouransi.StyleConfig{
		Document: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				BlockPrefix: "\n",
				BlockSuffix: "\n",
				Color:       colorPtr(t.text),
			},
			Margin: uintPtr(2),
		},
		BlockQuote: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				Color:  colorPtr(t.dim),
				Italic: boolPtr(true),
			},
			Indent:      uintPtr(1),
			IndentToken: strPtr("│ "),
		},
		List: glamouransi.StyleList{
			LevelIndent: 2,
		},
		Heading: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				BlockSuffix: "\n",
				Color:       colorPtr(t.accent),
				Bold:        boolPtr(true),
			},
		},
		H1: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				Prefix:          " ",
				Suffix:          " ",
				Color:           colorPtr(t.accent),
				BackgroundColor: colorPtr(t.selBg),
				Bold:            boolPtr(true),
			},
		},
		H2: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				Prefix: "## ",
				Color:  colorPtr(t.accent),
				Bold:   boolPtr(true),
			},
		},
		H3: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				Prefix: "### ",
				Color:  colorPtr(t.renamed),
				Bold:   boolPtr(true),
			},
		},
		H4: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				Prefix: "#### ",
				Color:  colorPtr(t.renamed),
				Bold:   boolPtr(true),
				Italic: boolPtr(true),
			},
		},
		H5: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				Prefix: "##### ",
				Color:  colorPtr(t.dim),
				Bold:   boolPtr(true),
			},
		},
		H6: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				Prefix: "###### ",
				Color:  colorPtr(t.dim),
				Bold:   boolPtr(false),
				Italic: boolPtr(true),
			},
		},
		Strikethrough: glamouransi.StylePrimitive{
			CrossedOut: boolPtr(true),
			Color:      colorPtr(t.dim),
		},
		Emph: glamouransi.StylePrimitive{
			Italic: boolPtr(true),
		},
		Strong: glamouransi.StylePrimitive{
			Bold: boolPtr(true),
		},
		HorizontalRule: glamouransi.StylePrimitive{
			Color:  colorPtr(t.faint),
			Format: "\n--------\n",
		},
		Item: glamouransi.StylePrimitive{
			BlockPrefix: "• ",
		},
		Enumeration: glamouransi.StylePrimitive{
			BlockPrefix: ". ",
		},
		Task: glamouransi.StyleTask{
			StylePrimitive: glamouransi.StylePrimitive{},
			Ticked:         ticked,
			Unticked:       "[ ] ",
		},
		Link: glamouransi.StylePrimitive{
			Color:     colorPtr(t.accent),
			Underline: boolPtr(true),
		},
		LinkText: glamouransi.StylePrimitive{
			Color:     colorPtr(t.accent),
			Bold:      boolPtr(true),
			Underline: boolPtr(true),
		},
		Image: glamouransi.StylePrimitive{
			Color:     colorPtr(t.renamed),
			Underline: boolPtr(true),
		},
		ImageText: glamouransi.StylePrimitive{
			Color:  colorPtr(t.dim),
			Format: "Image: {{.text}} →",
		},
		Code: glamouransi.StyleBlock{
			StylePrimitive: glamouransi.StylePrimitive{
				Prefix:          "\u00a0",
				Suffix:          "\u00a0",
				Color:           colorPtr(t.modified),
				BackgroundColor: colorPtr(t.diffHeaderBg),
			},
		},
		CodeBlock: glamouransi.StyleCodeBlock{
			StyleBlock: glamouransi.StyleBlock{
				StylePrimitive: glamouransi.StylePrimitive{
					Color: colorPtr(t.text),
				},
				Margin: uintPtr(2),
			},
			Chroma: &glamouransi.Chroma{
				Text:                glamouransi.StylePrimitive{Color: colorPtr(t.text)},
				Error:               glamouransi.StylePrimitive{Color: colorPtr(t.removed), Bold: boolPtr(true)},
				Comment:             glamouransi.StylePrimitive{Color: colorPtr(t.dim), Italic: boolPtr(true)},
				CommentPreproc:      glamouransi.StylePrimitive{Color: colorPtr(t.modified)},
				Keyword:             glamouransi.StylePrimitive{Color: colorPtr(t.accent), Bold: boolPtr(true)},
				KeywordReserved:     glamouransi.StylePrimitive{Color: colorPtr(t.accent), Bold: boolPtr(true)},
				KeywordNamespace:    glamouransi.StylePrimitive{Color: colorPtr(t.accent), Bold: boolPtr(true)},
				KeywordType:         glamouransi.StylePrimitive{Color: colorPtr(t.renamed), Bold: boolPtr(true)},
				Operator:            glamouransi.StylePrimitive{Color: colorPtr(t.dim)},
				Punctuation:         glamouransi.StylePrimitive{Color: colorPtr(t.dim)},
				Name:                glamouransi.StylePrimitive{Color: colorPtr(t.text)},
				NameBuiltin:         glamouransi.StylePrimitive{Color: colorPtr(t.renamed)},
				NameTag:             glamouransi.StylePrimitive{Color: colorPtr(t.renamed)},
				NameAttribute:       glamouransi.StylePrimitive{Color: colorPtr(t.renamed)},
				NameClass:           glamouransi.StylePrimitive{Color: colorPtr(t.renamed), Bold: boolPtr(true)},
				NameConstant:        glamouransi.StylePrimitive{Color: colorPtr(t.renamed)},
				NameDecorator:       glamouransi.StylePrimitive{Color: colorPtr(t.modified)},
				NameException:       glamouransi.StylePrimitive{Color: colorPtr(t.removed), Bold: boolPtr(true)},
				NameFunction:        glamouransi.StylePrimitive{Color: colorPtr(t.renamed), Bold: boolPtr(true)},
				NameOther:           glamouransi.StylePrimitive{Color: colorPtr(t.text)},
				Literal:             glamouransi.StylePrimitive{Color: colorPtr(t.added)},
				LiteralNumber:       glamouransi.StylePrimitive{Color: colorPtr(t.modified)},
				LiteralDate:         glamouransi.StylePrimitive{Color: colorPtr(t.modified)},
				LiteralString:       glamouransi.StylePrimitive{Color: colorPtr(t.added)},
				LiteralStringEscape: glamouransi.StylePrimitive{Color: colorPtr(t.modified)},
				GenericDeleted:      glamouransi.StylePrimitive{Color: colorPtr(t.removed), Bold: boolPtr(true)},
				GenericEmph:         glamouransi.StylePrimitive{Italic: boolPtr(true)},
				GenericInserted:     glamouransi.StylePrimitive{Color: colorPtr(t.added)},
				GenericStrong:       glamouransi.StylePrimitive{Bold: boolPtr(true)},
				GenericSubheading:   glamouransi.StylePrimitive{Color: colorPtr(t.dim)},
				Background:          glamouransi.StylePrimitive{BackgroundColor: colorPtr(t.diffHeaderBg)},
			},
		},
		Table: glamouransi.StyleTable{},
		DefinitionDescription: glamouransi.StylePrimitive{
			BlockPrefix: "\n• ",
		},
	}
}

// semanticStyleTransformer injects zero-width los:// sentinel links into the
// Goldmark AST for OpenSpec-aware semantic highlighting.
type semanticStyleTransformer struct {
	kind markdownDocKind
}

func newSentinelLink(dest string) *ast.Link {
	link := ast.NewLink()
	link.Destination = []byte(dest)
	// Empty text segment renders as a zero-width OSC-8 open+close pair in
	// Glamour without inserting visible characters or affecting word wrapping.
	link.AppendChild(link, ast.NewTextSegment(text.NewSegment(0, 0)))
	return link
}

func (st semanticStyleTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	if st.kind == mdDocGeneric {
		return
	}
	src := reader.Source()
	switch st.kind {
	case mdDocTasks:
		transformCheckedTasks(doc)
	case mdDocSpec:
		transformSpecKeywords(doc, src)
	case mdDocDelta:
		transformDeltaHeadings(doc, src)
		transformSpecKeywords(doc, src)
	}
}

func transformCheckedTasks(doc *ast.Document) {
	type targetBlock struct {
		block ast.Node
		cb    *extast.TaskCheckBox
	}
	var targets []targetBlock
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		item, ok := node.(*ast.ListItem)
		if !ok {
			return ast.WalkContinue, nil
		}
		first := item.FirstChild()
		if first == nil {
			return ast.WalkContinue, nil
		}
		switch first.(type) {
		case *ast.TextBlock, *ast.Paragraph:
		default:
			return ast.WalkContinue, nil
		}
		cb, ok := first.FirstChild().(*extast.TaskCheckBox)
		if ok && cb.IsChecked {
			targets = append(targets, targetBlock{block: first, cb: cb})
		}
		return ast.WalkContinue, nil
	})
	for _, tb := range targets {
		// Keep TaskCheckBox as first.FirstChild() so Glamour still emits TaskElement.
		tb.block.InsertAfter(tb.block, tb.cb, newSentinelLink(losTaskDoneStart))
		tb.block.AppendChild(tb.block, newSentinelLink(losTaskDoneEnd))
	}
}

func transformDeltaHeadings(doc *ast.Document, src []byte) {
	type deltaHeading struct {
		heading *ast.Heading
		marker  string
	}
	var headings []deltaHeading
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := node.(*ast.Heading)
		if !ok || h.Level != 2 || h.FirstChild() == nil {
			return ast.WalkContinue, nil
		}
		if marker := deltaHeadingMarker(h, src); marker != "" {
			headings = append(headings, deltaHeading{heading: h, marker: marker})
		}
		return ast.WalkContinue, nil
	})
	for _, dh := range headings {
		dh.heading.InsertBefore(dh.heading, dh.heading.FirstChild(), newSentinelLink(dh.marker))
		dh.heading.AppendChild(dh.heading, newSentinelLink(losDeltaEnd))
	}
}

func deltaHeadingMarker(h *ast.Heading, src []byte) string {
	var sb strings.Builder
	_ = ast.Walk(h, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if link, ok := node.(*ast.Link); ok {
			dest := string(link.Destination)
			if strings.HasPrefix(dest, "toc://") || strings.HasPrefix(dest, losPrefix) {
				return ast.WalkSkipChildren, nil
			}
		}
		if tn, ok := node.(*ast.Text); ok {
			sb.Write(tn.Segment.Value(src))
		}
		return ast.WalkContinue, nil
	})
	title := strings.TrimSpace(strings.ReplaceAll(sb.String(), "\u200b", ""))
	switch strings.ToLower(title) {
	case "added requirements":
		return losDeltaAdded
	case "modified requirements":
		return losDeltaModified
	case "removed requirements":
		return losDeltaRemoved
	case "renamed requirements":
		return losDeltaRenamed
	default:
		return ""
	}
}

type kwSpan struct {
	start, end int
	startDest  string
	endDest    string
}

func transformSpecKeywords(doc *ast.Document, src []byte) {
	type textCandidate struct {
		node                 *ast.Text
		allowScenarioAll     bool
		allowScenarioLeading bool
	}
	var candidates []textCandidate
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node.(type) {
		case *ast.CodeBlock, *ast.FencedCodeBlock, *ast.CodeSpan,
			*ast.Heading, *ast.Link, *ast.AutoLink, *ast.Image,
			*ast.HTMLBlock, *ast.RawHTML, *extast.Table, *extast.TableCell:
			return ast.WalkSkipChildren, nil
		}
		tn, ok := node.(*ast.Text)
		if !ok || tn.Segment.Len() == 0 {
			return ast.WalkContinue, nil
		}
		candidates = append(candidates, textCandidate{
			node:                 tn,
			allowScenarioAll:     hasStrongAncestor(tn),
			allowScenarioLeading: isListItemClauseStart(tn),
		})
		return ast.WalkContinue, nil
	})

	for _, c := range candidates {
		seg := c.node.Segment
		val := string(seg.Value(src))
		spans := findKeywordSpans(val, c.allowScenarioAll, c.allowScenarioLeading)
		if len(spans) == 0 {
			continue
		}
		parent := c.node.Parent()
		if parent == nil {
			continue
		}
		soft := c.node.SoftLineBreak()
		hard := c.node.HardLineBreak()
		pos := 0
		for _, sp := range spans {
			if sp.start > pos {
				parent.InsertBefore(parent, c.node, ast.NewTextSegment(text.NewSegment(seg.Start+pos, seg.Start+sp.start)))
			}
			parent.InsertBefore(parent, c.node, newSentinelLink(sp.startDest))
			parent.InsertBefore(parent, c.node, ast.NewTextSegment(text.NewSegment(seg.Start+sp.start, seg.Start+sp.end)))
			parent.InsertBefore(parent, c.node, newSentinelLink(sp.endDest))
			pos = sp.end
		}
		if pos < len(val) {
			tail := ast.NewTextSegment(text.NewSegment(seg.Start+pos, seg.Stop))
			tail.SetSoftLineBreak(soft)
			tail.SetHardLineBreak(hard)
			parent.InsertBefore(parent, c.node, tail)
		} else if soft || hard {
			br := ast.NewTextSegment(text.NewSegment(seg.Stop, seg.Stop))
			br.SetSoftLineBreak(soft)
			br.SetHardLineBreak(hard)
			parent.InsertBefore(parent, c.node, br)
		}
		parent.RemoveChild(parent, c.node)
	}
}

func hasStrongAncestor(n ast.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		if em, ok := p.(*ast.Emphasis); ok && em.Level >= 2 {
			return true
		}
	}
	return false
}

func isListItemClauseStart(n ast.Node) bool {
	block := n.Parent()
	if block == nil {
		return false
	}
	switch block.(type) {
	case *ast.TextBlock, *ast.Paragraph:
	default:
		return false
	}
	item, ok := block.Parent().(*ast.ListItem)
	if !ok || item.FirstChild() != block {
		return false
	}
	for prev := n.PreviousSibling(); prev != nil; prev = prev.PreviousSibling() {
		switch p := prev.(type) {
		case *extast.TaskCheckBox:
			continue
		case *ast.Link:
			dest := string(p.Destination)
			if strings.HasPrefix(dest, "toc://") || strings.HasPrefix(dest, losPrefix) {
				continue
			}
			return false
		default:
			return false
		}
	}
	return true
}

func findKeywordSpans(s string, allowScenarioAll, allowScenarioLeading bool) []kwSpan {
	var spans []kwSpan
	for _, loc := range normativeKwRe.FindAllStringIndex(s, -1) {
		spans = append(spans, kwSpan{
			start:     loc[0],
			end:       loc[1],
			startDest: losKwNormStart,
			endDest:   losKwNormEnd,
		})
	}
	if allowScenarioAll {
		for _, loc := range scenarioKwRe.FindAllStringIndex(s, -1) {
			spans = append(spans, kwSpan{
				start:     loc[0],
				end:       loc[1],
				startDest: losKwScenStart,
				endDest:   losKwScenEnd,
			})
		}
	} else if allowScenarioLeading {
		if loc := leadingScenarioKwRe.FindStringSubmatchIndex(s); len(loc) >= 4 {
			spans = append(spans, kwSpan{
				start:     loc[2],
				end:       loc[3],
				startDest: losKwScenStart,
				endDest:   losKwScenEnd,
			})
		}
	}
	if len(spans) <= 1 {
		return spans
	}
	// Sort by start offset and drop any overlap (insertion sort on tiny slices).
	for i := 1; i < len(spans); i++ {
		cur := spans[i]
		j := i - 1
		for j >= 0 && spans[j].start > cur.start {
			spans[j+1] = spans[j]
			j--
		}
		spans[j+1] = cur
	}
	out := spans[:0]
	for _, sp := range spans {
		if len(out) > 0 && sp.start < out[len(out)-1].end {
			continue
		}
		out = append(out, sp)
	}
	return out
}

func isSGRSequence(seq string) bool {
	return len(seq) >= 3 && seq[0] == '\x1b' && seq[1] == '[' && seq[len(seq)-1] == 'm'
}

func recolorLastCheckmark(lineBuf *strings.Builder, checkSGR string) {
	line := lineBuf.String()
	idx := strings.LastIndex(line, "✓")
	if idx < 0 {
		return
	}
	lineBuf.Reset()
	lineBuf.WriteString(line[:idx])
	lineBuf.WriteString("\x1b[0m")
	lineBuf.WriteString(checkSGR)
	lineBuf.WriteString("✓\x1b[0m")
	lineBuf.WriteString(line[idx+len("✓"):])
}

func recolorDeltaLinePrefix(lineBuf *strings.Builder, deltaSGR string) {
	plain := ansi.Strip(lineBuf.String())
	trimmed := strings.TrimLeft(plain, " ")
	indent := plain[:len(plain)-len(trimmed)]
	lineBuf.Reset()
	lineBuf.WriteString(indent)
	if trimmed != "" {
		lineBuf.WriteString(deltaSGR)
		lineBuf.WriteString(trimmed)
	}
}

// applySemanticMarkers translates los:// OSC-8 sentinels emitted by Glamour
// into semantic ANSI SGR colors and strips every los:// marker cleanly while
// preserving real OSC-8 links and toc:// outline markers untouched.
func applySemanticMarkers(rendered string, th theme, method ansi.Method) string {
	if !strings.Contains(rendered, losPrefix) {
		return rendered
	}

	textSGR := ansi.Style{}.ForegroundColor(th.text).String()
	dimSGR := ansi.Style{}.ForegroundColor(th.dim).String()
	checkSGR := ansi.Style{}.ForegroundColor(th.added).Bold().String()
	deltaAddedSGR := ansi.Style{}.ForegroundColor(th.added).Bold().String()
	deltaModifiedSGR := ansi.Style{}.ForegroundColor(th.modified).Bold().String()
	deltaRemovedSGR := ansi.Style{}.ForegroundColor(th.removed).Bold().String()
	deltaRenamedSGR := ansi.Style{}.ForegroundColor(th.renamed).Bold().String()
	normSGR := ansi.Style{}.ForegroundColor(th.accent).Bold().String()
	scenSGR := ansi.Style{}.ForegroundColor(th.renamed).Bold().String()

	var (
		out          strings.Builder
		lineBuf      strings.Builder
		state        byte
		skipLosClose bool
		inTaskDone   bool
		deltaSGR     string
		kwSGR        string
		needStyle    bool
	)
	out.Grow(len(rendered) + 64)

	activeSGR := func() string {
		if kwSGR != "" {
			return kwSGR
		}
		if deltaSGR != "" {
			return deltaSGR
		}
		if inTaskDone {
			return dimSGR
		}
		return ""
	}

	rem := rendered
	for len(rem) > 0 {
		seq, _, n, next := method.DecodeSequenceInString(rem, state, nil)
		if n == 0 {
			break
		}
		rem, state = rem[n:], next

		if strings.HasPrefix(seq, "\x1b]8;") {
			body := strings.TrimSuffix(strings.TrimSuffix(seq[4:], "\x1b\\"), "\a")
			_, target, _ := strings.Cut(body, ";")
			if strings.HasPrefix(target, losPrefix) {
				skipLosClose = true
				switch target {
				case losTaskDoneStart:
					recolorLastCheckmark(&lineBuf, checkSGR)
					inTaskDone = true
					needStyle = true
				case losTaskDoneEnd:
					inTaskDone = false
					if activeSGR() == "" {
						lineBuf.WriteString("\x1b[0m")
						needStyle = false
					} else {
						needStyle = true
					}
				case losDeltaAdded:
					deltaSGR = deltaAddedSGR
					recolorDeltaLinePrefix(&lineBuf, deltaSGR)
					needStyle = true
				case losDeltaModified:
					deltaSGR = deltaModifiedSGR
					recolorDeltaLinePrefix(&lineBuf, deltaSGR)
					needStyle = true
				case losDeltaRemoved:
					deltaSGR = deltaRemovedSGR
					recolorDeltaLinePrefix(&lineBuf, deltaSGR)
					needStyle = true
				case losDeltaRenamed:
					deltaSGR = deltaRenamedSGR
					recolorDeltaLinePrefix(&lineBuf, deltaSGR)
					needStyle = true
				case losDeltaEnd:
					deltaSGR = ""
					lineBuf.WriteString("\x1b[0m")
					needStyle = activeSGR() != ""
				case losKwNormStart:
					kwSGR = normSGR
					needStyle = true
				case losKwNormEnd:
					kwSGR = ""
					if activeSGR() == "" {
						lineBuf.WriteString("\x1b[0m" + textSGR)
						needStyle = false
					} else {
						lineBuf.WriteString("\x1b[0m")
						needStyle = true
					}
				case losKwScenStart:
					kwSGR = scenSGR
					needStyle = true
				case losKwScenEnd:
					kwSGR = ""
					if activeSGR() == "" {
						lineBuf.WriteString("\x1b[0m" + textSGR)
						needStyle = false
					} else {
						lineBuf.WriteString("\x1b[0m")
						needStyle = true
					}
				}
				continue
			}
			if target == "" && skipLosClose {
				skipLosClose = false
				continue
			}
			// Real OSC-8 link or toc:// outline marker: pass through untouched.
			lineBuf.WriteString(seq)
			continue
		}

		if skipLosClose {
			// Drop any sentinel payload (\u200b or wrapper SGR) inside los://.
			continue
		}

		if seq == "\n" {
			if activeSGR() != "" {
				lineBuf.WriteString("\x1b[0m")
				needStyle = true
			}
			out.WriteString(lineBuf.String())
			out.WriteByte('\n')
			lineBuf.Reset()
			continue
		}

		if isSGRSequence(seq) {
			switch {
			case kwSGR != "" || deltaSGR != "":
				// Replace Glamour's SGR inside keyword/delta spans with our semantic SGR.
				needStyle = true
			case inTaskDone:
				// Keep attributes (bold/italic/underline/code background) while
				// re-applying dim foreground before the next printable text.
				lineBuf.WriteString(seq)
				needStyle = true
			default:
				lineBuf.WriteString(seq)
			}
			continue
		}

		if needStyle {
			if s := activeSGR(); s != "" {
				lineBuf.WriteString(s)
			}
			needStyle = false
		}
		lineBuf.WriteString(seq)
	}
	out.WriteString(lineBuf.String())
	return out.String()
}
