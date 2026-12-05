// Package index loads entries from a source and answers path-filtered queries.
package index

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/axelrui/castalia/internal/gitx"
)

// Raw is an unparsed entry file.
type Raw struct {
	File string
	Data []byte
}

// Source provides the raw entry files of a package version.
type Source interface{ List() ([]Raw, error) }

type workTree struct{ dir string }

// WorkTree reads entries/*.md from the package directory (.castalia).
func WorkTree(dir string) Source { return workTree{dir} }

func (w workTree) List() ([]Raw, error) {
	files, err := os.ReadDir(filepath.Join(w.dir, "entries"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Raw
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".md") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(w.dir, "entries", f.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, Raw{File: f.Name(), Data: b})
	}
	return out, nil
}

type gitRef struct {
	repo gitx.Repo
	ref  string
}

// GitRef reads entries/*.md as they were at a tag or commit.
func GitRef(r gitx.Repo, ref string) Source { return gitRef{r, ref} }

func (g gitRef) List() ([]Raw, error) {
	paths, err := g.repo.ListTree(g.ref, "entries")
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var out []Raw
	for _, p := range paths {
		if !strings.HasSuffix(p, ".md") || strings.Count(p, "/") != 1 {
			continue
		}
		b, err := g.repo.Show(g.ref, p)
		if err != nil {
			return nil, err
		}
		out = append(out, Raw{File: filepath.Base(p), Data: b})
	}
	return out, nil
}
