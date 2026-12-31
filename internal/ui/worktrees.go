package ui

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func (m Model) discoversWorktrees(s *sessionState) bool {
	if s.group == "" {
		return true
	}
	for _, other := range m.sessions {
		if other.group == s.group && !other.discovered {
			return other == s
		}
	}
	for _, other := range m.sessions {
		if other.group == s.group {
			return other == s
		}
	}
	return false
}

func (m *Model) reconcileWorktrees(discovery gitx.Worktrees) []tea.Cmd {
	roots := make(map[string]gitx.Worktree, len(discovery.Roots))
	for _, wt := range discovery.Roots {
		roots[normRootKey(wt.Root)] = wt
	}
	for i := len(m.sessions) - 1; i >= 0; i-- {
		s := m.sessions[i]
		key := normRootKey(s.root)
		if wt, ok := roots[key]; ok {
			s.group, s.worktree = discovery.Key, wt
			delete(roots, key)
		} else if s.group == discovery.Key {
			s.group, s.worktree = "", gitx.Worktree{}
			if s.discovered && len(m.sessions) > 1 {
				m.dropSession(i)
			}
		}
	}
	var cmds []tea.Cmd
	for _, wt := range discovery.Roots {
		key := normRootKey(wt.Root)
		if _, ok := roots[key]; !ok || m.closedWorktrees[key] {
			continue
		}
		delete(roots, key)
		m.nextSessionID++
		s := newSessionState(m.nextSessionID, SessionTarget{Root: wt.Root}, m.opts.Follow, m.now)
		s.group, s.worktree, s.discovered = discovery.Key, wt, true
		m.sessions = append(m.sessions, s)
		cmds = append(cmds, m.loadCmd(s, false), m.refreshGitFor(s))
	}
	m.rebuildRepositoryView()
	m.clampAll()
	return cmds
}

type itemOrigin struct {
	session int
	native  string
	panel   panelID
}

type repositoryView struct {
	snap    spec.Snapshot
	origins map[string][]itemOrigin
	ids     map[itemOrigin]string
	files   map[string]*sessionState
	count   int
}

func (m Model) repositoryMembers() []*sessionState {
	if m.group == "" {
		return []*sessionState{m.sessionState}
	}
	var members []*sessionState
	for _, s := range m.sessions {
		if s.group == m.group {
			members = append(members, s)
		}
	}
	return members
}

func (m *Model) focusWorktreeItems() {
	if m.repositoryView == nil {
		return
	}
	for _, panel := range []panelID{panelChanges, panelSpecs} {
		if m.selected[panel] != "" {
			continue
		}
		for i := range m.count(panel) {
			id := m.idAt(panel, i)
			if panel == panelSpecs && id == spec.ConfigID {
				m.cursors[panel], m.selected[panel] = i, id
				break
			}
			origins := m.repositoryView.origins[id]
			if slices.ContainsFunc(origins, func(o itemOrigin) bool { return o.session == m.id }) {
				m.cursors[panel], m.selected[panel] = i, id
				break
			}
		}
	}
}

func (m *Model) rebuildRepositoryView() {
	members := m.repositoryMembers()
	old := m.repositoryView
	m.repositoryView = nil
	if len(members) > 1 {
		m.repositoryView = combineWorktrees(m.sessionState, members, m.conflictReport().Drafts)
	}
	m.indexViewSnapshot()
	m.indexConflicts()
	for _, panel := range []panelID{panelChanges, panelSpecs} {
		id := m.selected[panel]
		if id == "" || m.indexOf(panel, id) >= 0 {
			continue
		}
		origin := itemOrigin{session: m.id, native: id, panel: panel}
		if old != nil && len(old.origins[id]) > 0 {
			origin = old.origins[id][0]
		}
		if next := m.viewID(origin); m.indexOf(panel, next) >= 0 {
			m.tabs[targetKey(panel, next)] = m.tabs[targetKey(panel, id)]
			m.selected[panel] = next
		}
	}
	for _, panel := range []panelID{panelChanges, panelSpecs} {
		if i := m.indexOf(panel, m.selected[panel]); i >= 0 {
			m.cursors[panel] = i
		}
	}
}

func combineWorktrees(active *sessionState, members []*sessionState, inherited []spec.DraftMatch) *repositoryView {
	v := &repositoryView{
		origins: make(map[string][]itemOrigin), ids: make(map[itemOrigin]string),
		files: make(map[string]*sessionState), count: len(members),
	}
	if active.snap != nil {
		v.snap.Root, v.snap.Dir, v.snap.Config, v.snap.Workspace = active.snap.Root, active.snap.Dir, active.snap.Config, active.snap.Workspace
		v.snap.Archive = active.snap.Archive
		for _, c := range active.snap.Archive {
			v.files[c.Dir] = active
			for _, a := range c.Artifacts {
				v.files[a.Path] = active
			}
			if c.MetaFile != nil {
				v.files[c.MetaFile.Path] = active
			}
		}
	}
	type specVersion struct{ id, content string }
	versions := make(map[specVersion]string)
	aliases := inheritedDraftOrigins(members, inherited)
	for _, s := range members {
		if s.snap == nil {
			continue
		}
		v.snap.Exists = v.snap.Exists || s.snap.Exists
		v.addChanges(s, aliases)
		for _, sp := range s.snap.Specs {
			origin := itemOrigin{s.id, sp.ID, panelSpecs}
			version := specVersion{sp.ID, strings.ReplaceAll(sp.Content, "\r\n", "\n")}
			id, exists := versions[version]
			if !exists {
				id = qualifiedID(origin)
				versions[version] = id
				sp.ID = id
				v.snap.Specs = append(v.snap.Specs, sp)
			}
			v.addOrigin(id, origin)
			v.files[sp.Path] = s
		}
		v.addProblems(s)
	}
	slices.SortStableFunc(v.snap.Changes, func(a, b spec.Change) int {
		return cmp.Compare(v.origins[a.ID][0].native, v.origins[b.ID][0].native)
	})
	slices.SortStableFunc(v.snap.Specs, func(a, b spec.Spec) int {
		return cmp.Compare(v.origins[a.ID][0].native, v.origins[b.ID][0].native)
	})
	return v
}

