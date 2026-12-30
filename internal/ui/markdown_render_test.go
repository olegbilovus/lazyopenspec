package ui

import (
	"context"
	"fmt"
	"image/color"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func fgRGBParam(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("38;2;%d;%d;%d", r>>8, g>>8, b>>8)
}

func TestMarkdownRendersTaskList(t *testing.T) {
	src := "## Tasks\n\n- [ ] Pending\n- [x] Done\n\n[section](#tasks)\n\n```html\n<input>\n```\n"
	th := newThemeByName(DefaultTheme, true)
	got := ansi.Strip(newMDRenderer().render("tasks.md", time.Time{}, src, 80, th, mdDocTasks))
	for _, want := range []string{"Tasks", "Pending", "Done", "section", "<input>"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in rendered output:\n%s", want, got)
		}
	}
	if strings.Count(got, "<input") != 1 {
		t.Errorf("task checkbox rendered as HTML:\n%s", got)
	}
}

func TestPaletteDerivedMarkdownAllThemesAndPolarities(t *testing.T) {
	src := strings.Join([]string{
		"# Title Heading",
		"",
		"## Section Heading",
		"",
		"### Requirement: Alpha",
		"",
		"#### Scenario: Italic Subheading",
		"",
		"> Quoted design rationale",
		"",
		"See [reference](guide.md) and `inlineCode` plus *emph* and **strong**.",
		"",
		"```go",
		"// comment line",
		"func helper() string {",
		`    return "ok"`,
		"}",
		"```",
		"",
	}, "\n")

	r := newMDRenderer()
	darkRenders := make(map[string]string)

	for _, name := range ThemeNames() {
		darkTh := newThemeByName(name, true)
		lightTh := newThemeByName(name, false)

		darkOut := r.render("doc.md", time.Time{}, src, 80, darkTh, mdDocGeneric)
		lightOut := r.render("doc.md", time.Time{}, src, 80, lightTh, mdDocGeneric)

		if darkOut == lightOut {
			t.Errorf("theme %q produced identical dark and light Markdown renders", name)
		}
		for prevName, prevOut := range darkRenders {
			if darkOut == prevOut {
				t.Errorf("dark themes %q and %q produced identical Markdown renders", name, prevName)
			}
		}
		darkRenders[name] = darkOut

		// Verify theme-derived accent color and typography across elements.
		for _, tc := range []struct {
			label string
			th    theme
			out   string
		}{
			{"dark", darkTh, darkOut},
			{"light", lightTh, lightOut},
		} {
			accentRGB := fgRGBParam(tc.th.accent)
			renamedRGB := fgRGBParam(tc.th.renamed)
			dimRGB := fgRGBParam(tc.th.dim)
			modRGB := fgRGBParam(tc.th.modified)

			var h2Line, h3Line, h4Line, quoteLine, linkLine, commentLine, funcLine string
			for _, line := range strings.Split(tc.out, "\n") {
				plain := ansi.Strip(line)
				switch {
				case strings.Contains(plain, "Section Heading"):
					h2Line = line
				case strings.Contains(plain, "Requirement: Alpha"):
					h3Line = line
				case strings.Contains(plain, "Scenario: Italic Subheading"):
					h4Line = line
				case strings.Contains(plain, "Quoted design rationale"):
					quoteLine = line
				case strings.Contains(plain, "inlineCode"):
					linkLine = line
				case strings.Contains(plain, "// comment line"):
					commentLine = line
				case strings.Contains(plain, "func helper"):
					funcLine = line
				}
			}
			if !strings.Contains(h2Line, accentRGB) || !hasSGRParam(h2Line, "1") {
				t.Errorf("%s/%s H2 missing accent bold (%s): %q", name, tc.label, accentRGB, h2Line)
			}
			if !strings.Contains(h3Line, renamedRGB) || !hasSGRParam(h3Line, "1") {
				t.Errorf("%s/%s H3 missing renamed bold (%s): %q", name, tc.label, renamedRGB, h3Line)
			}
			if !strings.Contains(h4Line, renamedRGB) || !hasSGRParam(h4Line, "1") || !hasSGRParam(h4Line, "3") {
				t.Errorf("%s/%s H4 missing renamed bold+italic (%s): %q", name, tc.label, renamedRGB, h4Line)
			}
			if !strings.Contains(quoteLine, dimRGB) || !hasSGRParam(quoteLine, "3") {
				t.Errorf("%s/%s blockquote missing dim italic (%s): %q", name, tc.label, dimRGB, quoteLine)
			}
			if !strings.Contains(linkLine, accentRGB) || !hasSGRParam(linkLine, "4") || !strings.Contains(linkLine, modRGB) {
				t.Errorf("%s/%s link/inline code missing accent underline or modified color: %q", name, tc.label, linkLine)
			}
			if !strings.Contains(commentLine, dimRGB) || !hasSGRParam(commentLine, "3") {
				t.Errorf("%s/%s code comment missing dim italic (%s): %q", name, tc.label, dimRGB, commentLine)
			}
			if !strings.Contains(funcLine, accentRGB) || !hasSGRParam(funcLine, "1") {
				t.Errorf("%s/%s code keyword missing accent bold (%s): %q", name, tc.label, accentRGB, funcLine)
			}
		}
	}
}

