package ui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestRenderYAMLPreservesTextAndUsesTheme(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want string
	}{
		{
			"schema: spec-driven\ncontext: |\n  hello 世界\nrules:\n  - 'quote' # comment\n",
			"schema: spec-driven\ncontext: |\n  hello 世界\nrules:\n  - 'quote' # comment\n",
		},
		{
			"malformed: [unterminated\n  something: \"unfinished",
			"malformed: [unterminated\n  something: \"unfinished",
		},
		{"no-newline: true", "no-newline: true"},
		{"crlf: value\r\nnext: 1\r\n", "crlf: value\nnext: 1\n"},
		{"", ""},
	} {
		got, _ := renderYAML(tc.src, 0, newThemeByName("default", true))
		if strings.Contains(got, "\r") {
			t.Errorf("carriage return leaked into rendered YAML: %q", got)
		}
		if plain := ansi.Strip(got); plain != tc.want {
			t.Errorf("text changed: got %q want %q", plain, tc.want)
		}
	}
	crlf := "schema: spec-driven\r\ncontext: test\r\n"
	if got, _ := renderYAML(crlf, 80, newTheme(true)); got == normalizeYAMLLineEndings(crlf) || strings.Contains(got, "\r") {
		t.Fatal("CRLF YAML was not highlighted cleanly")
	}
	src := "schema: spec-driven\n# comment\ncount: 2\n"
	dark, _ := renderYAML(src, 80, newThemeByName("default", true))
	light, _ := renderYAML(src, 80, newThemeByName("default", false))
	if dark == src || light == src || dark == light {
		t.Fatal("expected themed syntax colors")
	}
	unsafe := "key: value\x1b[31mred\x1b[0m\n"
	gotUnsafe, _ := renderYAML(unsafe, 80, newTheme(true))
	if strings.Contains(ansi.Strip(gotUnsafe), "\x1b") {
		t.Fatal("terminal escapes passed through")
	}
	var noColor bytes.Buffer
	writer := colorprofile.NewWriter(&noColor, []string{"TERM=xterm-256color", "NO_COLOR=1"})
	if _, err := writer.WriteString(dark); err != nil {
		t.Fatal(err)
	}
	if noColor.String() != src {
		t.Fatalf("NO_COLOR output %q", noColor.String())
	}
}

func TestRenderYAMLWrapsLongLinesAndJoinsSelection(t *testing.T) {
	longLine := "  This is a deliberately long line to check soft wrapping inside the main pane viewport."
	src := "context: |\n" + longLine + "\nshort: true\n"
	got, rows := renderYAML(src, 30, newTheme(true))
	lines := strings.Split(got, "\n")
	if len(lines) <= 4 {
		t.Fatalf("expected long line to wrap, got %d lines:\n%s", len(lines), ansi.Strip(got))
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w > 30 {
			t.Errorf("line %d width = %d > 30: %q", i, w, ansi.Strip(line))
		}
	}
	if !rows[2].cont {
		t.Fatalf("expected continuation metadata on wrapped row, got %+v", rows)
	}
	// Selecting across all wrapped rows of longLine must reconstruct the exact single line.
	endRow := 1
	for endRow+1 < len(rows) && rows[endRow+1].cont {
		endRow++
	}
	sel := selection{
		active: true,
		anchor: docPos{line: 1, col: 0},
		head:   docPos{line: endRow, col: ansi.StringWidth(lines[endRow]) - 1},
	}
	if extracted := extractSelection(lines, rows, sel); extracted != longLine {
		t.Fatalf("extracted wrapped YAML:\n got: %q\nwant: %q", extracted, longLine)
	}
}

