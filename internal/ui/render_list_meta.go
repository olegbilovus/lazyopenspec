package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func firstUpperInitial(id string) string {
	r, _ := utf8.DecodeRuneInString(id)
	if r == utf8.RuneError {
		return "?"
	}
	return string(unicode.ToUpper(r))
}

// changeRowRight is the "[BRK ]PDST ▰▰▱ 3/5" block on a change row.
func (m Model) changeRowRight(c spec.Change, w int) segments {
	th := m.theme
	var segs segments
	if c.Breaking {
		segs = append(segs, segment{th.errBold, "BRK "})
	}
	if len(c.ArtifactStatuses) > 0 {
		for _, status := range c.ArtifactStatuses {
			st := th.subtle
			switch status.State {
			case spec.StateDone:
				st = th.title
			case spec.StateReady:
				st = th.modSt
			}
			segs = append(segs, segment{st, firstUpperInitial(status.ID)})
		}
	} else {
		for _, k := range []struct {
			kind   spec.ArtifactKind
			letter string
		}{{spec.KindProposal, "P"}, {spec.KindDesign, "D"}, {spec.KindDelta, "S"}, {spec.KindTasks, "T"}} {
			st := th.subtle
			if c.Has(k.kind) {
				st = th.title
			}
			segs = append(segs, segment{st, k.letter})
		}
	}
	if w >= 36 {
		segs = append(segs, segment{lipgloss.NewStyle(), " "})
		bar := 5
		filled := 0
		if c.Tasks.Total > 0 {
			filled = c.Tasks.Done * bar / c.Tasks.Total
		}
		fill := th.title
		if c.Tasks.Complete() {
			fill = th.addSt
		}
		segs = append(segs, segment{fill, strings.Repeat("▰", filled)}, segment{th.subtle, strings.Repeat("▱", bar-filled)})
	}
	count := ""
	if c.Tasks.Total > 0 {
		count = fmt.Sprintf("%d/%d", c.Tasks.Done, c.Tasks.Total)
	}
	st := th.muted
	if c.Tasks.Complete() {
		st = th.addSt
	}
	segs = append(segs, segment{st, fmt.Sprintf(" %5s", count)})
	return segs
}

type segments []segment

func (s segments) Width() int {
	n := 0
	for _, seg := range s {
		n += lipgloss.Width(seg.s)
	}
	return n
}

func eventIcon(th theme, k spec.EventKind) (string, lipgloss.Style) {
	switch k {
	case spec.EventCreated:
		return "+", th.addSt
	case spec.EventProgress:
		return "▸", th.title
	case spec.EventArchived:
		return "✓", th.renSt
	case spec.EventRemoved:
		return "-", th.remSt
	default:
		return "~", th.modSt
	}
}

func (m Model) freshDot(t time.Time) string {
	if m.renderBefore(t.Add(warmWindow)) {
		return "● "
	}
	return "  "
}

func (m Model) freshStyle(t time.Time) lipgloss.Style {
	if m.renderBefore(t.Add(freshWindow)) {
		return m.theme.freshSt
	}
	return m.theme.warmSt
}

func (m Model) fileMark(path string) string {
	switch code, ok := m.fileSession(path).git.Dirty[path]; {
	case !ok:
		return ""
	case code == "??":
		return "+"
	default:
		return "M"
	}
}

// spread places left and right on one line of width w.
func spread(left, right string, w int) string {
	gap := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return ansi.Truncate(left, max(w-lipgloss.Width(right)-1, 0), "…") + " " + right
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) renderBefore(t time.Time) bool {
	if !m.now.Before(t) {
		return false
	}
	if timing := m.frameTiming; timing != nil && (timing.next.IsZero() || t.Before(timing.next)) {
		timing.next = t
	}
	return true
}

func (m Model) ageLabel(t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	d := m.now.Sub(t)
	switch {
	case d < 2*time.Second:
		m.renderBefore(t.Add(2 * time.Second))
		return "just now"
	case d < time.Minute:
		m.renderBefore(t.Add(d.Truncate(time.Second) + time.Second))
		return fmt.Sprintf("%ds ago", d/time.Second)
	case d < time.Hour:
		m.renderBefore(t.Add(d.Truncate(time.Minute) + time.Minute))
		return fmt.Sprintf("%dm ago", d/time.Minute)
	case d < 48*time.Hour:
		m.renderBefore(t.Add(d.Truncate(time.Hour) + time.Hour))
		return fmt.Sprintf("%dh ago", d/time.Hour)
	default:
		return t.Format("2006-01-02")
	}
}

func tildePath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if rel, err := filepath.Rel(home, p); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.Join("~", rel)
		}
	}
	return p
}