func qualifiedID(origin itemOrigin) string {
	return fmt.Sprintf("%d\x00%d\x00%s", origin.session, origin.panel, origin.native)
}

func (v *repositoryView) addOrigin(id string, origin itemOrigin) {
	v.ids[origin] = id
	v.origins[id] = append(v.origins[id], origin)
}

func inheritedDraftOrigins(members []*sessionState, inherited []spec.DraftMatch) map[itemOrigin]itemOrigin {
	ids := make(map[string]int, len(members))
	for _, s := range members {
		ids[s.root] = s.id
	}
	aliases := make(map[itemOrigin]itemOrigin)
	find := func(origin itemOrigin) itemOrigin {
		for {
			next, ok := aliases[origin]
			if !ok {
				return origin
			}
			origin = next
		}
	}
	for _, draft := range inherited {
		a := find(itemOrigin{ids[draft.FirstRoot], draft.Change, panelChanges})
		b := find(itemOrigin{ids[draft.SecondRoot], draft.Change, panelChanges})
		if a.session < b.session {
			aliases[b] = a
		} else if b.session < a.session {
			aliases[a] = b
		}
	}
	for origin := range aliases {
		aliases[origin] = find(origin)
	}
	return aliases
}

func (v *repositoryView) addChanges(s *sessionState, aliases map[itemOrigin]itemOrigin) {
	for _, c := range s.snap.Changes {
		origin := itemOrigin{s.id, c.ID, panelChanges}
		if parent, shared := aliases[origin]; shared {
			c.ID = qualifiedID(parent)
		} else {
			c.ID = qualifiedID(origin)
			v.snap.Changes = append(v.snap.Changes, c)
		}
		v.addOrigin(c.ID, origin)
		v.files[c.Dir] = s
		for _, a := range c.Artifacts {
			v.files[a.Path] = s
		}
		if c.MetaFile != nil {
			v.files[c.MetaFile.Path] = s
		}
	}
}

func (v *repositoryView) addProblems(s *sessionState) {
	for _, p := range s.snap.Problems {
		panel := panelChanges
		if p.Subject == spec.SubjectSpec {
			panel = panelSpecs
		}
		p.ID = v.ids[itemOrigin{s.id, p.ID, panel}]
		if origins := v.origins[p.ID]; len(origins) > 0 && origins[0].session == s.id {
			v.snap.Problems = append(v.snap.Problems, p)
		}
	}
}

func (m Model) viewSnapshot() *spec.Snapshot {
	if m.repositoryView != nil {
		return &m.repositoryView.snap
	}
	return m.snap
}

func (m Model) viewID(origin itemOrigin) string {
	if origin.panel == panelSpecs && origin.native == spec.ConfigID {
		if origin.session == m.id {
			return spec.ConfigID
		}
		return ""
	}
	if m.repositoryView != nil && origin.panel != panelArchive {
		return m.repositoryView.ids[origin]
	}
	return origin.native
}

func (m Model) nativeID(id string) string {
	if m.repositoryView != nil {
		if origins := m.repositoryView.origins[id]; len(origins) > 0 {
			return origins[0].native
		}
	}
	return id
}

func (m Model) fileSession(path string) *sessionState {
	if m.repositoryView != nil {
		if s := m.repositoryView.files[path]; s != nil {
			return s
		}
	}
	return m.sessionState
}

func (s *sessionState) branchLabel() string {
	if s.git.Branch != "" {
		return s.git.Branch
	}
	if s.worktree.Branch != "" {
		return s.worktree.Branch
	}
	if head := s.worktree.Head; head != "" {
		return "@" + head[:min(7, len(head))]
	}
	return ""
}

func compactPath(path string, width int) string {
	if ansi.StringWidth(path) > width {
		return filepath.Base(path)
	}
	return path
}

func (m Model) originLabel(id string, width int) string {
	if m.repositoryView == nil {
		return ""
	}
	var fullLabels, shortLabels []string
	for _, origin := range m.repositoryView.origins[id] {
		if s := m.sessionByID(origin.session); s != nil {
			branch := s.branchLabel()
			fullLabels = append(fullLabels, strings.TrimSpace(branch+" "+s.display))
			shortLabels = append(shortLabels, strings.TrimSpace(branch+" "+filepath.Base(s.display)))
		}
	}
	full := strings.Join(fullLabels, ", ")
	if ansi.StringWidth(full) <= width {
		return full
	}
	return strings.Join(shortLabels, ", ")
}
