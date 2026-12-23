package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestMarkdownRendersTaskList(t *testing.T) {
	src := "## Tasks\n\n- [ ] Pending\n- [x] Done\n\n[section](#tasks)\n\n```html\n<input>\n```\n"
	got := ansi.Strip(newMDRenderer().render("tasks.md", time.Time{}, src, 80, "dark"))
	for _, want := range []string{"Tasks", "Pending", "Done", "section", "<input>"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in rendered output:\n%s", want, got)
		}
	}
	if strings.Count(got, "<input") != 1 {
		t.Errorf("task checkbox rendered as HTML:\n%s", got)
	}
}
