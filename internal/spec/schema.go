package spec

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// ArtifactState is the readiness state of a schema artifact.
type ArtifactState int

const (
	StateDone ArtifactState = iota
	StateReady
	StateBlocked
)

func (s ArtifactState) String() string {
	switch s {
	case StateDone:
		return "done"
	case StateReady:
		return "ready"
	default:
		return "blocked"
	}
}

// ArtifactStatus is the resolved readiness of one artifact in a change's schema.
type ArtifactStatus struct {
	ID          string
	Generates   string
	State       ArtifactState
	MissingDeps []string // sorted unmet dependency IDs when State == StateBlocked
	FirstMatch  string   // first matching slash-normalized relative path when State == StateDone
	MatchCount  int      // number of matching regular files
	IsGlob      bool     // true when Generates contains glob metacharacters (*, ?, [)
}

func builtinSchema(name string) (SchemaSpec, bool) {
	switch name {
	case "spec-driven", "workspace-planning":
		return SchemaSpec{
			Name: name,
			Artifacts: []ArtifactSpec{
				{ID: "proposal", Generates: "proposal.md"},
				{ID: "specs", Generates: "specs/**/*.md", Requires: []string{"proposal"}},
				{ID: "design", Generates: "design.md", Requires: []string{"proposal"}},
				{ID: "tasks", Generates: "tasks.md", Requires: []string{"specs", "design"}},
			},
			Apply: ApplySpec{
				Requires: []string{"tasks"},
				Tracks:   "tasks.md",
			},
		}, true
	default:
		return SchemaSpec{}, false
	}
}

func effectiveSchemaName(changeSchema, configSchema string, isWorkspace bool) string {
	if changeSchema != "" {
		return changeSchema
	}
	if configSchema != "" {
		return configSchema
	}
	if isWorkspace {
		return "workspace-planning"
	}
	return "spec-driven"
}

type schemaResolver struct {
	projectSchemasDir string
	userSchemasDir    string
	cache             map[string]SchemaSpec
}

func newSchemaResolver(openspecOrWorkspaceDir string) *schemaResolver {
	return &schemaResolver{
		projectSchemasDir: filepath.Join(openspecOrWorkspaceDir, "schemas"),
		userSchemasDir:    userSchemasDir(),
		cache:             make(map[string]SchemaSpec),
	}
}

func userSchemasDir() string {
	if v := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(v) {
		return filepath.Join(v, "openspec", "schemas")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".local", "share", "openspec", "schemas")
	}
	return ""
}

