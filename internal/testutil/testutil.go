// Package testutil has helpers shared by tests.
package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/axelrui/castalia/internal/gitx"
)

// IsolateGit points git at an empty global config so tests do not depend on
// the developer's identity or settings.
func IsolateGit(t *testing.T) {
	t.Helper()
	empty := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", empty)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

// NewRepo creates an empty git repo (branch main) in a temp dir.
func NewRepo(t *testing.T) gitx.Repo {
	t.Helper()
	IsolateGit(t)
	r := gitx.Repo{Dir: t.TempDir()}
	if err := r.Init("main"); err != nil {
		t.Fatal(err)
	}
	return r
}

// Write creates a file (and its folders) under dir.
func Write(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
