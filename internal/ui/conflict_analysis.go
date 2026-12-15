package ui

import (
	"errors"
	"io/fs"
	"maps"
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

type baselineKey struct{ group, first, second string }

type commonFiles struct {
	specs  map[string]string
	drafts map[string]map[string]string
}

type conflictAnalysisMsg struct {
	inputs     []conflictInput
	report     spec.ConflictReport
	cache      map[baselineKey]commonFiles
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
	cache := maps.Clone(previous.cache)
	return func() tea.Msg { return analyzeConflictInputs(inputs, cache) }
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

func analyzeConflictInputs(inputs []conflictInput, cache map[baselineKey]commonFiles) conflictAnalysisMsg {
	if cache == nil || len(cache) > 24 {
		cache = make(map[baselineKey]commonFiles)
	}
	msg := conflictAnalysisMsg{inputs: inputs, cache: cache}
	var snapshots []*spec.Snapshot
	var baselines []spec.SharedBaseline
	for i, a := range inputs {
		snapshots = append(snapshots, a.snapshot)
		for _, b := range inputs[i+1:] {
			base, ok := sharedBaseline(a, b, cache)
			if ok {
				baselines = append(baselines, base)
			} else {
				msg.incomplete = true
			}
		}
	}
	msg.report = spec.DetectConflicts(snapshots, baselines)
	return msg
}

func sharedBaseline(a, b conflictInput, cache map[baselineKey]commonFiles) (spec.SharedBaseline, bool) {
	if a.group == "" || a.group != b.group || a.top == "" || b.top == "" || a.head == "" || b.head == "" {
		return spec.SharedBaseline{}, false
	}
	key := baselineKey{a.group, min(a.head, b.head), max(a.head, b.head)}
	files, ok := cache[key]
	if !ok {
		var err error
		files, err = readCommonFiles(a, b)
		if err != nil {
			return spec.SharedBaseline{}, false
		}
		cache[key] = files
	}
	base := spec.SharedBaseline{
		FirstRoot: a.snapshot.Root, SecondRoot: b.snapshot.Root, Specs: files.specs, Drafts: files.drafts,
		MissingSpecs: map[string]map[string]bool{
			a.snapshot.Root: missingSpecs(a.snapshot, files.specs),
			b.snapshot.Root: missingSpecs(b.snapshot, files.specs),
		},
	}
	return base, true
}

func readCommonFiles(a, b conflictInput) (commonFiles, error) {
	commit := a.head
	if a.head != b.head {
		var err error
		commit, err = gitx.MergeBase(a.top, a.head, b.head)
		if err != nil {
			return commonFiles{}, err
		}
	}
	dir, err := filepath.Rel(a.top, a.snapshot.Dir)
	if err != nil {
		return commonFiles{}, err
	}
	tree, err := gitx.ReadTree(a.top, commit, filepath.ToSlash(dir), selectBaselineFile)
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
