// Package check validates a package and warns about stale or dangling context.
package check

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/axelrui/castalia/internal/gitx"
	"github.com/axelrui/castalia/internal/index"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/axelrui/castalia/internal/scope"
)

// Finding levels.
const (
	Error = "error"
	Warn  = "warn"
)

// Finding is one result of Run.
type Finding struct{ Level, ID, Msg string }

// HasErrors reports whether any finding is an error.
func HasErrors(fs []Finding) bool {
	for _, f := range fs {
		if f.Level == Error {
			return true
		}
	}
	return false
}

// Run checks the package. The project's git repo is only read.
func Run(p *pkg.Package) ([]Finding, error) {
	idx, problems, err := index.Load(index.WorkTree(p.Dir))
	if err != nil {
		return nil, err
	}
	var out []Finding
	for _, pr := range problems {
		out = append(out, Finding{Error, pr.File, pr.Err.Error()})
	}

	project := gitx.Repo{Dir: p.Root}
	inside := project.Inside()
	var files []string
	if inside {
		if files, err = project.LsFiles(); err != nil {
			return nil, err
		}
	} else {
		out = append(out, Finding{Warn, "", "project is not a git repository: skipped scope and stale-refs checks"})
	}

	for _, e := range idx.All() {
		for _, s := range e.Supersedes {
			if _, ok := idx.Get(s); !ok {
				out = append(out, Finding{Warn, e.ID, fmt.Sprintf("supersedes unknown entry %q", s)})
			}
		}
		if inside && len(e.Scope) > 0 && !matchesAny(e.Scope, files) {
			out = append(out, Finding{Warn, e.ID, "scope matches no project file"})
		}
		var existing []string
		for _, r := range e.Refs {
			if _, err := os.Stat(filepath.Join(p.Root, filepath.FromSlash(r))); err != nil {
				out = append(out, Finding{Warn, e.ID, fmt.Sprintf("ref %q does not exist", r)})
				continue
			}
			existing = append(existing, r)
		}
		if inside && e.Reviewed != "" {
			t, found, err := project.LastCommitTime(existing)
			if err != nil {
				return nil, err
			}
			if found && stale(t, e.Reviewed) {
				out = append(out, Finding{Warn, e.ID, fmt.Sprintf("stale: code in refs changed on %s, after reviewed %s", t.UTC().Format("2006-01-02"), e.Reviewed)})
			}
		}
	}
	return out, nil
}

func stale(commit time.Time, reviewed string) bool {
	return commit.UTC().Format("2006-01-02") > reviewed
}

func matchesAny(globs, files []string) bool {
	for _, f := range files {
		if scope.Applies(globs, f) {
			return true
		}
	}
	return false
}
