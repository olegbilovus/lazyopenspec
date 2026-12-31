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

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

type diffBase int

const (
	diffBaseHEAD diffBase = iota
	diffBaseSpec
	diffBaseBranch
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
	id            int
	root          string
	display       string
	group         string
	worktree      gitx.Worktree
	workspaceLink string
	discovered    bool

	focus          panelID
	lastList       panelID // list panel driving the main pane
	cursors        [numLists]int
	offsets        [numLists]int
	selected       [numLists]string // selected item ID per list, kept across reloads
	filters        [numLists]string
	filterCache    [numLists]filterIndexCache
	filterReveal   [numLists]string
	filterSaved    [numLists]string
	filterInput    textinput.Model
	filterEditing  bool
	filterBefore   string
	filterBeforeID string
	search         searchState
	sortRecent     bool
	follow         bool
	diffMode       bool
	diffTotal      bool
	diffBase       diffBase

	snap               *spec.Snapshot
	scanning           bool
	scanAt             time.Time
	scanRequested      bool // a focused or burst scan is waiting for a worker
	burstScheduled     bool // a follow-up scan is already scheduled for this session
	loading            bool
	reloadPending      bool // a manual reload was requested during a scan
	loadFailed         bool
	err                error
	git                gitx.Status
	dirtyDirs          map[string]string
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

	vp                viewport.Model
	tabs              map[string]string // target key -> selected tab key
	scroll            map[string]int    // content key -> remembered y offset
	mainKey           string            // identity of the content currently in vp
	viewKey           string            // target/tab/mode shown in vp, for scroll memory
	rawContent        string            // raw tab content last rendered into vp
	docLines          []string          // unhighlighted rendered lines currently in vp
	docRows           []rowMeta         // per-line selection metadata for docLines; nil unless vp shows a rendered diff
	docLinks          []linkSpan
	docLinkItems      []docLink
	docSource         string
	docMeta           docRenderMeta
	docSelectable     bool // whether vp currently shows selectable doc content
	navBack           []navLocation
	navForward        []navLocation
	pendingScroll     *int
	pendingAnchor     string
	sel               selection // active mouse drag selection in vp
	keySel            keyboardSelection
	diffs             map[string]diffMsg
	diffReq           map[string]bool
	branchBaselines   map[string]branchBaselineMsg
	branchBaselineReq map[string]bool
	branchBaselineGen int

	tocCollapsed        map[string]bool
	tocKey              string
	tocDefaultCollapsed bool
	tocFocused          bool
	tocSelected         int
	tocReturnY          int
	tocHasReturn        bool
	tocEntries          []tocItem
	tocRows             int
	tocPreviousRows     int
	tocPreviousEntries  []tocItem
	tocAnchors          []tocItem
	tocPreviousAnchors  []tocItem

	problemCursor     int            // selected row in the Problems tab
	problemFor        string         // target key problemCursor belongs to
	problemList       []spec.Problem // problems drawn in the Problems tab
	problemRows       []int          // document line -> index in problemList, -1 for none
	problemFirst      []int          // index in problemList -> first document line
	historyCursor     int            // selected row in the History tab
	historyFor        string         // target key historyCursor belongs to
	historySelectedID string         // archived change ID selected in the History tab
	historyRows       []int          // document line -> entry index, -1 for none
	historyFirst      []int          // entry index -> first document line
	conflictTab       tab
	conflictTabFor    string
}

