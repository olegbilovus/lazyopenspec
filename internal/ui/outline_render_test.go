package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestOutlineRows(t *testing.T) {
	src := "## Requirements\n\n### Requirement: **Repeated** 界界 long heading\n#### Scenario: a\n\n### Requirement: **Repeated** 界界 long heading\n#### Scenario: a\n"
	entries := spec.ParseOutline(src, false)
	renderer := newMDRenderer()
	th := newThemeByName(DefaultTheme, true)
	for _, width := range []int{24, 40, 80} {
		rows := renderer.outlineRows("test", time.Time{}, src, width, th, mdDocSpec, entries, ansi.WcWidth)
		actual := strings.Split(ansi.Strip(renderer.render("test", time.Time{}, src, width, th, mdDocSpec)), "\n")
		prev := -1
		for _, e := range entries {
			row, ok := rows[e.Line]
			if !ok || row <= prev || row >= len(actual) {
				t.Fatalf("width %d entry %#v rows %#v", width, e, rows)
			}
			if !strings.Contains(actual[row], map[string]string{"requirement": "Requirement:", "scenario": "Scenario:"}[e.Kind]) {
				t.Fatalf("width %d: row %d %q", width, row, actual[row])
			}
			prev = row
		}
		if strings.Contains(strings.Join(actual, "\n"), "toc://") || strings.Contains(strings.Join(actual, "\n"), "\u200b") {
			t.Fatal("marker leaked")
		}
	}
}

func TestOutlineRowsRename(t *testing.T) {
	src := "## RENAMED Requirements\n- FROM: `### Requirement: Old`\n- TO: `### Requirement: New`\n"
	entries := spec.ParseOutline(src, true)
	r := newMDRenderer()
	th := newThemeByName(DefaultTheme, true)
	rows := r.outlineRows("test", time.Time{}, src, 60, th, mdDocDelta, entries, ansi.WcWidth)
	actual := strings.Split(ansi.Strip(r.render("test", time.Time{}, src, 60, th, mdDocDelta)), "\n")
	if row, ok := rows[2]; !ok || !strings.Contains(actual[row], "FROM:") {
		t.Fatalf("rename rows: %#v", rows)
	}
}
