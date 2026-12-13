// Package ui is the Bubble Tea front end for lazyopenspec.
package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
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
	maxEvents     = 500
	gitEvery      = 5 * time.Second
	freshWindow   = 15 * time.Second
	warmWindow    = 2 * time.Minute
	scrollStep    = 3
	defaultPollMs = 400
)

// Options configure the UI.
type Options struct {
	Root     string // repository root, symlinks resolved
	Display  string // root as the user typed it, for the header
	Interval time.Duration
	Follow   bool
	Portrait PortraitMode // stack panels above the main pane: auto, always, never
}

type (
	pollMsg    time.Time
	scannedMsg spec.Fingerprint
	loadedMsg  struct {
		snap *spec.Snapshot
		err  error
	}
	gitMsg  gitx.Status
	diffMsg struct {
		path string
		key  string // path + mtime + git status the diff was taken at
		text string
		err  error
	}
	editorDoneMsg struct{ err error }
	copyExpireMsg struct{ seq int }
)

// Model is the root Bubble Tea model.
type Model struct {
	opts  Options
	theme theme

	width, height int
	focus         panelID
	lastList      panelID // list panel driving the main pane
	cursors       [numLists]int
	offsets       [numLists]int
	selected      [numLists]string // selected item ID per list, kept across reloads
	sortRecent    bool
	follow        bool
	diffMode      bool
	diffTotal     bool
	zoom          bool
	showHelp      bool
	portraitMode  PortraitMode

	snap             *spec.Snapshot
	fp               spec.Fingerprint
	loading          bool
	err              error
	git              gitx.Status
	gitAt            time.Time
	gitBusy          bool            // a git read is in flight
	gitAgain         bool            // another read was requested while busy
	activity         []activityEntry // newest first, grouped by file
	activitySeq      int
	expandedActivity string        // key of currently expanded Activity file entry
	fromActivity     bool          // main pane is showing a captured Activity version
	activeActivity   activityRowID // entry + version shown when fromActivity is true
	now              time.Time
	lastSeen         time.Time // time of the most recent event

	vp            viewport.Model
	tabs          map[string]string // target key -> selected tab key
	scroll        map[string]int    // content key -> remembered y offset
	mainKey       string            // identity of the content currently in vp
	viewKey       string            // target/tab/mode shown in vp, for scroll memory
	rawContent    string            // raw tab content last rendered into vp
	docLines      []string          // unhighlighted rendered lines currently in vp
	docSelectable bool              // whether vp currently shows selectable doc content
	sel           selection         // active mouse drag selection in vp
	copyClipboard func(string) tea.Cmd
	copyNotice    string
	copyUntil     time.Time
	copySeq       int
	renderer      *mdRenderer
	diffs         map[string]diffMsg // latest diff per path
	diffReq       map[string]bool    // diff keys currently being fetched
}

// New constructs the root model.
func New(opts Options) Model {
	if opts.Interval <= 0 {
		opts.Interval = defaultPollMs * time.Millisecond
	}
	vp := viewport.New()
	vp.MouseWheelEnabled = false // the root model routes wheel events
	return Model{
		opts:          opts,
		theme:         newTheme(true),
		follow:        opts.Follow,
		portraitMode:  opts.Portrait,
		vp:            vp,
		tabs:          map[string]string{},
		scroll:        map[string]int{},
		copyClipboard: copyToClipboardCmd,
		renderer:      newMDRenderer(),
		diffs:         map[string]diffMsg{},
		diffReq:       map[string]bool{},
		now:           time.Now(),
	}
}

// Init starts the first load, git read, and poll loop.
func (m Model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, m.scanCmd())
}

func (m Model) scanCmd() tea.Cmd {
	dir := filepath.Join(m.opts.Root, spec.DirName)
	return func() tea.Msg { return scannedMsg(spec.Scan(dir)) }
}

func (m Model) loadCmd() tea.Cmd {
	root := m.opts.Root
	return func() tea.Msg {
		snap, err := spec.Load(root)
		return loadedMsg{snap, err}
	}
}

