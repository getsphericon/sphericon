package coupling

import (
	"cmp"
	"context"
	"fmt"
	"os/exec"
	"path"
	"slices"
	"strings"
)

const (
	// widest is how many modules a commit changes at most to say something of any two of them: a
	// rename or a new lint rule touches many that have nothing to do with each other.
	widest = 12
	// fewest is how many commits two modules share at least: below it the pair is chance.
	fewest = 4
	// share is the part of the commits of the module that changed less that the two have in common at
	// least, as one in share: two busy modules meet in a few commits by chance.
	share = 3
	// commitMark starts the line of each commit in the log; no path starts with it.
	commitMark = "commit:"
)

// Pair is two modules that changed in the same commits.
type Pair struct {
	A, B Module
	// Together counts the commits that changed both, Rarer those of the module that changed less.
	Together, Rarer int
}

// history is the log ChangedTogether reads, of the commits since the moment.
func history(ctx context.Context, root, since string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "log", "--since="+since, "--no-merges", "--no-renames", "--format="+commitMark+"%h", "--name-only", "--", "*.go")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("read the history: %w", err)
	}
	return string(out), nil
}

// ChangedTogether finds the pairs of modules of the code that share commits of the log, the ones
// that share most of theirs first. The log holds a line `commit:<hash>` for each commit, then a line
// for each file it changed. Tests and generated files do not count, and neither does a commit wide
// enough to be a sweep.
func ChangedTogether(log string, c Code) []Pair {
	commits, together := map[Module]int{}, map[[2]Module]int{}
	for _, changed := range changedModules(log, c) {
		if len(changed) > widest {
			continue
		}
		for i, a := range changed {
			commits[a]++
			for _, b := range changed[i+1:] {
				together[[2]Module{a, b}]++
			}
		}
	}
	var pairs []Pair
	for key, shared := range together {
		rarer := min(commits[key[0]], commits[key[1]])
		if shared >= fewest && shared*share >= rarer {
			pairs = append(pairs, Pair{A: key[0], B: key[1], Together: shared, Rarer: rarer})
		}
	}
	slices.SortFunc(pairs, func(a, b Pair) int {
		return cmp.Or(
			cmp.Compare(b.Together*a.Rarer, a.Together*b.Rarer), cmp.Compare(b.Together, a.Together),
			cmp.Compare(a.A, b.A), cmp.Compare(a.B, b.B),
		)
	})
	return pairs
}

// changedModules are the modules of each commit of the log, sorted, by the files that count. A
// module the code no longer holds is left out.
func changedModules(log string, c Code) [][]Module {
	var commits [][]Module
	for line := range strings.Lines(log) {
		file := strings.TrimSpace(line)
		if strings.HasPrefix(file, commitMark) {
			commits = append(commits, nil)
			continue
		}
		if len(commits) == 0 || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") || strings.HasSuffix(file, "_gen.go") {
			continue
		}
		m := ModuleOf(path.Dir(file))
		if _, held := c.imports[m]; held {
			commits[len(commits)-1] = append(commits[len(commits)-1], m)
		}
	}
	for i, changed := range commits {
		slices.Sort(changed)
		commits[i] = slices.Compact(changed)
	}
	return commits
}