func TestSemanticTasksHighlighting(t *testing.T) {
	src := strings.Join([]string{
		"# Tasks",
		"",
		"## 1. Implementation",
		"",
		"- [x] 1.1 Completed task with a long wrapped description referencing [spec](spec.md) that spans multiple display lines cleanly",
		"  - [ ] 1.1.1 Nested unchecked subtask remains bright",
		"  - [X] 1.1.2 Nested checked subtask is dimmed",
		"- [ ] 1.2 Remaining unchecked task stays full contrast",
		"",
		"```markdown",
		"- [x] fenced sample checkbox must not be semantically styled",
		"```",
		"",
	}, "\n")

	th := newThemeByName("gruvbox", true)
	out := newMDRenderer().render("tasks.md", time.Time{}, src, 54, th, mdDocTasks)

	if strings.Contains(out, losPrefix) || strings.Contains(out, "\u200b") {
		t.Fatalf("sentinel marker leaked into tasks render:\n%q", out)
	}

	addedRGB := fgRGBParam(th.added)
	dimRGB := fgRGBParam(th.dim)
	textRGB := fgRGBParam(th.text)

	var (
		checkedFirstLine string
		checkedWrapLines []string
		nestedUnchecked  string
		nestedChecked    string
		uncheckedLine    string
		fencedSampleLine string
		inCheckedWrapped bool
	)
	for _, line := range strings.Split(out, "\n") {
		plain := ansi.Strip(line)
		switch {
		case strings.Contains(plain, "1.1 Completed task"):
			checkedFirstLine = line
			inCheckedWrapped = true
		case inCheckedWrapped && strings.Contains(plain, "1.1.1"):
			inCheckedWrapped = false
			nestedUnchecked = line
		case inCheckedWrapped && strings.TrimSpace(plain) != "":
			checkedWrapLines = append(checkedWrapLines, line)
		case strings.Contains(plain, "1.1.2 Nested checked"):
			nestedChecked = line
		case strings.Contains(plain, "1.2 Remaining unchecked"):
			uncheckedLine = line
		case strings.Contains(plain, "fenced sample checkbox"):
			fencedSampleLine = line
		}
	}

	if !strings.Contains(ansi.Strip(checkedFirstLine), "✓ 1.1 Completed task") {
		t.Fatalf("checked task missing ✓ marker: %q", ansi.Strip(checkedFirstLine))
	}
	if !strings.Contains(checkedFirstLine, addedRGB) || !hasSGRParam(checkedFirstLine, "1") {
		t.Errorf("checked task ✓ missing bold added color (%s): %q", addedRGB, checkedFirstLine)
	}
	if !strings.Contains(checkedFirstLine, dimRGB) {
		t.Errorf("checked task first line missing dim prose (%s): %q", dimRGB, checkedFirstLine)
	}
	if len(checkedWrapLines) == 0 {
		t.Fatalf("expected completed task to wrap across multiple lines at width 54:\n%s", ansi.Strip(out))
	}
	for i, wl := range checkedWrapLines {
		if !strings.Contains(wl, dimRGB) {
			t.Errorf("wrapped line %d of completed task missing dim color (%s): %q", i, dimRGB, wl)
		}
	}

	if !strings.Contains(ansi.Strip(nestedUnchecked), "[ ] 1.1.1") {
		t.Fatalf("nested unchecked task missing [ ] marker: %q", ansi.Strip(nestedUnchecked))
	}
	if !strings.Contains(nestedUnchecked, textRGB) || strings.Contains(nestedUnchecked, dimRGB) {
		t.Errorf("nested unchecked task should remain full contrast (text=%s, not dim=%s): %q", textRGB, dimRGB, nestedUnchecked)
	}

	if !strings.Contains(ansi.Strip(nestedChecked), "✓ 1.1.2") || !strings.Contains(nestedChecked, addedRGB) || !strings.Contains(nestedChecked, dimRGB) {
		t.Errorf("nested checked task missing green ✓ + dim prose: %q", nestedChecked)
	}

	if !strings.Contains(ansi.Strip(uncheckedLine), "[ ] 1.2") || !strings.Contains(uncheckedLine, textRGB) || strings.Contains(uncheckedLine, dimRGB) {
		t.Errorf("unchecked task should remain full contrast: %q", uncheckedLine)
	}

	if strings.Contains(ansi.Strip(fencedSampleLine), "✓") || !strings.Contains(ansi.Strip(fencedSampleLine), "- [x] fenced sample") {
		t.Errorf("fenced code block checkbox was altered: %q", fencedSampleLine)
	}

	// Real OSC-8 link inside completed task must remain intact.
	spans := renderedLinkSpans(out, ansi.WcWidth)
	foundSpecLink := false
	for _, sp := range spans {
		if sp.target == "spec.md" {
			foundSpecLink = true
			break
		}
	}
	if !foundSpecLink {
		t.Fatalf("link inside completed task lost: spans=%#v", spans)
	}
}

