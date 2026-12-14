package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// SessionTarget describes one repository directory to track in a session.
type SessionTarget struct {
	Root    string // repository root, symlinks resolved
	Display string // root as the user typed it, for display
}

// sessionState holds all per-directory state for one tracked session.
// Model embeds the active *sessionState so existing field accesses continue to
// target the currently viewed repository seamlessly.
type sessionState struct {
	id      int
	root    string
	display string

	focus      panelID
	lastList   panelID // list panel driving the main pane
	cursors    [numLists]int
	offsets    [numLists]int
	selected   [numLists]string // selected item ID per list, kept across reloads
	sortRecent bool
	follow     bool
	diffMode   bool
	diffTotal  bool

	snap               *spec.Snapshot
	fp                 spec.Fingerprint
	scanning           bool
	loading            bool
	err                error
	git                gitx.Status
	gitAt              time.Time
	gitBusy            bool            // a git read is in flight
	gitAgain           bool            // another read was requested while busy
	activity           []activityEntry // newest first, grouped by file
	activitySeq        int
	expandedActivity   string        // key of currently expanded Activity file entry
	fromActivity       bool          // main pane is showing a captured Activity version
	activeActivity     activityRowID // entry + version shown when fromActivity is true
	lastSeen           time.Time     // time of the most recent live event
	lastViewedAt       time.Time
	unreadCount        int
	lastActivityAt     time.Time
	lastActivityDetail string

	vp            viewport.Model
	tabs          map[string]string // target key -> selected tab key
	scroll        map[string]int    // content key -> remembered y offset
	mainKey       string            // identity of the content currently in vp
	viewKey       string            // target/tab/mode shown in vp, for scroll memory
	rawContent    string            // raw tab content last rendered into vp
	docLines      []string          // unhighlighted rendered lines currently in vp
	docRows       []rowMeta         // per-line selection metadata for docLines; nil unless vp shows a rendered diff
	docSelectable bool              // whether vp currently shows selectable doc content
	sel           selection         // active mouse drag selection in vp
	diffs         map[string]diffMsg
	diffReq       map[string]bool

	problemCursor int            // selected row in the Problems tab
	problemFor    string         // target key problemCursor belongs to
	problemList   []spec.Problem // problems drawn in the Problems tab
	problemRows   []int          // document line -> index in problemList, -1 for none
	problemFirst  []int          // index in problemList -> first document line
}

func newSessionState(id int, target SessionTarget, follow bool, now time.Time) *sessionState {
	vp := viewport.New()
	vp.MouseWheelEnabled = false // the root model routes wheel events
	display := target.Display
	if display == "" {
		display = target.Root
	}
	return &sessionState{
		id:           id,
		root:         target.Root,
		display:      display,
		follow:       follow,
		lastViewedAt: now,
		vp:           vp,
		tabs:         map[string]string{},
		scroll:       map[string]int{},
		diffs:        map[string]diffMsg{},
		diffReq:      map[string]bool{},
	}
}

func newSessionInput() textinput.Model {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = "~/path/to/repo"
	ti.CharLimit = 512
	return ti
}

func normRootKey(root string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(root)
	}
	return root
}

func (m Model) sessionByID(id int) *sessionState {
	if id == 0 {
		return m.sessionState
	}
	for _, s := range m.sessions {
		if s.id == id {
			return s
		}
	}
	return nil
}

func (m Model) otherUnreadCount() int {
	total := 0
	for i, s := range m.sessions {
		if i != m.active {
			total += s.unreadCount
		}
	}
	return total
}

func (m *Model) openSessionsOverlay() {
	if m.showThemes {
		m.closeThemesOverlay(true)
	}
	m.showHelp = false
	m.showSessions = true
	m.addingSession = false
	m.sessionInputErr = ""
	m.sessionInput.Blur()
	m.sessionCursor = m.active
	m.clampSessionCursor()
}

