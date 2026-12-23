package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestWrapSessionPath(t *testing.T) {
	for _, tc := range []struct {
		path  string
		width int
		want  []string
	}{
		{"/home/user/project", 10, []string{"/home/", "user/", "project"}},
		{`C:\Users\name\project`, 10, []string{`C:\Users\`, `name\`, `project`}},
		{"/longcomponent/end", 6, []string{"/longc", "ompone", "nt/end"}},
		{`\\server\longcomponent\end`, 6, []string{`\\serv`, `er\lon`, `gcompo`, `nent\`, `end`}},
		{"/界/猫", 4, []string{"/界/", "猫"}},
	} {
		for _, wm := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
			got := wrapSessionPath(tc.path, tc.width, wm)
			if !slices.Equal(got, tc.want) {
				t.Errorf("path %q method %v: got %q, want %q", tc.path, wm, got, tc.want)
			}
			if strings.Join(got, "") != tc.path {
				t.Errorf("path was not preserved: %q", got)
			}
			for _, row := range got {
				if wm.StringWidth(row) > tc.width {
					t.Errorf("row %q exceeds width %d", row, tc.width)
				}
			}
		}
	}
}