func TestConfigSyntaxSelectionAndActivity(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	m = step(t, m, key("2"))
	next := cloneSnapshot(m.snap)
	c := *next.Config
	c.Content = "schema: spec-driven\ncontext: example\n"
	c.ModTime = c.ModTime.Add(time.Second)
	next.Config = &c
	m = step(t, m, loadedMsg{snap: next})
	live := strings.Join(m.docLines, "\n")
	if !strings.Contains(live, "\x1b[") || ansi.Strip(live) != c.Content {
		t.Fatalf("live YAML = %q", live)
	}
	selected := extractSelection(m.docLines, m.docRows, selection{active: true, anchor: docPos{line: 0, col: 0}, head: docPos{line: 0, col: 5}})
	if selected != "schema" {
		t.Fatalf("selected %q", selected)
	}
	m = step(t, m, key("4"))
	activity := strings.Join(m.docLines, "\n")
	if !m.fromActivity || !strings.Contains(activity, "\x1b[") || ansi.Strip(activity) != c.Content {
		t.Fatalf("activity YAML = %q", activity)
	}
	m.applyTheme("dracula")
	m.syncMain()
	if themed := strings.Join(m.docLines, "\n"); themed == activity || ansi.Strip(themed) != c.Content {
		t.Fatal("theme did not update Activity YAML")
	}
}

func TestYAMLColorsCases(t *testing.T) {
	for _, s := range []string{"schema: spec-driven\r\n# comment\r\nenabled: true\r\n", "\ufeffschema: spec-driven\r\n# comment\r\nenabled: true\r\n"} {
		got, _ := renderYAML(s, 80, newTheme(true))
		if !strings.Contains(got, "\x1b[38;") || strings.Contains(got, "\r") {
			t.Fatalf("bad color or CR: %q", got)
		}
	}
}

func TestYAMLBlockCRLFColor(t *testing.T) {
	s := "schema: spec-driven\r\ncontext: |\r\n  Project guidelines\r\nrules:\r\n  specs:\r\n    - Write clear requirements\r\nenabled: true\r\n# a comment\r\n"
	got, _ := renderYAML(s, 80, newTheme(true))
	want := normalizeYAMLLineEndings(s)
	if got == want || ansi.Strip(got) != want || strings.Contains(got, "\r") {
		t.Fatal("block YAML must be colored without changing logical text or leaking CR")
	}
}

func TestYAMLMixedNewlineColor(t *testing.T) {
	s := "schema: spec-driven\ncontext: |\n  Project guidelines\nrules:\n  specs:\n    - Write clear requirements\nenabled: true\n# a comment\r\n"
	got, _ := renderYAML(s, 80, newTheme(true))
	want := normalizeYAMLLineEndings(s)
	if got == want || ansi.Strip(got) != want || strings.Contains(got, "\r") {
		t.Fatal("mixed YAML must be colored without changing logical text or leaking CR")
	}
}

func TestConfigBlockYAMLRenderFrame(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	next := cloneSnapshot(m.snap)
	c := *next.Config
	c.Content = "schema: spec-driven\r\ncontext: |\r\n  Project guidelines with a very long line that should soft-wrap cleanly inside the main pane viewport instead of clipping.\r\nrules:\r\n  specs:\r\n    - Write clear requirements\r\nenabled: true\r\n# a comment\r\n"
	c.ModTime = c.ModTime.Add(time.Second)
	next.Config = &c
	m = step(t, m, loadedMsg{snap: next})
	m = step(t, m, key("2"))
	frame := m.View().Content
	plain := ansi.Strip(frame)
	if strings.Contains(frame, "\r") {
		t.Fatal("rendered frame contains raw CR")
	}
	if !strings.Contains(plain, "instead of clipping.") || !strings.Contains(frame, "\x1b[38;2;") {
		t.Fatalf("missing wrapped highlighted YAML in frame:\n%s", plain)
	}
	lines := strings.Split(plain, "\n")
	for i := 2; i < len(lines)-2; i++ {
		if w := ansi.StringWidth(lines[i]); w != 120 {
			t.Errorf("frame row %d width = %d, want 120: %q", i, w, lines[i])
		}
		if !strings.HasSuffix(lines[i], "│") {
			t.Errorf("frame row %d missing aligned right border: %q", i, lines[i])
		}
	}
}