func (m *Model) closeSessionsOverlay() {
	m.showSessions = false
	m.addingSession = false
	m.sessionInputErr = ""
	m.sessionInput.Blur()
}

func (m *Model) switchSession(idx int) {
	if idx < 0 || idx >= len(m.sessions) {
		return
	}
	if m.sessionState != nil {
		m.sessionState.lastViewedAt = m.now
	}
	m.active = idx
	m.sessionState = m.sessions[idx]
	m.sessionState.unreadCount = 0
	m.sessionState.lastViewedAt = m.now
	m.mainKey = ""
	m.clampAll()
}

func (m *Model) removeSession(idx int) {
	if len(m.sessions) <= 1 || idx < 0 || idx >= len(m.sessions) {
		return
	}
	m.sessions = slices.Delete(m.sessions, idx, idx+1)
	switch {
	case idx < m.active:
		m.active--
	case idx == m.active:
		if m.active >= len(m.sessions) {
			m.active = len(m.sessions) - 1
		}
		m.sessionState = m.sessions[m.active]
		m.sessionState.unreadCount = 0
		m.sessionState.lastViewedAt = m.now
		m.mainKey = ""
	}
	m.sessionCursor = clamp(m.sessionCursor, 0, len(m.sessions)-1)
	m.clampSessionCursor()
	m.clampAll()
}

func expandUserPath(raw string) string {
	p := strings.TrimSpace(raw)
	p = strings.Trim(p, `"'`)
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if p == "~" {
				return home
			}
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func (m *Model) addSessionPath(raw string) (tea.Cmd, error) {
	p := expandUserPath(raw)
	if p == "" {
		return nil, fmt.Errorf("enter a directory path")
	}
	fi, err := os.Stat(p)
	if err != nil {
		return nil, fmt.Errorf("path not found: %s", p)
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", p)
	}
	root, err := spec.FindRoot(p)
	if err != nil {
		return nil, err
	}
	key := normRootKey(root)
	for i, s := range m.sessions {
		if normRootKey(s.root) == key {
			m.switchSession(i)
			m.closeSessionsOverlay()
			return nil, nil
		}
	}
	m.nextSessionID++
	s := newSessionState(m.nextSessionID, SessionTarget{
		Root:    root,
		Display: spec.DisplayRoot(p, root),
	}, m.opts.Follow, m.now)
	m.sessions = append(m.sessions, s)
	m.switchSession(len(m.sessions) - 1)
	m.closeSessionsOverlay()
	s.scanning = true
	return tea.Batch(m.scanCmd(s), m.refreshGitFor(s)), nil
}

func (m Model) sessionModalRect() rect {
	g := m.geometry()
	mw := min(104, g.body.w)
	if g.body.w > 8 {
		mw = min(104, g.body.w-4)
	}
	extra := 5 // top border + leading blank + trailing blank + hint + bottom border
	if m.addingSession {
		extra = 6 // + add input line
	}
	desired := max(len(m.sessions)+extra, 8)
	maxH := g.body.h
	if g.body.h > 4 {
		maxH = g.body.h - 2
	}
	mh := min(desired, maxH)
	mx := g.body.x + max((g.body.w-mw)/2, 0)
	my := g.body.y + max((g.body.h-mh)/2, 0)
	return rect{x: mx, y: my, w: mw, h: mh}
}

func (m Model) sessionListHeight() int {
	r := m.sessionModalRect()
	h := max(r.h-2, 0)
	reserved := 3 // leading blank + trailing blank + footer hint
	if m.addingSession {
		reserved = 4 // leading blank + blank + add input + status/hint
	}
	return max(h-reserved, 1)
}

func (m *Model) clampSessionCursor() {
	n := len(m.sessions)
	if n == 0 {
		m.sessionCursor, m.sessionOffset = 0, 0
		return
	}
	m.sessionCursor = clamp(m.sessionCursor, 0, n-1)
	h := m.sessionListHeight()
	if m.sessionCursor < m.sessionOffset {
		m.sessionOffset = m.sessionCursor
	}
	if h > 0 && m.sessionCursor >= m.sessionOffset+h {
		m.sessionOffset = m.sessionCursor - h + 1
	}
	m.sessionOffset = clamp(m.sessionOffset, 0, max(n-h, 0))
}

func (m *Model) handleSessionKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if m.addingSession {
		switch key {
		case "ctrl+c":
			return tea.Quit
		case "esc":
			m.addingSession = false
			m.sessionInputErr = ""
			m.sessionInput.Blur()
			m.clampSessionCursor()
			return nil
		case "enter":
			cmd, err := m.addSessionPath(m.sessionInput.Value())
			if err != nil {
				m.sessionInputErr = err.Error()
				return nil
			}
			return cmd
		}
		var cmd tea.Cmd
		m.sessionInput, cmd = m.sessionInput.Update(msg)
		m.sessionInputErr = ""
		return cmd
	}

	switch key {
	case "q", "ctrl+c":
		return tea.Quit
	case "esc", "x":
		m.closeSessionsOverlay()
	case "j", "down":
		m.sessionCursor++
		m.clampSessionCursor()
	case "k", "up":
		m.sessionCursor--
		m.clampSessionCursor()
	case "g", "home":
		m.sessionCursor = 0
		m.clampSessionCursor()
	case "G", "end":
		m.sessionCursor = max(len(m.sessions)-1, 0)
		m.clampSessionCursor()
	case "enter", "l", "right":
		m.switchSession(m.sessionCursor)
		m.closeSessionsOverlay()
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		idx := int(key[0] - '1')
		if idx < len(m.sessions) {
			m.switchSession(idx)
			m.closeSessionsOverlay()
		}
	case "a":
		m.addingSession = true
		m.sessionInputErr = ""
		m.sessionInput.SetValue("")
		m.clampSessionCursor()
		return m.sessionInput.Focus()
	case "d", "delete", "backspace":
		m.removeSession(m.sessionCursor)
	}
	return nil
}

