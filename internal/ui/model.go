// Package ui is the Bubble Tea front end for lazyopenspec.
package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

type panelID int

const (
	panelChanges panelID = iota
	panelSpecs
	panelArchive
	panelActivity
	panelMain

	numLists = 4
)

var panelTitles = [numLists]string{"Changes", "Specs", "Archive", "Activity"}

const (
	maxEvents   = 500
	gitEvery    = 5 * time.Second
	freshWindow = 15 * time.Second
	warmWindow  = 2 * time.Minute
	scrollStep  = 3
)

// Options configure the UI.
type Options struct {
	Root     string          // repository root, symlinks resolved (used when Sessions is empty)
	Display  string          // root as the user typed it, for the header
	Sessions []SessionTarget // initial directory sessions; falls back to Root/Display
	Interval time.Duration   // positive for a fixed cadence, zero for adaptive polling
	Follow   bool
	Portrait PortraitMode // stack panels above the main pane: auto, always, never
	Theme    string       // color theme name (default: "default")
}

type (
	pollMsg      time.Time
	burstPollMsg struct{ sessionID int }
	loadedMsg    struct {
		sessionID int
		startedAt time.Time
		snap      *spec.Snapshot
		err       error
	}
	gitMsg struct {
		sessionID int
		status    gitx.Status
		worktrees gitx.Worktrees
	}
	diffMsg struct {
		sessionID int
		path      string
		key       string // path + mtime + git status the diff was taken at
		text      string
		err       error
	}
	editorDoneMsg struct{ err error }
	copyExpireMsg struct{ seq int }
)

// Model is the root Bubble Tea model.
type Model struct {
	*sessionState

	opts            Options
	adaptivePoll    bool
	probeSlot       chan struct{}
	backgroundSlots chan struct{}
	theme           theme
	themeName       string
	isDark          bool

	width, height int
	zoom          bool
	showHelp      bool
	helpOffset    int
	showThemes    bool
	themeCursor   int
	themeOffset   int
	prevTheme     string
	portraitMode  PortraitMode

	sessions        []*sessionState
	active          int
	nextSessionID   int
	showSessions    bool
	sessionCursor   int
	sessionOffset   int
	addingSession   bool
	sessionInput    textinput.Model
	sessionInputErr string
	closedWorktrees map[string]bool
	repositoryView  *repositoryView
	viewIndex       snapshotViewIndex
	analysis        conflictAnalysisState
	conflictCount   int
	conflictsByItem map[string][]spec.Conflict

	now           time.Time
	canEdit       bool
	copyClipboard func(string) tea.Cmd
	copyNotice    string
	copyUntil     time.Time
	copySeq       int
	renderer      *mdRenderer
	frameTiming   *frameTiming // set only on the copy used to render a frame
}

// New constructs the root model.
func New(opts Options) Model {
	adaptive := opts.Interval <= 0
	if adaptive {
		opts.Interval = DefaultPollInterval
	}
	now := time.Now()
	targets := opts.Sessions
	if len(targets) == 0 {
		targets = []SessionTarget{{Root: opts.Root, Display: opts.Display}}
	}
	sessions := make([]*sessionState, 0, len(targets))
	nextID := 0
	for _, t := range targets {
		nextID++
		sessions = append(sessions, newSessionState(nextID, t, opts.Follow, now))
	}
	themeName, ok := NormalizeTheme(opts.Theme)
	if !ok {
		themeName = DefaultTheme
	}
	_, canEdit := resolveEditor()
	return Model{
		sessionState:    sessions[0],
		opts:            opts,
		adaptivePoll:    adaptive,
		probeSlot:       make(chan struct{}, 1),
		backgroundSlots: make(chan struct{}, backgroundScanWorkers),
		theme:           newThemeByName(themeName, true),
		themeName:       themeName,
		isDark:          true,
		portraitMode:    opts.Portrait,
		sessions:        sessions,
		active:          0,
		nextSessionID:   nextID,
		sessionInput:    newSessionInput(),
		closedWorktrees: make(map[string]bool),
		now:             now,
		canEdit:         canEdit,
		copyClipboard:   copyToClipboardCmd,
		renderer:        newMDRenderer(),
	}
}