// refreshGit starts a git read unless one is in flight, in which case it
// queues exactly one more so results never arrive out of order.
func (m *Model) refreshGit() tea.Cmd {
	if m.gitBusy {
		m.gitAgain = true
		return nil
	}
	m.gitBusy, m.gitAt = true, m.now
	root := m.opts.Root
	dir := filepath.Join(root, spec.DirName)
	return func() tea.Msg { return gitMsg(gitx.Read(root, dir)) }
}

func (m Model) pollCmd() tea.Cmd {
	return tea.Tick(m.opts.Interval, func(t time.Time) tea.Msg { return pollMsg(t) })
}

// Update handles messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampAll()

	case tea.BackgroundColorMsg:
		m.theme = newTheme(msg.IsDark())
		m.mainKey = "" // re-render markdown with the new style

	case scannedMsg:
		// The fingerprint is only recorded when a load starts, so edits that
		// land while a load is in flight are caught by the next scan.
		fp := spec.Fingerprint(msg)
		if !m.loading && (m.fp == nil || len(m.fp.Changed(fp)) > 0) {
			m.fp = fp
			m.loading = true
			cmds = append(cmds, m.loadCmd())
		}
		cmds = append(cmds, m.pollCmd())

	case pollMsg:
		m.now = time.Time(msg)
		if !m.copyUntil.IsZero() && !m.now.Before(m.copyUntil) {
			m.copyNotice = ""
			m.copyUntil = time.Time{}
		}
		cmds = append(cmds, m.scanCmd())
		if m.now.Sub(m.gitAt) >= gitEvery {
			cmds = append(cmds, m.refreshGit())
		}

	case loadedMsg:
		m.loading = false
		m.err = msg.err
		if msg.err != nil {
			m.fp = nil // retry on the next poll even if nothing else changes
		} else {
			cmds = append(cmds, m.applySnapshot(msg.snap)...)
		}

	case gitMsg:
		m.git = gitx.Status(msg)
		m.gitBusy = false
		if m.gitAgain {
			m.gitAgain = false
			cmds = append(cmds, m.refreshGit())
		}

	case diffMsg:
		m.diffs[msg.path] = msg
		delete(m.diffReq, msg.key)
		m.mainKey = ""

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
	}

	cmds = append(cmds, m.syncMain())
	return m, tea.Batch(cmds...)
}

// applySnapshot swaps in a freshly loaded snapshot, records activity, and
// keeps each list's selection pinned to the same item ID.
func (m *Model) applySnapshot(next *spec.Snapshot) []tea.Cmd {
	prev := m.snap
	wasTop := m.cursors[panelActivity] == 0 && m.offsets[panelActivity] == 0
	prevActRow := m.activityRowIDAt(m.cursors[panelActivity])

	m.snap = next
	m.now = time.Now()
	if prev == nil {
		m.seedActiveChanges(next)
	}
	events := spec.Diff(prev, next, m.now)
	relinked := m.recordActivity(prev, next, events, &prevActRow)
	if len(events) > 0 {
		m.lastSeen = m.now
	}
	if !wasTop && prevActRow.key != "" {
		if idx := m.findActivityRow(prevActRow); idx >= 0 {
			m.cursors[panelActivity] = idx
		}
	}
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
	return []tea.Cmd{m.refreshGit()}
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
	if m.snap == nil {
		return nil
	}
	cs := m.snap.Changes
	if m.sortRecent {
		cs = append([]spec.Change(nil), cs...)
		sort.SliceStable(cs, func(i, j int) bool { return cs[i].ModTime.After(cs[j].ModTime) })
	}
	return cs
}

