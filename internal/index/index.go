package index

import (
	"fmt"
	"sort"
	"strings"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/scope"
)

// Summary is what an agent sees before asking for an entry's body.
type Summary struct {
	ID, Title, Kind string
	Tags, Scope     []string
}

// Line renders "id [kind] title (tags)".
func (s Summary) Line() string {
	l := fmt.Sprintf("%s [%s] %s", s.ID, s.Kind, s.Title)
	if len(s.Tags) > 0 {
		l += " (" + strings.Join(s.Tags, ", ") + ")"
	}
	return l
}

// Problem is an entry file that was skipped.
type Problem struct {
	File string
	Err  error
}

// Index holds the valid entries of one package version.
type Index struct {
	entries []entry.Entry // sorted by kind, then id
	byID    map[string]entry.Entry
}

// Load parses every file. Bad entries (and duplicate ids after the first) are
// excluded and returned as Problems; they never fail the load.
func Load(src Source) (*Index, []Problem, error) {
	raws, err := src.List()
	if err != nil {
		return nil, nil, err
	}
	idx := &Index{byID: map[string]entry.Entry{}}
	var problems []Problem
	for _, r := range raws {
		e, err := entry.Parse(r.Data)
		if err == nil {
			err = e.Validate()
		}
		if err == nil {
			if _, dup := idx.byID[e.ID]; dup {
				err = fmt.Errorf("duplicate id %q", e.ID)
			} else if r.File != e.ID+".md" {
				err = fmt.Errorf("file name must match its id: expected %s.md", e.ID)
			}
		}
		if err != nil {
			problems = append(problems, Problem{File: r.File, Err: err})
			continue
		}
		idx.byID[e.ID] = e
		idx.entries = append(idx.entries, e)
	}
	sort.SliceStable(idx.entries, func(i, j int) bool {
		a, b := idx.entries[i], idx.entries[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.ID < b.ID
	})
	return idx, problems, nil
}

// All returns every entry.
func (i *Index) All() []entry.Entry { return i.entries }

// Get returns an entry by exact id.
func (i *Index) Get(id string) (entry.Entry, bool) { e, ok := i.byID[id]; return e, ok }

func summarize(e entry.Entry) Summary {
	return Summary{ID: e.ID, Title: e.Title, Kind: e.Kind, Tags: e.Tags, Scope: e.Scope}
}

// For returns global entries plus those whose scope matches path (a
// project-relative path; "" means no path, so only global entries).
func (i *Index) For(path string) []Summary {
	var out []Summary
	for _, e := range i.entries {
		if scope.Applies(e.Scope, path) {
			out = append(out, summarize(e))
		}
	}
	return out
}

// Search matches the query case-insensitively among the entries For(path)
// returns: id, title and tag matches first, then body matches.
func (i *Index) Search(query, path string) []Summary {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return i.For(path)
	}
	var head, tail []Summary
	for _, e := range i.entries {
		if !scope.Applies(e.Scope, path) {
			continue
		}
		meta := strings.ToLower(e.ID + " " + e.Title + " " + strings.Join(e.Tags, " "))
		switch {
		case strings.Contains(meta, q):
			head = append(head, summarize(e))
		case strings.Contains(strings.ToLower(e.Body), q):
			tail = append(tail, summarize(e))
		}
	}
	return append(head, tail...)
}
