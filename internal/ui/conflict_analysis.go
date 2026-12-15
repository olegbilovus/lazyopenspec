package ui

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

type conflictInput struct {
	snapshot         *spec.Snapshot
	top, group, head string
}

type commonFiles struct {
	specs  map[string]string
	drafts map[string]map[string]string
}

type conflictAnalysisMsg struct {
	inputs     []conflictInput
	report     spec.ConflictReport
	cache      *baselineCache
	incomplete bool
}

type conflictAnalysisState struct {
	result  conflictAnalysisMsg
	busy    bool
	retryAt time.Time
}

func (m Model) conflictInputs() []conflictInput {
	var inputs []conflictInput
	for _, s := range m.repositoryMembers() {
		if s.snap == nil || s.err != nil {
			continue
		}
		head := s.git.Head
		if head == "" {
			head = s.worktree.Head
		}
		inputs = append(inputs, conflictInput{s.snap, s.worktree.Top, s.group, head})
	}
	return inputs
}

func (m *Model) analyzeConflicts() tea.Cmd {
	if m.analysis.busy {
		return nil
	}
	inputs := m.conflictInputs()
	if len(inputs) == 0 {
		return nil
	}
	previous := m.analysis.result
	if slices.Equal(inputs, previous.inputs) && (!previous.incomplete || m.now.Before(m.analysis.retryAt)) {
		return nil
	}
	m.analysis.busy = true
	return func() tea.Msg { return analyzeConflictInputs(inputs, previous.cache) }
}

func (m *Model) acceptConflictAnalysis(msg conflictAnalysisMsg) {
	m.analysis.busy = false
	m.analysis.result = msg
	m.analysis.retryAt = m.now.Add(gitEvery)
	if slices.Equal(msg.inputs, m.conflictInputs()) {
		m.rebuildRepositoryView()
		m.clampAll()
	}
}

func (m Model) conflictReport() spec.ConflictReport {
	if slices.Equal(m.conflictInputs(), m.analysis.result.inputs) {
		return m.analysis.result.report
	}
	return spec.ConflictReport{}
}

func analyzeConflictInputs(inputs []conflictInput, previous *baselineCache) conflictAnalysisMsg {
	baselines, cache, incomplete := resolveConflictBaselines(inputs, previous, baselineGit{gitx.MergeBase, readCommonFiles})
	snapshots := make([]*spec.Snapshot, 0, len(inputs))
	for _, input := range inputs {
		snapshots = append(snapshots, input.snapshot)
	}
	return conflictAnalysisMsg{
		inputs: inputs, report: spec.DetectConflicts(snapshots, baselines), cache: cache, incomplete: incomplete,
	}
}

func readCommonFiles(top, commit, dir string) (commonFiles, error) {
	tree, err := gitx.ReadTree(top, commit, dir, selectBaselineFile)
	if err != nil {
		return commonFiles{}, err
	}
	return parseBaselineFiles(tree), nil
}

func selectBaselineFile(rel string) (bool, bool) {
	first, rest, _ := strings.Cut(rel, "/")
	if first == "specs" && strings.HasSuffix(rest, "/spec.md") {
		return true, true
	}
	if first == "changes" {
		id, artifact, _ := strings.Cut(rest, "/")
		if id != "" && id != "archive" && !strings.HasPrefix(id, ".") && artifact != "" {
			_, delta := deltaCapability(artifact)
			return true, delta && strings.Count(artifact, "/") == 2
		}
	}
	return false, false
}

func parseBaselineFiles(tree map[string]string) commonFiles {
	files := commonFiles{specs: make(map[string]string), drafts: make(map[string]map[string]string)}
	for rel, content := range tree {
		if capability, ok := deltaCapability(rel); ok {
			files.specs[capability] = content
			continue
		}
		id, artifact, _ := strings.Cut(strings.TrimPrefix(rel, "changes/"), "/")
		if files.drafts[id] == nil {
			files.drafts[id] = make(map[string]string)
		}
		if capability, ok := deltaCapability(artifact); ok && strings.Count(artifact, "/") == 2 {
			files.drafts[id][capability] = content
		}
	}
	return files
}

func missingSpecs(snapshot *spec.Snapshot, baseline map[string]string) map[string]bool {
	missing := make(map[string]bool)
	if info, err := os.Stat(snapshot.Root); err != nil || !info.IsDir() {
		return missing
	}
	for capability := range baseline {
		if _, present := snapshot.FindSpec(capability); present {
			continue
		}
		path := filepath.Join(snapshot.Dir, "specs", filepath.FromSlash(capability), "spec.md")
		if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
			missing[capability] = true
		}
	}
	return missing
}