func TestSemanticDeltaAndSpecHighlighting(t *testing.T) {
	src := strings.Join([]string{
		"# Delta Spec",
		"",
		"## ADDED Requirements",
		"",
		"### Requirement: Access Control",
		"The system SHALL enforce tokens and MUST NOT leak secrets. Inline `SHALL` stays code, and [SHALL docs](other.md) stays a link.",
		"",
		"#### Scenario: Authorized request",
		"- **WHEN** a valid token is sent",
		"- **AND** the account is active",
		"- **THEN** the service MUST allow access",
		"- WHEN unbolded list clause starts with keyword",
		"",
		"## MODIFIED Requirements",
		"",
		"### Requirement: Audit Logging",
		"The system SHALL NOT skip audit entries.",
		"",
		"## REMOVED Requirements",
		"",
		"### Requirement: Legacy Mode",
		"",
		"## RENAMED Requirements",
		"- FROM: `### Requirement: Old`",
		"- TO: `### Requirement: New`",
		"",
		"```markdown",
		"## ADDED Requirements",
		"The sample SHALL remain code.",
		"```",
		"",
	}, "\n")

	th := newThemeByName("matte-industrial", true)
	out := newMDRenderer().render("specs/auth/spec.md", time.Time{}, src, 120, th, mdDocDelta)

	if strings.Contains(out, losPrefix) || strings.Contains(out, "\u200b") {
		t.Fatalf("sentinel marker leaked into delta spec render:\n%q", out)
	}

	addedRGB := fgRGBParam(th.added)
	modRGB := fgRGBParam(th.modified)
	remRGB := fgRGBParam(th.removed)
	renRGB := fgRGBParam(th.renamed)
	accentRGB := fgRGBParam(th.accent)

	lines := strings.Split(out, "\n")
	findLine := func(substr string) string {
		for _, l := range lines {
			if strings.Contains(ansi.Strip(l), substr) {
				return l
			}
		}
		return ""
	}

	// Verify all four delta headings use bold semantic colors (including ## prefix).
	deltaChecks := []struct {
		text string
		rgb  string
	}{
		{"## ADDED Requirements", addedRGB},
		{"## MODIFIED Requirements", modRGB},
		{"## REMOVED Requirements", remRGB},
		{"## RENAMED Requirements", renRGB},
	}
	for _, dc := range deltaChecks {
		line := findLine(dc.text)
		if line == "" {
			t.Fatalf("missing heading %q in output:\n%s", dc.text, ansi.Strip(out))
		}
		if !strings.Contains(line, dc.rgb) || !hasSGRParam(line, "1") {
			t.Errorf("delta heading %q missing bold semantic color (%s): %q", dc.text, dc.rgb, line)
		}
	}

	// Verify normative keywords highlighted with accent bold and trailing prose restores th.text.
	textRGB := fgRGBParam(th.text)
	normLine := findLine("enforce tokens")
	if !strings.Contains(normLine, accentRGB) || !hasSGRParam(normLine, "1") {
		t.Errorf("normative SHALL/MUST NOT line missing accent bold (%s): %q", accentRGB, normLine)
	}
	if _, afterShall, ok := strings.Cut(normLine, "SHALL"); !ok {
		t.Fatalf("missing SHALL in normative line: %q", normLine)
	} else if beforeEnforce, _, ok := strings.Cut(afterShall, "enforce tokens"); !ok || !strings.Contains(beforeEnforce, textRGB) {
		t.Errorf("prose after SHALL missing th.text color (%s): %q", textRGB, afterShall)
	}
	// Verify applySemanticMarkers itself restores th.text after losKwNormEnd/losKwScenEnd even without a subsequent SGR.
	rawKw := ansi.SetHyperlink(losKwNormStart, "id=1") + ansi.ResetHyperlink() + "SHALL" +
		ansi.SetHyperlink(losKwNormEnd, "id=2") + ansi.ResetHyperlink() + " bare tail"
	styledKw := applySemanticMarkers(rawKw, th, ansi.WcWidth)
	if _, after, ok := strings.Cut(styledKw, "SHALL"); !ok || !strings.Contains(after, textRGB) {
		t.Errorf("applySemanticMarkers did not restore th.text (%s) after keyword close: %q", textRGB, styledKw)
	}
	shallNotLine := findLine("skip audit entries")
	if !strings.Contains(shallNotLine, accentRGB) || !hasSGRParam(shallNotLine, "1") {
		t.Errorf("SHALL NOT line missing accent bold (%s): %q", accentRGB, shallNotLine)
	}

	// Verify inline code `SHALL` retains inline-code modified color (not overwritten by accent).
	inlineLine := findLine("stays code")
	if !strings.Contains(inlineLine, modRGB) {
		t.Errorf("inline code `SHALL` lost modified inline-code color (%s): %q", modRGB, inlineLine)
	}

	// Verify scenario keywords WHEN / AND / THEN (bold and list-start) use renamed bold.
	for _, sub := range []string{"valid token is sent", "account is active", "allow access", "unbolded list clause"} {
		line := findLine(sub)
		if !strings.Contains(line, renRGB) || !hasSGRParam(line, "1") {
			t.Errorf("scenario line %q missing renamed bold (%s): %q", sub, renRGB, line)
		}
	}

	// Verify fenced code block lines are NOT semantically recolored.
	fencedSample := findLine("The sample SHALL remain code")
	if fencedSample == "" {
		t.Fatalf("missing fenced sample line in output:\n%s", ansi.Strip(out))
	}
	if strings.Contains(fencedSample, accentRGB) {
		t.Errorf("fenced code SHALL was incorrectly highlighted with accent (%s): %q", accentRGB, fencedSample)
	}

	// Verify real link [SHALL docs](other.md) preserved intact.
	spans := renderedLinkSpans(out, ansi.WcWidth)
	foundLink := false
	for _, sp := range spans {
		if sp.target == "other.md" {
			foundLink = true
			break
		}
	}
	if !foundLink {
		t.Fatalf("link [SHALL docs](other.md) lost: spans=%#v", spans)
	}
}