func isValidSchemaName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	return !strings.ContainsAny(name, `/\`) && !strings.Contains(name, "..")
}

func loadSchemaFromDir(baseDir, name string) (SchemaSpec, bool) {
	if baseDir == "" || !isValidSchemaName(name) {
		return SchemaSpec{}, false
	}
	for _, filename := range []string{"schema.yaml", "schema.yml"} {
		p := filepath.Join(baseDir, name, filename)
		info, err := os.Lstat(p)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if s, ok := ParseSchemaYAML(string(data)); ok {
			if s.Name == "" {
				s.Name = name
			}
			return s, true
		}
	}
	return SchemaSpec{}, false
}

func (r *schemaResolver) resolve(name string) SchemaSpec {
	if s, ok := r.cache[name]; ok {
		return s
	}
	var s SchemaSpec
	var ok bool
	if s, ok = loadSchemaFromDir(r.projectSchemasDir, name); !ok {
		if s, ok = loadSchemaFromDir(r.userSchemasDir, name); !ok {
			if s, ok = builtinSchema(name); !ok {
				s, _ = builtinSchema("spec-driven")
			}
		}
	}
	r.cache[name] = s
	return s
}

// topoSortArtifacts orders artifacts in topological build order using Kahn's
// algorithm with lexicographical tie-breaking on ready IDs. Any cycle remnants
// are appended in original declaration order so malformed schemas never hang.
func topoSortArtifacts(artifacts []ArtifactSpec) []ArtifactSpec {
	if len(artifacts) <= 1 {
		return slices.Clone(artifacts)
	}
	byID := make(map[string]int, len(artifacts))
	unique := make([]ArtifactSpec, 0, len(artifacts))
	for _, a := range artifacts {
		if _, dup := byID[a.ID]; dup {
			continue
		}
		byID[a.ID] = len(unique)
		unique = append(unique, a)
	}

	inDegree := make([]int, len(unique))
	dependents := make([][]int, len(unique))
	for i, a := range unique {
		seenDep := make(map[int]bool, len(a.Requires))
		for _, req := range a.Requires {
			depIdx, ok := byID[req]
			if !ok || depIdx == i || seenDep[depIdx] {
				continue
			}
			seenDep[depIdx] = true
			inDegree[i]++
			dependents[depIdx] = append(dependents[depIdx], i)
		}
	}

	var ready []int
	for i, deg := range inDegree {
		if deg == 0 {
			ready = append(ready, i)
		}
	}

	ordered := make([]ArtifactSpec, 0, len(unique))
	emitted := make([]bool, len(unique))
	for len(ready) > 0 {
		sort.Slice(ready, func(i, j int) bool { return unique[ready[i]].ID < unique[ready[j]].ID })
		cur := ready[0]
		ready = ready[1:]
		emitted[cur] = true
		ordered = append(ordered, unique[cur])
		for _, next := range dependents[cur] {
			inDegree[next]--
			if inDegree[next] == 0 {
				ready = append(ready, next)
			}
		}
	}
	for i, a := range unique {
		if !emitted[i] {
			ordered = append(ordered, a)
		}
	}
	return ordered
}

func isGlobPattern(pattern string) bool {
	return strings.ContainsAny(pattern, "*?[")
}

// matchSchemaPattern matches a slash-normalized relative file path against a
// schema's generates pattern. Glob patterns exclude dotfiles and dot-directories.
func matchSchemaPattern(pattern, rel string) bool {
	pat := strings.TrimPrefix(filepath.ToSlash(pattern), "./")
	p := strings.TrimPrefix(filepath.ToSlash(rel), "./")
	if pat == "" || p == "" {
		return false
	}
	if !isGlobPattern(pat) {
		return p == pat
	}
	pathSegs := strings.Split(p, "/")
	for _, seg := range pathSegs {
		if strings.HasPrefix(seg, ".") {
			return false
		}
	}
	patSegs := strings.Split(pat, "/")
	return matchGlobSegments(patSegs, pathSegs)
}

func matchGlobSegments(patSegs, pathSegs []string) bool {
	m, n := len(patSegs), len(pathSegs)
	// dp[i][j] reports whether patSegs[i:] matches pathSegs[j:].
	dp := make([][]bool, m+1)
	for i := range dp {
		dp[i] = make([]bool, n+1)
	}
	dp[m][n] = true
	for i := m - 1; i >= 0; i-- {
		if patSegs[i] == "**" {
			dp[i][n] = dp[i+1][n]
		}
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if patSegs[i] == "**" {
				dp[i][j] = dp[i+1][j] || dp[i][j+1]
			} else if ok, err := path.Match(patSegs[i], pathSegs[j]); err == nil && ok {
				dp[i][j] = dp[i+1][j+1]
			}
		}
	}
	return dp[0][0]
}

// computeArtifactStatuses computes topological artifact readiness states for a
// change given its schema and the relative paths of regular files in the change dir.
func computeArtifactStatuses(schema SchemaSpec, relFiles []string) []ArtifactStatus {
	ordered := topoSortArtifacts(schema.Artifacts)
	if len(ordered) == 0 {
		return nil
	}
	files := slices.Clone(relFiles)
	sort.Strings(files)

	statuses := make([]ArtifactStatus, len(ordered))
	done := make(map[string]bool, len(ordered))
	for i, art := range ordered {
		st := ArtifactStatus{
			ID:        art.ID,
			Generates: art.Generates,
			IsGlob:    isGlobPattern(art.Generates),
			State:     StateBlocked,
		}
		for _, rel := range files {
			if matchSchemaPattern(art.Generates, rel) {
				if st.MatchCount == 0 {
					st.FirstMatch = rel
				}
				st.MatchCount++
			}
		}
		if st.MatchCount > 0 {
			st.State = StateDone
			done[art.ID] = true
		}
		statuses[i] = st
	}
	for i, art := range ordered {
		if statuses[i].State == StateDone {
			continue
		}
		var missing []string
		seen := make(map[string]bool, len(art.Requires))
		for _, dep := range art.Requires {
			if dep == "" || seen[dep] || done[dep] {
				continue
			}
			seen[dep] = true
			missing = append(missing, dep)
		}
		if len(missing) == 0 {
			statuses[i].State = StateReady
		} else {
			sort.Strings(missing)
			statuses[i].State = StateBlocked
			statuses[i].MissingDeps = missing
		}
	}
	return statuses
}