func newSessionState(id int, target SessionTarget, follow bool, now time.Time) *sessionState {
	vp := viewport.New()
	vp.MouseWheelEnabled = false // the root model routes wheel events
	display := target.Display
	if display == "" {
		display = target.Root
	}
	return &sessionState{
		id:                id,
		root:              target.Root,
		display:           display,
		follow:            follow,
		lastViewedAt:      now,
		vp:                vp,
		tabs:              map[string]string{},
		scroll:            map[string]int{},
		diffs:             map[string]diffMsg{},
		diffReq:           map[string]bool{},
		branchBaselines:   map[string]branchBaselineMsg{},
		branchBaselineReq: map[string]bool{},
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
	m.resizingSplit = false
	if m.showThemes {
		m.closeThemesOverlay(true)
	}
	m.showHelp = false
	m.showLinks = false
	m.showSessions = true
	m.addingSession = false
	m.sessionInputErr = ""
	m.resetSessionTabCompletion()
	m.sessionInput.Blur()
	m.sessionCursor = m.active
	m.sessionOffset = 0
	m.clampSessionCursor()
}

func (m *Model) closeSessionsOverlay() {
	m.showSessions = false
	m.addingSession = false
	m.sessionInputErr = ""
	m.resetSessionTabCompletion()
	m.sessionInput.Blur()
}

func (m *Model) resetSessionTabCompletion() {
	m.sessionTabMatches = nil
	m.sessionTabIdx = 0
}

func (m *Model) switchSession(idx int) {
	if idx < 0 || idx >= len(m.sessions) {
		return
	}
	m.showLinks = false
	if m.sessionState != nil {
		m.sessionState.lastViewedAt = m.now
	}
	m.active = idx
	m.sessionState = m.sessions[idx]
	m.filterCache = [numLists]filterIndexCache{}
	m.sessionState.unreadCount = 0
	m.sessionState.lastViewedAt = m.now
	m.mainKey = ""
	m.rebuildRepositoryView()
	m.focusWorktreeItems()
	m.clampAll()
}

func (m *Model) removeSession(idx int) {
	if len(m.sessions) <= 1 || idx < 0 || idx >= len(m.sessions) {
		return
	}
	m.closedWorktrees[normRootKey(m.sessions[idx].root)] = true
	m.dropSession(idx)
}

func (m *Model) dropSession(idx int) {
	m.showLinks = false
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
	m.rebuildRepositoryView()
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

func dirCompletionSeparator(raw string) string {
	if raw == "~" {
		return "/"
	}
	if idx := strings.LastIndexAny(raw, `/\`); idx >= 0 {
		return raw[idx : idx+1]
	}
	return string(filepath.Separator)
}

func completeDirectoryCandidates(raw string) []string {
	var displayDir, prefix, fsDir string
	switch {
	case raw == "":
		fsDir = "."
	case raw == "~":
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return nil
		}
		displayDir = "~/"
		fsDir = home
	default:
		if idx := strings.LastIndexAny(raw, `/\`); idx >= 0 {
			displayDir = raw[:idx+1]
			prefix = raw[idx+1:]
			if displayDir == "~/" || displayDir == `~\` {
				home, err := os.UserHomeDir()
				if err != nil || home == "" {
					return nil
				}
				fsDir = home
			} else if strings.HasPrefix(displayDir, "~/") || strings.HasPrefix(displayDir, `~\`) {
				home, err := os.UserHomeDir()
				if err != nil || home == "" {
					return nil
				}
				fsDir = filepath.Join(home, displayDir[2:])
			} else {
				fsDir = displayDir
			}
		} else {
			prefix = raw
			fsDir = "."
		}
	}

	entries, err := os.ReadDir(fsDir)
	if err != nil {
		return nil
	}
	caseInsensitive := runtime.GOOS == "windows" || runtime.GOOS == "darwin"
	lowerPrefix := strings.ToLower(prefix)
	includeHidden := strings.HasPrefix(prefix, ".")

	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") && !includeHidden {
			continue
		}
		if caseInsensitive {
			if !strings.HasPrefix(strings.ToLower(name), lowerPrefix) {
				continue
			}
		} else if !strings.HasPrefix(name, prefix) {
			continue
		}
		isDir := entry.IsDir()
		if !isDir && entry.Type()&os.ModeSymlink != 0 {
			if info, statErr := os.Stat(filepath.Join(fsDir, name)); statErr == nil && info.IsDir() {
				isDir = true
			}
		}
		if !isDir {
			continue
		}
		names = append(names, name)
	}
	slices.Sort(names)
	if len(names) == 0 {
		return nil
	}
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = displayDir + name
	}
	return out
}

func (m *Model) completeSessionInput(reverse bool) {
	m.sessionInputErr = ""
	if len(m.sessionTabMatches) == 0 {
		raw := m.sessionInput.Value()
		matches := completeDirectoryCandidates(raw)
		if len(matches) == 0 {
			return
		}
		if len(matches) == 1 {
			sep := dirCompletionSeparator(raw)
			m.sessionInput.SetValue(matches[0] + sep)
			m.sessionInput.CursorEnd()
			return
		}
		m.sessionTabMatches = matches
		if reverse {
			m.sessionTabIdx = len(matches) - 1
		} else {
			m.sessionTabIdx = 0
		}
		m.sessionInput.SetValue(matches[m.sessionTabIdx])
		m.sessionInput.CursorEnd()
		return
	}
	n := len(m.sessionTabMatches)
	if reverse {
		m.sessionTabIdx = (m.sessionTabIdx - 1 + n) % n
	} else {
		m.sessionTabIdx = (m.sessionTabIdx + 1) % n
	}
	m.sessionInput.SetValue(m.sessionTabMatches[m.sessionTabIdx])
	m.sessionInput.CursorEnd()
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
	delete(m.closedWorktrees, key)
	for i, s := range m.sessions {
		if normRootKey(s.root) == key {
			s.discovered = false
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
	return tea.Batch(m.loadCmd(s, false), m.refreshGitFor(s)), nil
}

// reconcileWorkspaceLinks registers existing linked repositories declared in a
// workspace's .openspec-workspace/view.yaml as independent sessions in x,
// deduplicating by resolved root and respecting manual d dismissal.
func (m *Model) reconcileWorkspaceLinks(source *sessionState, ws *spec.WorkspaceInfo) []tea.Cmd {
	if ws == nil || len(ws.Links) == 0 {
		return nil
	}
	var cmds []tea.Cmd
	for _, lk := range ws.Links {
		if lk.Path == "" {
			continue
		}
		fi, err := os.Stat(lk.Path)
		if err != nil || !fi.IsDir() {
			continue
		}
		root, err := spec.FindRoot(lk.Path)
		if err != nil {
			continue
		}
		key := normRootKey(root)
		if m.closedWorktrees[key] {
			continue
		}
		exists := false
		for _, other := range m.sessions {
			if normRootKey(other.root) == key {
				if other != source && other.workspaceLink == "" {
					other.workspaceLink = lk.Name
				}
				exists = true
				break
			}
		}
		if exists {
			continue
		}
		m.nextSessionID++
		ns := newSessionState(m.nextSessionID, SessionTarget{
			Root:    root,
			Display: spec.DisplayRoot(lk.Path, root),
		}, m.opts.Follow, m.now)
		ns.workspaceLink = lk.Name
		ns.discovered = true
		m.sessions = append(m.sessions, ns)
		cmds = append(cmds, m.loadCmd(ns, false), m.refreshGitFor(ns))
	}
	if len(cmds) > 0 {
		m.clampSessionCursor()
	}
	return cmds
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
	desired := max(len(m.sessionRows(max(mw-2, 1)))+extra, 8)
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
	rows := m.sessionRows(max(m.sessionModalRect().w-2, 1))
	first := slices.IndexFunc(rows, func(row sessionRow) bool { return row.session == m.sessionCursor })
	last := first
	for last >= 0 && last+1 < len(rows) && rows[last+1].session == m.sessionCursor {
		last++
	}
	if last < m.sessionOffset {
		m.sessionOffset = first
	} else if first >= m.sessionOffset+h {
		m.sessionOffset = first - h + 1
	}
	m.sessionOffset = clamp(m.sessionOffset, 0, max(len(rows)-h, 0))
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
			m.resetSessionTabCompletion()
			m.sessionInput.Blur()
			m.clampSessionCursor()
			return nil
		case "tab", "shift+tab":
			m.completeSessionInput(key == "shift+tab")
			return nil
		case "enter":
			m.resetSessionTabCompletion()
			cmd, err := m.addSessionPath(m.sessionInput.Value())
			if err != nil {
				m.sessionInputErr = err.Error()
				return nil
			}
			return cmd
		}
		var cmd tea.Cmd
		m.sessionInput, cmd = m.sessionInput.Update(msg)
		m.resetSessionTabCompletion()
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
	case "J", "ctrl+d", "pgdown":
		m.scrollSessionLines(max(m.sessionListHeight()/2, 1))
	case "K", "ctrl+u", "pgup":
		m.scrollSessionLines(-max(m.sessionListHeight()/2, 1))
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
		m.resetSessionTabCompletion()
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
	rows := m.sessionRows(max(r.w-2, 1))
	if idx := m.sessionOffset + row; idx >= 0 && idx < len(rows) {
		m.switchSession(rows[idx].session)
		m.closeSessionsOverlay()
	}
}

func (m *Model) handleSessionWheel(delta int) {
	if m.addingSession {
		return
	}
	m.scrollSessionLines(delta)
}

func (m *Model) scrollSessionLines(delta int) {
	rows := m.sessionRows(max(m.sessionModalRect().w-2, 1))
	h := m.sessionListHeight()
	m.sessionOffset = clamp(m.sessionOffset+delta, 0, max(len(rows)-h, 0))
	visible := rows[m.sessionOffset:min(len(rows), m.sessionOffset+h)]
	if len(visible) > 0 && !slices.ContainsFunc(visible, func(row sessionRow) bool { return row.session == m.sessionCursor }) {
		m.sessionCursor = visible[0].session
		if delta < 0 {
			m.sessionCursor = visible[len(visible)-1].session
		}
	}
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
	items := m.sessionRows(max(w, 1))
	for i := m.sessionOffset; i < min(len(items), m.sessionOffset+listH); i++ {
		rows = append(rows, items[i].content)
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
			hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
			tabHint := hint("tab", "complete")
			addHint := hint("enter", "add & switch")
			cancelHint := hint("esc", "cancel")
			full := []string{tabHint, addHint, cancelHint}
			if len(m.sessionTabMatches) > 1 {
				countHint := th.muted.Render(fmt.Sprintf("(%d/%d)", m.sessionTabIdx+1, len(m.sessionTabMatches)))
				full = []string{tabHint, countHint, addHint, cancelHint}
			}
			rows = append(rows, fitModalHints(
				full,
				[]string{addHint, tabHint},
				cancelHint,
				w,
			))
		}
	} else {
		rows = append(rows, "")
		hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
		anchor := hint("esc/x", "close")
		full := []string{
			hint("j/k", "move"),
			hint("PgUp/PgDn", "scroll"),
			hint("enter/click", "switch"),
			hint("1-9", "jump"),
			hint("a", "add dir"),
		}
		priority := []string{
			hint("enter", "switch"),
			hint("a", "add dir"),
		}
		if len(m.sessions) > 1 {
			closeHint := hint("d", "close")
			full = append(full, closeHint)
			priority = append(priority, closeHint)
		}
		full = append(full, anchor)
		priority = append(priority,
			hint("j/k", "move"),
			hint("1-9", "jump"),
			hint("PgUp/PgDn", "scroll"),
		)
		rows = append(rows, fitModalHints(full, priority, anchor, w))
	}

	if len(rows) > h {
		rows = rows[:h]
	}
	return m.box(title, footer, strings.Join(rows, "\n"), r.w, r.h, true)
}
