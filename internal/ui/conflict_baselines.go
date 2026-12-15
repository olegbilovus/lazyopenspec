package ui

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

const baselineWorkers = 4

type baselineKey struct{ group, first, second string }
type baselineTreeKey struct{ group, commit string }

// Published cache entries are immutable. A baseline pass retains the successful
// lookups it used, bounding retention to the last worktree comparison.
type baselineCache struct {
	ancestors map[baselineKey]string
	trees     map[baselineTreeKey]commonFiles
}

type baselineGit struct {
	mergeBase func(top, first, second string) (string, error)
	readFiles func(top, commit, dir string) (commonFiles, error)
}

type baselinePair struct {
	left, right int
	heads       baselineKey
	tree        baselineTreeKey
}

type baselineLocation struct{ top, dir string }

func resolveConflictBaselines(inputs []conflictInput, previous *baselineCache, git baselineGit) ([]spec.SharedBaseline, *baselineCache, bool) {
	pairs, incomplete := planBaselinePairs(inputs)
	if len(pairs) == 0 {
		return nil, previous, incomplete
	}
	if previous == nil {
		previous = &baselineCache{}
	}
	locations := baselineLocations(inputs)
	ancestors := resolveAncestors(pairs, previous.ancestors, locations, git)
	trees := resolveBaselineTrees(pairs, ancestors, previous.trees, locations, git)
	baselines := assembleBaselines(inputs, pairs, trees)
	return baselines, &baselineCache{ancestors: ancestors, trees: trees}, incomplete || len(baselines) != len(pairs)
}

func planBaselinePairs(inputs []conflictInput) ([]baselinePair, bool) {
	var pairs []baselinePair
	incomplete := false
	for i, a := range inputs {
		for j := i + 1; j < len(inputs); j++ {
			b := inputs[j]
			if a.group == "" || a.group != b.group || a.top == "" || b.top == "" || a.head == "" || b.head == "" {
				incomplete = true
				continue
			}
			key := baselineKey{a.group, min(a.head, b.head), max(a.head, b.head)}
			pairs = append(pairs, baselinePair{left: i, right: j, heads: key})
		}
	}
	return pairs, incomplete
}

func baselineLocations(inputs []conflictInput) map[string]baselineLocation {
	locations := make(map[string]baselineLocation)
	for _, input := range inputs {
		if input.group == "" || input.top == "" || locations[input.group].top != "" {
			continue
		}
		// Linked checkouts share Git objects. Pick a checkout that is still
		// accessible even if a different member disappeared after loading.
		if info, err := os.Stat(input.top); err != nil || !info.IsDir() {
			continue
		}
		if dir, err := filepath.Rel(input.top, input.snapshot.Dir); err == nil {
			locations[input.group] = baselineLocation{input.top, filepath.ToSlash(dir)}
		}
	}
	return locations
}

func resolveAncestors(pairs []baselinePair, previous map[baselineKey]string, locations map[string]baselineLocation, git baselineGit) map[baselineKey]string {
	keys := make(map[baselineKey]struct{})
	for _, pair := range pairs {
		if key := pair.heads; key.first != key.second {
			keys[key] = struct{}{}
		}
	}
	return lookupBaselines(keys, previous, func(key baselineKey) (string, bool) {
		if loc, ok := locations[key.group]; ok {
			commit, err := git.mergeBase(loc.top, key.first, key.second)
			return commit, err == nil && commit != ""
		}
		return "", false
	})
}

func resolveBaselineTrees(pairs []baselinePair, ancestors map[baselineKey]string, previous map[baselineTreeKey]commonFiles, locations map[string]baselineLocation, git baselineGit) map[baselineTreeKey]commonFiles {
	keys := make(map[baselineTreeKey]struct{})
	for i := range pairs {
		heads := pairs[i].heads
		commit := heads.first
		if heads.first != heads.second {
			commit = ancestors[heads]
		}
		if commit != "" {
			key := baselineTreeKey{heads.group, commit}
			pairs[i].tree = key
			keys[key] = struct{}{}
		}
	}
	return lookupBaselines(keys, previous, func(key baselineTreeKey) (commonFiles, bool) {
		if loc, ok := locations[key.group]; ok {
			files, err := git.readFiles(loc.top, key.commit, loc.dir)
			return files, err == nil
		}
		return commonFiles{}, false
	})
}

func assembleBaselines(inputs []conflictInput, pairs []baselinePair, trees map[baselineTreeKey]commonFiles) []spec.SharedBaseline {
	type absenceKey struct {
		input int
		tree  baselineTreeKey
	}
	absences := make(map[absenceKey]map[string]bool)
	missing := func(i int, key baselineTreeKey, files commonFiles) map[string]bool {
		cacheKey := absenceKey{i, key}
		if found, ok := absences[cacheKey]; ok {
			return found
		}
		found := missingSpecs(inputs[i].snapshot, files.specs)
		absences[cacheKey] = found
		return found
	}
	baselines := make([]spec.SharedBaseline, 0, len(pairs))
	for _, pair := range pairs {
		files, ok := trees[pair.tree]
		if !ok {
			continue
		}
		a, b := inputs[pair.left].snapshot.Root, inputs[pair.right].snapshot.Root
		baselines = append(baselines, spec.SharedBaseline{
			FirstRoot: a, SecondRoot: b, Specs: files.specs, Drafts: files.drafts,
			MissingSpecs: map[string]map[string]bool{
				a: missing(pair.left, pair.tree, files), b: missing(pair.right, pair.tree, files),
			},
		})
	}
	return baselines
}

func lookupBaselines[K comparable, V any](keys map[K]struct{}, cached map[K]V, lookup func(K) (V, bool)) map[K]V {
	resolved := make(map[K]V, len(keys))
	var pending []K
	for key := range keys {
		if value, ok := cached[key]; ok {
			resolved[key] = value
		} else {
			pending = append(pending, key)
		}
	}
	if len(pending) == 0 {
		return resolved
	}
	results := make([]struct {
		value V
		ok    bool
	}, len(pending))
	count := min(baselineWorkers, len(pending))
	work := func(offset int) {
		for i := offset; i < len(pending); i += count {
			results[i].value, results[i].ok = lookup(pending[i])
		}
	}
	var workers sync.WaitGroup
	for i := 1; i < count; i++ {
		workers.Go(func() { work(i) })
	}
	work(0)
	workers.Wait()
	for i, result := range results {
		if result.ok {
			resolved[pending[i]] = result.value
		}
	}
	return resolved
}