func (m *Model) handleSessionClick(mouse tea.Mouse) {
	r := m.sessionModalRect()
	if !r.contains(mouse.X, mouse.Y) {
		m.closeSessionsOverlay()
		return
	}
	if m.addingSession {
		return
	}
	row := mouse.Y - (r.y + 2) // top border + leading blank row
	if row < 0 || row >= m.sessionListHeight() {
		return
	}
	if idx := m.sessionOffset + row; idx >= 0 && idx < len(m.sessions) {
		m.switchSession(idx)
		m.closeSessionsOverlay()
	}
}

func (m *Model) handleSessionWheel(delta int) {
	if m.addingSession {
		return
	}
	m.sessionCursor += delta
	m.clampSessionCursor()
}

func (m Model) renderSessionsOverlay(r rect) string {
	th := m.theme
	w := max(r.w-2, 0)
	h := max(r.h-2, 0)
	title := th.title.Render(fmt.Sprintf("Sessions (%d)", len(m.sessions)))
	footer := ""
	if len(m.sessions) > 0 {
		footer = th.muted.Render(fmt.Sprintf("%d of %d", m.sessionCursor+1, len(m.sessions)))
	}

	listH := m.sessionListHeight()
	rows := []string{""}
	end := min(len(m.sessions), m.sessionOffset+listH)
	for i := m.sessionOffset; i < end; i++ {
		rows = append(rows, m.renderSessionRow(i, w))
	}
	for len(rows) < listH+1 {
		rows = append(rows, "")
	}

	if m.addingSession {
		rows = append(rows, "")
		prompt := "  " + th.key.Render("Add directory: ")
		inputW := max(w-lipgloss.Width(prompt)-2, 8)
		ti := m.sessionInput
		ti.SetWidth(inputW)
		rows = append(rows, prompt+ti.View())
		if m.sessionInputErr != "" {
			rows = append(rows, "  "+th.remSt.Render(m.sessionInputErr))
		} else {
			rows = append(rows, "  "+th.subtle.Render("enter add & switch   esc cancel"))
		}
	} else {
		rows = append(rows, "")
		hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
		hints := []string{
			hint("j/k", "move"),
			hint("enter/click", "switch"),
			hint("1-9", "jump"),
			hint("a", "add dir"),
		}
		if len(m.sessions) > 1 {
			hints = append(hints, hint("d", "close"))
		}
		hints = append(hints, hint("esc/x", "close"))
		rows = append(rows, "  "+strings.Join(hints, "  "))
	}

	if len(rows) > h {
		rows = rows[:h]
	}
	return box(th, title, footer, strings.Join(rows, "\n"), r.w, r.h, true)
}