// Init starts the first scan for every session and starts the global poll loop.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor, m.pollCmd()}
	for _, s := range m.sessions {
		cmds = append(cmds, m.loadCmd(s, false), m.refreshGitFor(s))
	}
	return tea.Batch(cmds...)
}

func (m Model) loadCmd(s *sessionState, force bool) tea.Cmd {
	force = force || s.reloadPending
	if s.scanning {
		s.reloadPending = force
		return nil
	}
	var slot chan struct{}
	if m.adaptivePoll && s != m.sessionState {
		select {
		case m.backgroundSlots <- struct{}{}:
			slot = m.backgroundSlots
		default:
			s.reloadPending = force
			return nil
		}
	}
	s.reloadPending, s.scanRequested = false, false
	s.scanning = true
	s.scanAt = time.Now()
	s.loading = force || s.snap == nil
	id, root, previous := s.id, s.root, s.snap
	if force || s.loadFailed {
		previous = nil
	}
	return func() tea.Msg {
		if slot != nil {
			defer func() { <-slot }()
		}
		started := time.Now()
		snap, err := spec.Refresh(root, previous)
		return loadedMsg{sessionID: id, startedAt: started, snap: snap, err: err}
	}
}

// refreshGitFor starts a git read for s unless one is in flight, in which case
// it queues exactly one more so results never arrive out of order.
func (m *Model) refreshGitFor(s *sessionState) tea.Cmd {
	if s.gitBusy {
		s.gitAgain = true
		return nil
	}
	s.gitBusy, s.gitAt = true, m.now
	id := s.id
	root := s.root
	dir := filepath.Join(root, spec.DirName)
	discover := m.discoversWorktrees(s)
	return func() tea.Msg {
		status, worktrees := gitx.ReadRepository(root, dir, discover)
		return gitMsg{sessionID: id, status: status, worktrees: worktrees}
	}
}

// Update handles messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd, _ := m.update(msg)
	return next, cmd
}

