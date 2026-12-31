// Package ui is the Bubble Tea front end for lazyopenspec.
package ui

import (
	"path/filepath"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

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
	Root      string          // repository root, symlinks resolved (used when Sessions is empty)
	Display   string          // root as the user typed it, for the header
	Sessions  []SessionTarget // initial directory sessions; falls back to Root/Display
	Interval  time.Duration   // positive for a fixed cadence, zero for adaptive polling
	Follow    bool
	Portrait  PortraitMode // stack panels above the main pane: auto, always, never
	Theme     string       // color theme name (default: "default")
	OLEDBlack bool         // paint pure #000000 OLED black background across all themes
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
	branchBaselineMsg struct {
		sessionID int
		gen       int
		path      string
		key       string
		base      gitx.BaseRef
		content   string
		existed   bool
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
	oledBlack       bool
	widthMethod     ansi.Method

	width, height int
	sidebarPct    int // 0 = automatic default; 25..55 = explicit landscape sidebar percentage
	resizingSplit bool
	zoom          bool
	showHelp      bool
	helpOffset    int
	showThemes    bool
	themeCursor   int
	themeOffset   int
	showLinks     bool
	linkCursor    int
	linkOffset    int
	prevTheme     string
	prevOLEDBlack bool
	portraitMode  PortraitMode

	sessions          []*sessionState
	active            int
	nextSessionID     int
	showSessions      bool
	sessionCursor     int
	sessionOffset     int
	addingSession     bool
	sessionInput      textinput.Model
	sessionInputErr   string
	sessionTabMatches []string
	sessionTabIdx     int
	closedWorktrees   map[string]bool
	repositoryView    *repositoryView
	viewIndex         snapshotViewIndex
	analysis          conflictAnalysisState
	conflictCount     int
	conflictsByItem   map[string][]spec.Conflict

	now           time.Time
	canEdit       bool
	copyClipboard func(string) tea.Cmd
	linkBrowser   func(string, []string) tea.Cmd
	linkEditor    func([]string) tea.Cmd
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
		theme:           newThemeWithOLED(themeName, true, opts.OLEDBlack),
		themeName:       themeName,
		isDark:          true,
		oledBlack:       opts.OLEDBlack,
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
	if s.snap != nil && s.snap.Dir != "" {
		dir = s.snap.Dir
	}
	discover := m.discoversWorktrees(s)
	return func() tea.Msg {
		status, worktrees := gitx.ReadRepository(root, dir, discover)
		return gitMsg{sessionID: id, status: status, worktrees: worktrees}
	}
}

func (m *Model) setFooterNotice(msg string) tea.Cmd {
	m.copySeq++
	seq := m.copySeq
	m.copyNotice = msg
	m.copyUntil = m.now.Add(copyNoticeTTL)
	return tea.Tick(copyNoticeTTL, func(time.Time) tea.Msg { return copyExpireMsg{seq: seq} })
}

// Update handles messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd, _ := m.update(msg)
	return next, cmd
}

func (m Model) update(msg tea.Msg) (Model, tea.Cmd, redrawMode) {
	var cmds []tea.Cmd
	// Row metadata can change on any update (including Git and activity events).
	m.filterCache = [numLists]filterIndexCache{}
	wasLoading, oldNotice, oldMainKey := m.loading, m.copyNotice, m.mainKey
	oldSessionID := m.id
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if m.width != msg.Width || m.height != msg.Height {
			m.clearSelection()
		}
		m.resizingSplit = false
		m.width, m.height = msg.Width, msg.Height
		m.clampAll()
		m.clampSessionCursor()
		m.clampThemeCursor()
		m.clampLinkCursor()
		m.clampHelpOffset()
		m.clampSearchCursor()

	case tea.BackgroundColorMsg:
		m.isDark = msg.IsDark()
		effDark := m.effectiveDark()
		if m.theme.isDark != effDark || m.theme.oledBlack != m.oledBlack {
			m.theme = newThemeWithOLED(m.themeName, effDark, m.oledBlack)
			for _, s := range m.sessions {
				s.mainKey = "" // re-render markdown with the new polarity
			}
		}

	case tea.ModeReportMsg:
		if msg.Mode == ansi.ModeUnicodeCore &&
			(msg.Value == ansi.ModeReset || msg.Value == ansi.ModeSet || msg.Value == ansi.ModePermanentlySet) &&
			m.widthMethod != ansi.GraphemeWidth {
			m.widthMethod = ansi.GraphemeWidth
			for _, s := range m.sessions {
				s.mainKey = ""
			}
			return m, nil, redrawAll
		}
		return m, nil, redrawNone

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
				if (s == m.sessionState || s.group != "" && s.group == m.group) && m.search.input.Value() != "" {
					cmds = append(cmds, m.runSearch())
				}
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
			s.filterCache = [numLists]filterIndexCache{}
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

	case searchResultsMsg:
		if s := m.sessionByID(msg.sessionID); s != nil && s.search.generation == msg.generation {
			s.search.busy = false
			previous := searchResult{}
			if s.search.cursor < len(s.search.results) {
				previous = s.search.results[s.search.cursor]
			}
			if s.search.highlight != nil {
				var replacement *searchResult
				if i := nearestSearchResult(msg.results, *s.search.highlight); i >= 0 {
					replacement = &msg.results[i]
				}
				s.search.highlight = replacement
				if s == m.sessionState {
					m.mainKey = ""
				}
			}
			s.search.cache = msg.cache
			s.search.results = msg.results
			s.search.cursor = clamp(s.search.cursor, 0, max(len(msg.results)-1, 0))
			if i := nearestSearchResult(msg.results, previous); i >= 0 {
				s.search.cursor = i
			}
			m.clampSearchCursorFor(s)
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

	case branchBaselineMsg:
		if s := m.sessionByID(msg.sessionID); s != nil {
			if msg.gen != s.branchBaselineGen {
				break
			}
			if s.branchBaselines == nil {
				s.branchBaselines = map[string]branchBaselineMsg{}
			}
			s.branchBaselines[msg.path] = msg
			delete(s.branchBaselineReq, msg.key)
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
		if handled, cmd := m.handleLinkClick(msg); handled {
			cmds = append(cmds, cmd)
		} else if cmd := m.handleClick(msg); cmd != nil {
			cmds = append(cmds, cmd)
		}

	case tea.MouseMotionMsg:
		m.handleMotion(msg)

	case tea.MouseReleaseMsg:
		cmds = append(cmds, m.handleRelease(msg))

	default:
		if m.showSessions && m.addingSession {
			before := m.sessionInput.Value()
			var cmd tea.Cmd
			m.sessionInput, cmd = m.sessionInput.Update(msg)
			if m.sessionInput.Value() != before {
				m.resetSessionTabCompletion()
				m.sessionInputErr = ""
			}
			cmds = append(cmds, cmd)
		}
	}

	if m.id != oldSessionID && m.search.input.Value() != "" {
		cmds = append(cmds, m.runSearch())
	}
	cmds = append(cmds, m.analyzeConflicts(), m.syncMain())
	if _, poll := msg.(pollMsg); poll && wasLoading == m.loading && oldNotice == m.copyNotice && oldMainKey == m.mainKey {
		return m, tea.Batch(cmds...), redrawClock
	}
	return m, tea.Batch(cmds...), redrawAll
}