func TestSemanticHighlightingPreservesOutlineSearchLinksAndCopy(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "openspec", "changes", "semantic-demo")
	tasksPath := filepath.Join(base, "tasks.md")
	deltaPath := filepath.Join(base, "specs", "auth", "spec.md")

	tasksSrc := strings.Join([]string{
		"# Tasks",
		"",
		"## 1. Core Work",
		"- [x] 1.1 Completed item with [design doc](design.md) and a wrapped tail phrase for search verification",
		"- [ ] 1.2 Pending follow-up item",
		"",
		"## 2. Finalization",
		"- [ ] 2.1 Ship release",
		"",
	}, "\n")
	deltaSrc := strings.Join([]string{
		"# Spec Delta",
		"",
		"## ADDED Requirements",
		"",
		"### Requirement: Token Refresh",
		"The client SHALL refresh tokens via [auth guide](guide.md) before expiry.",
		"",
		"#### Scenario: Expired token",
		"- **WHEN** the access token expires",
		"- **THEN** the client MUST request a new token",
		"",
		"## MODIFIED Requirements",
		"",
		"### Requirement: Session Timeout",
		"Sessions SHALL NOT remain active indefinitely.",
		"",
	}, "\n")

	snap := &spec.Snapshot{
		Exists: true,
		Changes: []spec.Change{{
			ID:  "semantic-demo",
			Dir: base,
			Artifacts: []spec.Artifact{
				{Kind: spec.KindDelta, Rel: "specs/auth/spec.md", Path: deltaPath, Content: deltaSrc},
				{Kind: spec.KindTasks, Rel: "tasks.md", Path: tasksPath, Content: tasksSrc},
			},
		}},
	}

	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m = step(t, m, loadedMsg{snap: snap})
	m = step(t, m, key("enter"))

	// 1. Delta spec tab: outline entries land on exact rendered rows, link span intact, copy clean.
	if m.tocKey == "" || len(m.tocEntries) < 3 {
		t.Fatalf("delta outline missing: key=%q entries=%#v", m.tocKey, m.tocEntries)
	}
	for _, item := range m.tocEntries {
		lineIdx := m.tocRows + item.target
		if lineIdx < m.tocRows || lineIdx >= len(m.docLines) {
			t.Fatalf("outline target out of range: %+v (len=%d)", item, len(m.docLines))
		}
		plain := ansi.Strip(m.docLines[lineIdx])
		if !strings.Contains(plain, item.entry.Name) {
			t.Errorf("delta TOC jump for %q landed on %q", item.entry.Name, plain)
		}
	}
	if len(m.docLinks) == 0 || m.docLinks[0].target != "guide.md" {
		t.Fatalf("delta spec link missing: %#v", m.docLinks)
	}
	sel := selection{active: true, anchor: docPos{0, 0}, head: docPos{len(m.docLines) - 1, 90}}
	copiedDelta := extractSelectionWithMethod(m.docLines, m.docRows, sel, m.widthMethod)
	if strings.Contains(copiedDelta, losPrefix) || strings.Contains(copiedDelta, "\u200b") || strings.Contains(copiedDelta, "\x1b") {
		t.Fatalf("delta copy contained hidden markers or escapes: %q", copiedDelta)
	}
	if !strings.Contains(copiedDelta, "SHALL refresh tokens") || !strings.Contains(copiedDelta, "MUST request a new token") {
		t.Fatalf("delta copy altered text: %q", copiedDelta)
	}

	// 2. Search across both delta spec (normative keyword phrase) and tasks.md (checked wrapped item).
	for _, q := range []string{"SHALL refresh tokens", "MUST request a new token", "Pending follow-up", "wrapped tail phrase"} {
		hits := searchRun(context.Background(), m.searchDocuments(), q, m.theme, m.widthMethod)
		if len(hits) != 1 {
			t.Fatalf("search %q: got %d hits (%+v), want 1", q, len(hits), hits)
		}
		m.openSearchResult(hits[0])
		m.syncMain()
		if _, ok := m.searchRange(); !ok {
			t.Fatalf("search %q failed to map highlight in rendered doc:\n%s", q, ansi.Strip(strings.Join(m.docLines, "\n")))
		}
	}

	// 3. On tasks.md now (from search), verify links, TOC, copy, and live theme switch.
	foundDesignLink := false
	for _, sp := range m.docLinks {
		if sp.target == "design.md" {
			foundDesignLink = true
		}
	}
	if !foundDesignLink {
		t.Fatalf("tasks.md link missing: %#v", m.docLinks)
	}
	m.applyTheme("gruvbox")
	m.syncMain()
	gruvboxAdded := fgRGBParam(m.theme.added)
	if !strings.Contains(strings.Join(m.docLines, "\n"), gruvboxAdded) {
		t.Fatalf("theme switch to gruvbox did not re-render tasks.md with gruvbox added color (%s)", gruvboxAdded)
	}
	if _, ok := m.searchRange(); !ok {
		t.Fatal("theme switch lost search highlight mapping on tasks.md")
	}

	// 4. Activity view uses unified activityMarkdownKind for tasks.md and delta specs.
	actTasks := activityEntry{
		key:      "act-tasks",
		source:   tasksPath,
		event:    spec.Event{Item: spec.ItemChange, ID: "semantic-demo", Rel: "tasks.md"},
		versions: []fileVersion{{num: 1, content: tasksSrc}},
	}
	m.syncMainActivity(actTasks, 0, 80, 20)
	actRendered := strings.Join(m.docLines, "\n")
	if !strings.Contains(ansi.Strip(actRendered), "✓ 1.1") || !strings.Contains(actRendered, gruvboxAdded) {
		t.Fatalf("activity tasks.md missing semantic green ✓:\n%s", ansi.Strip(actRendered))
	}

	// 5. Main spec (mdDocSpec) highlights normative/scenario keywords without treating ## Requirements as delta.
	mainSpecSrc := "## Purpose\nHandles tokens.\n\n## Requirements\n\n### Requirement: Validation\nThe service SHALL reject expired tokens.\n\n#### Scenario: Expired\n- **WHEN** expired\n- **THEN** reject\n"
	mainSpecOut := newMDRenderer().render("openspec/specs/auth/spec.md", time.Time{}, mainSpecSrc, 80, m.theme, mdDocSpec)
	if !strings.Contains(mainSpecOut, fgRGBParam(m.theme.accent)) || !strings.Contains(mainSpecOut, fgRGBParam(m.theme.renamed)) {
		t.Fatalf("main spec missing normative/scenario highlights: %q", mainSpecOut)
	}
	if strings.Contains(mainSpecOut, losPrefix) || strings.Contains(mainSpecOut, "\u200b") {
		t.Fatalf("main spec leaked sentinel markers: %q", mainSpecOut)
	}
}

func TestThemePickerLivePreviewUpdatesMarkdown(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	before := m.View().Content
	defaultAccent := fgRGBParam(newThemeByName(DefaultTheme, m.isDark).accent)
	matteAccent := fgRGBParam(newThemeByName("matte-industrial", m.isDark).accent)
	if !strings.Contains(before, defaultAccent) {
		t.Fatalf("expected initial view to use default accent %s", defaultAccent)
	}

	m = step(t, m, key("t"))
	m = step(t, m, key("j")) // preview matte-industrial
	previewDoc := strings.Join(m.docLines, "\n")
	if !strings.Contains(previewDoc, matteAccent) {
		t.Fatalf("Theme Picker live preview did not update Markdown with matte-industrial accent %s", matteAccent)
	}

	m = step(t, m, key("esc")) // cancel reverts to default
	revertedDoc := strings.Join(m.docLines, "\n")
	if !strings.Contains(revertedDoc, defaultAccent) || strings.Contains(revertedDoc, matteAccent) {
		t.Fatalf("Theme Picker cancel did not revert Markdown colors to default")
	}
}