func (m Model) update(msg tea.Msg) (Model, tea.Cmd, redrawMode) {
	var cmds []tea.Cmd
	wasLoading, oldNotice, oldMainKey := m.loading, m.copyNotice, m.mainKey
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if m.width != msg.Width || m.height != msg.Height {
			m.clearSelection()
		}
		m.width, m.height = msg.Width, msg.Height
		m.clampAll()
		m.clampSessionCursor()
		m.clampThemeCursor()
		m.clampHelpOffset()

	case tea.BackgroundColorMsg:
		m.isDark = msg.IsDark()
		m.theme = newThemeByName(m.themeName, m.isDark)
		for _, s := range m.sessions {
			s.mainKey = "" // re-render markdown with the new polarity
		}

	case pollMsg:
		m.now = time.Time(msg)
		if !m.copyUntil.IsZero() && !m.now.Before(m.copyUntil) {
			m.copyNotice = ""
			m.copyUntil = time.Time{}
		}
		for _, s := range m.sessions {
			if (!m.adaptivePoll || s == m.sessionState) && !s.burstScheduled {
				cmds = append(cmds, m.loadCmd(s, false))
			}
			if m.now.Sub(s.gitAt) >= gitEvery {
				cmds = append(cmds, m.refreshGitFor(s))
			}
		}
		cmds = append(cmds, m.pollCmd(), m.focusedProbeCmd())
		cmds = append(cmds, m.backgroundPollTimers()...)

	case backgroundPollMsg:
		return m, m.pollBackground(time.Time(msg)), redrawNone

	case focusedPollMsg:
		if s := m.sessionByID(msg.sessionID); s != nil && s.snap == msg.snapshot && !s.burstScheduled {
			cmd := m.loadCmd(s, false)
			s.scanRequested = cmd == nil && !s.scanning
			return m, cmd, redrawAll
		}
		return m, nil, redrawNone

	case burstPollMsg:
		if s := m.sessionByID(msg.sessionID); s != nil {
			s.burstScheduled = false
			cmd := m.loadCmd(s, false)
			s.scanRequested = cmd == nil && !s.scanning
			return m, cmd, redrawAll
		}
		return m, nil, redrawNone

	case loadedMsg:
		if s := m.sessionByID(msg.sessionID); s != nil {
			s.scanning, s.loading = false, false
			s.loadFailed = msg.err != nil
			changed := msg.snap != s.snap
			if s.loadFailed || changed {
				s.err = msg.err
			}
			if !s.loadFailed && changed {
				cmds = append(cmds, m.applySnapshotFor(s, msg.snap)...)
			}
			if s.reloadPending {
				s.reloadPending = false
				cmds = append(cmds, m.loadCmd(s, true))
			} else if !s.loadFailed {
				cmds = append(cmds, m.burstPollCmd(s, msg.startedAt, time.Now()))
			}
			if !s.loadFailed && !changed {
				if wasLoading == m.loading {
					return m, tea.Batch(cmds...), redrawNone
				}
				return m, tea.Batch(cmds...), redrawAll
			}
		} else {
			return m, nil, redrawNone
		}

	case gitMsg:
		if s := m.sessionByID(msg.sessionID); s != nil {
			branch := s.branchLabel()
			s.setGitStatus(msg.status)
			s.gitBusy = false
			if msg.worktrees.Key != "" {
				cmds = append(cmds, m.reconcileWorktrees(msg.worktrees)...)
			} else if m.repositoryView != nil && s.group == m.group && branch != s.branchLabel() {
				m.indexPendingDeltas()
			}
			if s.gitAgain {
				s.gitAgain = false
				cmds = append(cmds, m.refreshGitFor(s))
			}
		}

	case diffMsg:
		if s := m.sessionByID(msg.sessionID); s != nil {
			s.diffs[msg.path] = msg
			delete(s.diffReq, msg.key)
			s.mainKey = ""
			if s.group != "" && s.group == m.group {
				m.mainKey = ""
			}
		}

	case conflictAnalysisMsg:
		m.acceptConflictAnalysis(msg)

	case editorDoneMsg:
		if msg.err != nil {
			m.err = msg.err
		}

	case copyExpireMsg:
		if msg.seq == m.copySeq {
			m.copyNotice = ""
			m.copyUntil = time.Time{}
		}

	case tea.KeyPressMsg:
		cmds = append(cmds, m.handleKey(msg))

	case tea.MouseWheelMsg:
		m.handleWheel(msg)

	case tea.MouseClickMsg:
		m.handleClick(msg)

	case tea.MouseMotionMsg:
		m.handleMotion(msg)

	case tea.MouseReleaseMsg:
		cmds = append(cmds, m.handleRelease(msg))

	default:
		if m.showSessions && m.addingSession {
			var cmd tea.Cmd
			m.sessionInput, cmd = m.sessionInput.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	cmds = append(cmds, m.analyzeConflicts(), m.syncMain())
	if _, poll := msg.(pollMsg); poll && wasLoading == m.loading && oldNotice == m.copyNotice && oldMainKey == m.mainKey {
		return m, tea.Batch(cmds...), redrawClock
	}
	return m, tea.Batch(cmds...), redrawAll
}

// applySnapshotFor swaps in a freshly loaded snapshot for session s, records
// activity, updates unread counters for background sessions, and preserves
// list selection on the active session.
func (m *Model) applySnapshotFor(s *sessionState, next *spec.Snapshot) []tea.Cmd {
	isActive := s == m.sessionState
	prev := s.snap
	wasTop := s.cursors[panelActivity] == 0 && s.offsets[panelActivity] == 0
	prevActRow := s.activityRowIDAt(s.cursors[panelActivity])

	s.snap = next
	if isActive || m.group != "" && s.group == m.group {
		m.rebuildRepositoryView()
	}
	m.now = time.Now()
	if prev == nil {
		s.seedActiveChanges(next)
	}
	events := spec.Diff(prev, next, m.now)
	relinked := s.recordActivity(prev, next, events, &prevActRow)
	if len(events) > 0 {
		s.lastSeen = m.now
		lastEv := events[len(events)-1]
		s.lastActivityAt = m.now
		s.lastActivityDetail = lastEv.Detail
		if !isActive {
			s.unreadCount += len(events)
		}
	}
	if !wasTop && prevActRow.key != "" {
		if idx := s.findActivityRow(prevActRow); idx >= 0 {
			s.cursors[panelActivity] = idx
		}
	}
	if isActive {
		for p := range panelID(numLists) {
			if p == panelActivity {
				continue
			}
			if i := m.indexOf(p, m.selected[p]); i >= 0 {
				m.cursors[p] = i
			}
		}
		if m.follow && len(events) > 0 {
			m.followEvent(events[len(events)-1])
		}
		m.clampAll()
		if (relinked || len(events) > 0) && m.focus == panelActivity && !m.follow {
			if m.cursors[panelActivity] < len(m.activityRows()) {
				m.activateActivityRow(m.cursors[panelActivity])
			}
		}
	}
	return []tea.Cmd{m.refreshGitFor(s)}
}

// followEvent moves the selection to the item an event refers to.
func (m *Model) followEvent(e spec.Event) {
	var p panelID
	switch e.Item {
	case spec.ItemChange:
		p = panelChanges
	case spec.ItemSpec:
		p = panelSpecs
	case spec.ItemArchive:
		p = panelArchive
	}
	e.ID = m.viewID(itemOrigin{m.id, e.ID, p})
	i := m.indexOf(p, e.ID)
	if i < 0 {
		return
	}
	m.fromActivity = false
	m.activeActivity = activityRowID{}
	m.cursors[p] = i
	m.selected[p] = e.ID
	m.lastList = p
	if m.focus != panelMain {
		m.focus = p
	}
	if e.Rel != "" {
		m.tabs[targetKey(p, e.ID)] = e.Rel
	}
}

func (m Model) changes() []spec.Change {
	snapshot := m.viewSnapshot()
	if snapshot == nil {
		return nil
	}
	if m.sortRecent {
		return m.viewIndex.recent
	}
	return snapshot.Changes
}

func (m Model) count(p panelID) int {
	snapshot := m.viewSnapshot()
	if snapshot == nil && p != panelActivity {
		return 0
	}
	switch p {
	case panelChanges:
		return len(snapshot.Changes)
	case panelSpecs:
		return len(snapshot.Specs)
	case panelArchive:
		return len(snapshot.Archive)
	case panelActivity:
		return len(m.activityRows())
	}
	return 0
}

// idAt returns the item ID at index i of list p.
func (m Model) idAt(p panelID, i int) string {
	if i < 0 || i >= m.count(p) {
		return ""
	}
	switch p {
	case panelChanges:
		return m.changes()[i].ID
	case panelSpecs:
		return m.viewSnapshot().Specs[i].ID
	case panelArchive:
		return m.viewSnapshot().Archive[i].ID
	case panelActivity:
		id := m.activityRowIDAt(i)
		if id.key == "" {
			return ""
		}
		return fmt.Sprintf("%s#%d", id.key, id.versionNum)
	}
	return ""
}

func (m Model) indexOf(p panelID, id string) int {
	if id == "" {
		return -1
	}
	for i := range m.count(p) {
		if m.idAt(p, i) == id {
			return i
		}
	}
	return -1
}

func (m *Model) clampAll() {
	g := m.geometry()
	for p := range panelID(numLists) {
		n := m.count(p)
		h := g.listContent(p).h
		c := clamp(m.cursors[p], 0, max(n-1, 0))
		off := m.offsets[p]
		if c < off {
			off = c
		}
		if h > 0 && c >= off+h {
			off = c - h + 1
		}
		off = clamp(off, 0, max(n-h, 0))
		m.cursors[p], m.offsets[p] = c, off
		m.selected[p] = m.idAt(p, c)
	}
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	if m.showThemes {
		return m.handleThemeKey(msg)
	}
	if m.showSessions {
		return m.handleSessionKey(msg)
	}
	if m.showHelp {
		return m.handleHelpKey(msg)
	}
	key := msg.String()
	if m.keySel.active {
		switch key {
		case "esc":
			m.clearSelection()
			return nil
		case "up", "down", "left", "right", " ", "space":
			m.keyboardSelectionKey(key)
			return nil
		case "y":
			if m.keySel.anchored {
				return m.copySelection()
			}
			return nil
		}
	}
	switch key {
	case "q", "ctrl+c":
		return tea.Quit
	case "?":
		m.openHelpOverlay()
	case "V":
		m.startKeyboardSelection()
	case "p":
		if (m.focus == panelChanges || m.focus == panelSpecs || m.focus == panelMain) && !m.fromActivity {
			t := m.target()
			if t.ok && (t.panel == panelChanges || t.panel == panelSpecs) && len(m.problemsFor(t))+len(m.conflictsByItem[t.key()]) > 0 {
				m.tabs[t.key()] = problemsTabKey
				m.setFocus(panelMain)
			}
		}
	case "t":
		m.openThemesOverlay()
	case "x":
		m.openSessionsOverlay()
	case "tab":
		m.setFocus((m.focus + 1) % (numLists + 1))
	case "shift+tab":
		m.setFocus((m.focus + numLists) % (numLists + 1))
	case "1", "2", "3", "4":
		m.setFocus(panelID(key[0] - '1'))
	case "0":
		m.setFocus(panelMain)
	case "enter", "l", "right":
		if m.focus == panelActivity {
			if row, ok := m.activityRowAt(m.cursors[panelActivity]); ok {
				m.jumpTo(m.activity[row.entryIdx].event)
			}
		} else if m.focus < numLists {
			m.setFocus(panelMain)
		} else if key == "enter" && m.onProblemsTab() {
			m.openProblem(m.problemCursor)
		}
	case "esc":
		if m.err != nil {
			m.err = nil
		} else if m.sel.hasRange() || m.sel.dragging {
			m.clearSelection()
		} else if m.focus == panelMain {
			if m.fromActivity {
				m.setFocus(panelActivity)
			} else {
				m.setFocus(m.lastList)
			}
		}
	case "h", "left":
		if m.focus == panelMain {
			if m.fromActivity {
				m.setFocus(panelActivity)
			} else {
				m.setFocus(m.lastList)
			}
		}
	case "j", "down":
		m.scrollOrMove(1)
	case "k", "up":
		m.scrollOrMove(-1)
	case "g", "home":
		m.scrollOrMove(-1 << 20)
	case "G", "end":
		m.scrollOrMove(1 << 20)
	case "J", "ctrl+d", "pgdown":
		m.vp.HalfPageDown()
	case "K", "ctrl+u", "pgup":
		m.vp.HalfPageUp()
	case "]":
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.cycleTab(1)
	case "[":
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.cycleTab(-1)
	case "d":
		m.diffMode = !m.diffMode
	case "D":
		if _, _, ok := m.currentActivityVersion(); ok {
			if !m.diffMode {
				m.diffMode = true
				m.diffTotal = true
			} else {
				m.diffTotal = !m.diffTotal
			}
		}
	case "f", "F":
		m.follow = !m.follow
	case "s":
		m.sortRecent = !m.sortRecent
		m.indexViewSnapshot()
		if i := m.indexOf(panelChanges, m.selected[panelChanges]); i >= 0 {
			m.cursors[panelChanges] = i
		}
		m.clampAll()
	case "z":
		m.clearSelection()
		m.zoom = !m.zoom
		m.clampAll()
	case "v":
		m.clearSelection()
		// Flip the current layout; this pins it until toggled again.
		if m.portrait() {
			m.portraitMode = PortraitNever
		} else {
			m.portraitMode = PortraitAlways
		}
		m.clampAll()
	case "r":
		var cmds []tea.Cmd
		for _, s := range m.repositoryMembers() {
			cmds = append(cmds, m.loadCmd(s, true))
			cmds = append(cmds, m.refreshGitFor(s))
		}
		return tea.Batch(cmds...)
	case "c":
		m.activity = nil
		m.expandedActivity = ""
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.cursors[panelActivity] = 0
		m.offsets[panelActivity] = 0
		m.clampAll()
	case "e":
		return m.editCmd()
	case "y":
		if m.sel.hasRange() {
			return m.copySelection()
		}
	}
	return nil
}

func (m *Model) setFocus(p panelID) {
	if p != m.focus {
		m.clearSelection()
	}
	m.focus = p
	defer m.clampAll() // squashed panel heights depend on focus
	if p < numLists && p != panelActivity {
		m.lastList = p
		m.fromActivity = false
		m.activeActivity = activityRowID{}
	}
	if p == panelActivity {
		if m.cursors[panelActivity] < len(m.activityRows()) {
			m.activateActivityRow(m.cursors[panelActivity])
		}
	}
}

func (m *Model) scrollOrMove(delta int) {
	if m.focus == panelMain {
		if m.onProblemsTab() {
			m.moveProblemCursor(delta)
			return
		}
		switch {
		case delta <= -1<<20:
			m.vp.GotoTop()
		case delta >= 1<<20:
			m.vp.GotoBottom()
		case delta > 0:
			m.vp.ScrollDown(delta)
		default:
			m.vp.ScrollUp(-delta)
		}
		return
	}
	m.cursors[m.focus] += delta
	m.clampAll()
	if m.focus == panelActivity {
		if m.cursors[panelActivity] < len(m.activityRows()) {
			m.activateActivityRow(m.cursors[panelActivity])
		}
		return
	}
	m.lastList = m.focus
	m.fromActivity = false
	m.activeActivity = activityRowID{}
}

func deltaCapability(rel string) (string, bool) {
	inner, ok := strings.CutPrefix(rel, "specs/")
	if !ok {
		return "", false
	}
	capID, ok := strings.CutSuffix(inner, "/spec.md")
	if !ok || capID == "" {
		return "", false
	}
	return capID, true
}

func changeHasArtifact(c spec.Change, rel string) bool {
	for _, a := range c.Artifacts {
		if a.Rel == rel {
			return true
		}
	}
	return false
}

// resolveEvent maps an activity event to a currently viewable panel, item ID,
// and tab key, falling back from archived/removed active changes to Archive
// and (for delta specs) to Specs.
func (m Model) resolveEvent(e spec.Event) (panelID, string, string, bool) {
	if m.snap == nil {
		return 0, "", "", false
	}
	resolveArchiveOrSpec := func(archIdx int, wantRel string) (panelID, string, string, bool) {
		c := m.snap.Archive[archIdx]
		if wantRel != "" {
			if capID, isDelta := deltaCapability(wantRel); isDelta && !changeHasArtifact(c, wantRel) {
				capID = m.viewID(itemOrigin{m.id, capID, panelSpecs})
				if m.indexOf(panelSpecs, capID) >= 0 {
					return panelSpecs, capID, "spec.md", true
				}
			}
		}
		return panelArchive, c.ID, wantRel, true
	}

	switch e.Item {
	case spec.ItemChange:
		if id := m.viewID(itemOrigin{m.id, e.ID, panelChanges}); m.indexOf(panelChanges, id) >= 0 {
			return panelChanges, id, e.Rel, true
		}
		for i, c := range m.snap.Archive {
			if c.Name == e.ID {
				return resolveArchiveOrSpec(i, e.Rel)
			}
		}
		if capID, isDelta := deltaCapability(e.Rel); isDelta {
			if id := m.viewID(itemOrigin{m.id, capID, panelSpecs}); m.indexOf(panelSpecs, id) >= 0 {
				return panelSpecs, id, "spec.md", true
			}
		}
	case spec.ItemArchive:
		if i := m.indexOf(panelArchive, e.ID); i >= 0 {
			return resolveArchiveOrSpec(i, e.Rel)
		}
		if capID, isDelta := deltaCapability(e.Rel); isDelta {
			if id := m.viewID(itemOrigin{m.id, capID, panelSpecs}); m.indexOf(panelSpecs, id) >= 0 {
				return panelSpecs, id, "spec.md", true
			}
		}
	case spec.ItemSpec:
		if id := m.viewID(itemOrigin{m.id, e.ID, panelSpecs}); m.indexOf(panelSpecs, id) >= 0 {
			return panelSpecs, id, e.Rel, true
		}
	}
	return 0, "", "", false
}

// peekEvent shows an activity item in the main pane without moving focus.
// It reports whether the event resolved to an existing item.
func (m *Model) peekEvent(e spec.Event) bool {
	p, id, rel, ok := m.resolveEvent(e)
	if !ok {
		return false
	}
	i := m.indexOf(p, id)
	if i < 0 {
		return false
	}
	m.cursors[p] = i
	m.selected[p] = id
	m.lastList = p
	if rel != "" {
		m.tabs[targetKey(p, id)] = rel
	}
	m.clampAll()
	return true
}

// jumpTo focuses the list containing an event's item.
func (m *Model) jumpTo(e spec.Event) {
	if m.peekEvent(e) {
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.focus = m.lastList
	}
}

func (m *Model) handleWheel(msg tea.MouseWheelMsg) {
	mouse := msg.Mouse()
	delta := 0
	switch mouse.Button {
	case tea.MouseWheelDown:
		delta = 1
	case tea.MouseWheelUp:
		delta = -1
	default:
		return
	}
	if m.showThemes {
		m.handleThemeWheel(delta)
		return
	}
	if m.showSessions {
		m.handleSessionWheel(delta)
		return
	}
	if m.showHelp {
		m.handleHelpWheel(delta)
		return
	}
	g := m.geometry()
	if !m.sel.dragging && g.main.contains(mouse.X, mouse.Y) && mouse.Y == g.detail().tabRow {
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.cycleTab(delta)
		return
	}
	if g.main.contains(mouse.X, mouse.Y) || m.sel.dragging {
		if delta > 0 {
			m.vp.ScrollDown(scrollStep)
		} else {
			m.vp.ScrollUp(scrollStep)
		}
		if m.sel.dragging {
			pos := m.screenToDocPos(mouse.X, mouse.Y)
			if pos != m.sel.head {
				m.sel.head = pos
				m.refreshViewportSelection()
			}
		}
		return
	}
	for p := range panelID(numLists) {
		if g.panels[p].contains(mouse.X, mouse.Y) {
			m.setFocus(p)
			m.scrollOrMove(delta)
			return
		}
	}
}

func (m *Model) handleClick(msg tea.MouseClickMsg) {
	mouse := msg.Mouse()
	if mouse.Button != tea.MouseLeft {
		return
	}
	if m.showHelp {
		m.handleHelpClick(mouse)
		return
	}
	if mouse.Y == 0 && len(m.sessions) > 1 {
		_, x0, x1 := m.renderHeaderWithPill()
		if x1 > x0 && mouse.X >= x0 && mouse.X < x1 {
			if m.showSessions {
				m.closeSessionsOverlay()
			} else {
				m.openSessionsOverlay()
			}
			return
		}
	}
	if m.showThemes {
		m.handleThemeClick(mouse)
		return
	}
	if m.showSessions {
		m.handleSessionClick(mouse)
		return
	}
	g := m.geometry()
	if g.main.contains(mouse.X, mouse.Y) {
		detail := g.detail()
		m.clearSelection()
		m.setFocus(panelMain)
		if mouse.Y == detail.metadataRow || mouse.Y == detail.tabRow {
			m.clickMainHeader(detail, mouse.Y, mouse.X-detail.viewport.x)
			return
		}
		vp := detail.viewport
		if vp.contains(mouse.X, mouse.Y) && m.onProblemsTab() {
			m.clickProblemRow(mouse.Y)
			return
		}
		if vp.contains(mouse.X, mouse.Y) && m.docSelectable && len(m.docLines) > 0 {
			pos := m.screenToDocPos(mouse.X, mouse.Y)
			m.sel = selection{dragging: true, active: true, anchor: pos, head: pos}
		}
		return
	}
	m.clearSelection()
	for p := range panelID(numLists) {
		if g.sections[p].contains(mouse.X, mouse.Y) {
			m.setFocus(p)
			return
		}
		r := g.panels[p]
		if !r.contains(mouse.X, mouse.Y) {
			continue
		}
		content := g.listContent(p)
		row := mouse.Y - content.y
		item := false
		if row >= 0 && row < content.h {
			if i := m.offsets[p] + row; i < m.count(p) {
				m.cursors[p] = i
				item = true
			}
		}
		m.clampAll()
		m.setFocus(p)
		if item {
			m.clickListConflict(p, content, mouse.X)
		}
		return
	}
}

func (m *Model) handleMotion(msg tea.MouseMotionMsg) {
	if !m.sel.dragging || m.showHelp || m.showSessions || m.showThemes || len(m.docLines) == 0 {
		return
	}
	mouse := msg.Mouse()
	if mouse.Button != tea.MouseLeft && mouse.Button != tea.MouseNone {
		return
	}
	vp := m.mainViewportRect()
	if vp.w <= 0 || vp.h <= 0 {
		return
	}
	if mouse.Y < vp.y {
		m.vp.ScrollUp(1)
	} else if mouse.Y >= vp.y+vp.h {
		m.vp.ScrollDown(1)
	}
	pos := m.screenToDocPos(mouse.X, mouse.Y)
	if pos != m.sel.head {
		m.sel.head = pos
		m.refreshViewportSelection()
	}
}

func (m *Model) handleRelease(msg tea.MouseReleaseMsg) tea.Cmd {
	if !m.sel.dragging {
		return nil
	}
	mouse := msg.Mouse()
	m.sel.dragging = false
	if !m.showHelp && len(m.docLines) > 0 {
		m.sel.head = m.screenToDocPos(mouse.X, mouse.Y)
	}
	if m.selectedText() == "" {
		// Nothing copyable under the drag (a plain click, or a drag that only
		// covered gutter, chrome, or blank cells): leave no invisible selection.
		m.clearSelection()
		return nil
	}
	m.refreshViewportSelection()
	return m.copySelection()
}

// selectedText returns the plain text the active selection would copy.
func (m Model) selectedText() string {
	return extractSelection(m.docLines, m.docRows, m.sel)
}

func (m *Model) copySelection() tea.Cmd {
	text := m.selectedText()
	if text == "" {
		return nil
	}
	m.copySeq++
	seq := m.copySeq
	m.copyNotice = copyFeedback(text)
	m.copyUntil = m.now.Add(copyNoticeTTL)
	copyFn := m.copyClipboard
	if copyFn == nil {
		copyFn = copyToClipboardCmd
	}
	expire := tea.Tick(copyNoticeTTL, func(time.Time) tea.Msg { return copyExpireMsg{seq: seq} })
	return tea.Batch(copyFn(text), expire)
}

func (m Model) screenToDocPos(x, y int) docPos {
	vp := m.mainViewportRect()
	row := clamp(y-vp.y, 0, max(vp.h-1, 0))
	line := clamp(m.vp.YOffset()+row, 0, max(len(m.docLines)-1, 0))
	col := clamp(x-vp.x, 0, max(vp.w-1, 0))
	return docPos{line: line, col: col}
}

func (m *Model) clearSelection() {
	hadHighlight := m.sel.hasRange() || m.keySel.active
	m.sel = selection{}
	m.keySel = keyboardSelection{}
	if hadHighlight && len(m.docLines) > 0 {
		m.refreshViewportSelection()
	}
}

func (m *Model) refreshViewportSelection() {
	yoff := m.vp.YOffset()
	sel := m.sel
	if m.keySel.active && !m.keySel.anchored {
		sel = m.keyboardRange(m.keySel.cursor, m.keySel.cursor)
	}
	m.vp.SetContent(applySelection(m.docLines, m.docRows, sel, m.theme.docSel))
	m.vp.SetYOffset(yoff)
}

// resolveEditor returns the command and arguments for `e` edit by checking
// $VISUAL, $EDITOR, and the fallback "vi". It returns ok=false when the
// resolved executable is not found in PATH so the TUI never suspends only to
// fail with an executable-not-found error.
func resolveEditor() ([]string, bool) {
	editor := strings.TrimSpace(os.Getenv("VISUAL"))
	if editor == "" {
		editor = strings.TrimSpace(os.Getenv("EDITOR"))
	}
	if editor == "" {
		editor = "vi"
	}
	fields := strings.Fields(editor)
	if len(fields) == 0 {
		return nil, false
	}
	if _, err := exec.LookPath(fields[0]); err != nil {
		return nil, false
	}
	return fields, true
}

func (m *Model) editCmd() tea.Cmd {
	fields, ok := resolveEditor()
	m.canEdit = ok
	if !ok {
		return nil
	}
	t := m.target()
	tab, ok := m.currentTab(t)
	if !ok || tab.path == "" || tab.deletion {
		return nil
	}
	args := append(fields, tab.path)
	c := exec.Command(args[0], args[1:]...) //nolint:gosec // user-chosen editor
	return tea.ExecProcess(c, func(err error) tea.Msg { return editorDoneMsg{err} })
}

// View renders the UI.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = "lazyopenspec - " + filepath.Base(m.root)
	return v
}