func (m Model) count(p panelID) int {
	if m.snap == nil && p != panelActivity {
		return 0
	}
	switch p {
	case panelChanges:
		return len(m.snap.Changes)
	case panelSpecs:
		return len(m.snap.Specs)
	case panelArchive:
		return len(m.snap.Archive)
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
		return m.snap.Specs[i].ID
	case panelArchive:
		return m.snap.Archive[i].ID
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
		h := g.panels[p].h - 2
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
	if m.showHelp {
		m.showHelp = false
		return nil
	}
	key := msg.String()
	switch key {
	case "q", "ctrl+c":
		return tea.Quit
	case "?":
		m.showHelp = true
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
		}
	case "esc":
		if m.sel.hasRange() || m.sel.dragging {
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
		m.loading = true
		return tea.Batch(m.loadCmd(), m.refreshGit())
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
				if m.indexOf(panelSpecs, capID) >= 0 {
					return panelSpecs, capID, "spec.md", true
				}
			}
		}
		return panelArchive, c.ID, wantRel, true
	}

	switch e.Item {
	case spec.ItemChange:
		if m.indexOf(panelChanges, e.ID) >= 0 {
			return panelChanges, e.ID, e.Rel, true
		}
		for i, c := range m.snap.Archive {
			if c.Name == e.ID {
				return resolveArchiveOrSpec(i, e.Rel)
			}
		}
		if capID, isDelta := deltaCapability(e.Rel); isDelta && m.indexOf(panelSpecs, capID) >= 0 {
			return panelSpecs, capID, "spec.md", true
		}
	case spec.ItemArchive:
		if i := m.indexOf(panelArchive, e.ID); i >= 0 {
			return resolveArchiveOrSpec(i, e.Rel)
		}
		if capID, isDelta := deltaCapability(e.Rel); isDelta && m.indexOf(panelSpecs, capID) >= 0 {
			return panelSpecs, capID, "spec.md", true
		}
	case spec.ItemSpec:
		if m.indexOf(panelSpecs, e.ID) >= 0 {
			return panelSpecs, e.ID, e.Rel, true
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
	if m.showHelp {
		return
	}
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
	g := m.geometry()
	if !m.sel.dragging && g.main.contains(mouse.X, mouse.Y) && mouse.Y == g.main.y+4 {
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
	if m.showHelp {
		return
	}
	mouse := msg.Mouse()
	if mouse.Button != tea.MouseLeft {
		return
	}
	g := m.geometry()
	if g.main.contains(mouse.X, mouse.Y) {
		m.clearSelection()
		m.setFocus(panelMain)
		if headerRow := mouse.Y - g.main.y; headerRow == 3 || headerRow == 4 {
			m.clickMainHeader(headerRow, mouse.X-(g.main.x+1))
			return
		}
		vp := m.mainViewportRect()
		if vp.contains(mouse.X, mouse.Y) && m.docSelectable && len(m.docLines) > 0 {
			pos := m.screenToDocPos(mouse.X, mouse.Y)
			m.sel = selection{dragging: true, active: true, anchor: pos, head: pos}
		}
		return
	}
	m.clearSelection()
	for p := range panelID(numLists) {
		r := g.panels[p]
		if !r.contains(mouse.X, mouse.Y) {
			continue
		}
		row := mouse.Y - r.y - 1
		if row >= 0 && row < r.h-2 {
			if i := m.offsets[p] + row; i < m.count(p) {
				m.cursors[p] = i
			}
		}
		m.clampAll()
		m.setFocus(p)
		return
	}
}

func (m *Model) handleMotion(msg tea.MouseMotionMsg) {
	if !m.sel.dragging || m.showHelp || len(m.docLines) == 0 {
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
	if !m.sel.hasRange() {
		m.clearSelection()
		return nil
	}
	m.refreshViewportSelection()
	return m.copySelection()
}

func (m *Model) copySelection() tea.Cmd {
	text := extractSelection(m.docLines, m.sel)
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
	hadHighlight := m.sel.hasRange()
	m.sel = selection{}
	if hadHighlight && len(m.docLines) > 0 {
		m.refreshViewportSelection()
	}
}

func (m *Model) refreshViewportSelection() {
	yoff := m.vp.YOffset()
	m.vp.SetContent(applySelection(m.docLines, m.sel, m.theme.docSel))
	m.vp.SetYOffset(yoff)
}

func (m *Model) editCmd() tea.Cmd {
	t := m.target()
	tab, ok := m.currentTab(t)
	if !ok {
		return nil
	}
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vi"
	}
	args := append(strings.Fields(editor), tab.path)
	c := exec.Command(args[0], args[1:]...) //nolint:gosec // user-chosen editor
	return tea.ExecProcess(c, func(err error) tea.Msg { return editorDoneMsg{err} })
}

// View renders the UI.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = "lazyopenspec - " + filepath.Base(m.opts.Root)
	return v
}