func (m Model) renderSessionRow(i, w int) string {
	th := m.theme
	s := m.sessions[i]
	sel := i == m.sessionCursor
	pt := &painter{bg: sel, th: th, w: w}

	cursor := " "
	if sel {
		cursor = "▌"
	}
	pt.put(lipgloss.NewStyle().Foreground(th.accent), cursor)

	switch {
	case i == m.active:
		pt.put(th.title, "* ")
	case s.unreadCount > 0:
		pt.put(th.freshSt, "● ")
	default:
		pt.put(th.subtle, "  ")
	}

	numLabel := "   "
	if i < 9 {
		numLabel = fmt.Sprintf("%d. ", i+1)
	}
	pt.put(th.muted, numLabel)

	name := filepath.Base(s.display)
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = s.display
	}
	nameSt := th.bold
	if sel {
		nameSt = lipgloss.NewStyle().Foreground(th.accent).Bold(true)
	}

	var right segments
	if s.snap == nil {
		right = append(right, segment{th.subtle, "loading…"})
	} else {
		right = append(right, segment{th.muted, fmt.Sprintf("%d active", len(s.snap.Changes))})
	}
	if i == m.active {
		right = append(right, segment{th.title, "  viewing"})
	} else if s.unreadCount > 0 {
		right = append(right, segment{th.freshSt, fmt.Sprintf("  +%d new", s.unreadCount)})
	}

	lastAt := s.lastActivityAt
	lastDetail := s.lastActivityDetail
	if lastAt.IsZero() && s.snap != nil {
		for _, c := range s.snap.Changes {
			if c.ModTime.After(lastAt) {
				lastAt = c.ModTime
			}
		}
	}
	if !lastAt.IsZero() {
		tsSt := th.muted
		if m.now.Sub(lastAt) < freshWindow {
			tsSt = th.freshSt
		}
		if lastDetail != "" && w >= 72 {
			detail := ansi.Truncate(lastDetail, 24, "…")
			right = append(right, segment{th.muted, "  " + detail})
		}
		right = append(right, segment{tsSt, "  " + ago(m.now, lastAt)})
	} else if s.snap != nil {
		right = append(right, segment{th.subtle, "  no edits yet"})
	}
	right = append(right, segment{lipgloss.NewStyle(), " "})

	used := 6 // cursor(1) + icon(2) + num(3)
	rightW := right.Width()
	avail := max(w-used-rightW-1, 1)
	pathStr := tildePath(s.display)
	nameW := lipgloss.Width(name)
	if avail > nameW+4 && pathStr != name {
		pt.put(nameSt, name)
		pt.put(th.muted, "  "+ansi.Truncate(pathStr, avail-nameW-2, "…"))
		used += nameW + 2 + lipgloss.Width(ansi.Truncate(pathStr, avail-nameW-2, "…"))
	} else {
		trunc := ansi.Truncate(name, avail, "…")
		pt.put(nameSt, trunc)
		used += lipgloss.Width(trunc)
	}
	pt.put(lipgloss.NewStyle(), strings.Repeat(" ", max(w-used-rightW, 1)))
	for _, seg := range right {
		pt.put(seg.st, seg.s)
	}
	return pt.String()
}
