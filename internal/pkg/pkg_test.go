package pkg_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/axelrui/castalia/internal/testutil"
)

func newPkg(t *testing.T) *pkg.Package {
	t.Helper()
	testutil.IsolateGit(t)
	p, err := pkg.Init(t.TempDir(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestInitCreatesLayoutAndNestedRepo(t *testing.T) {
	p := newPkg(t)
	for _, f := range []string{"castalia.json", "entries", ".gitignore", ".git"} {
		if _, err := os.Stat(filepath.Join(p.Dir, f)); err != nil {
			t.Errorf("missing %s: %v", f, err)
		}
	}
	if p.Settings.Name != "demo" || p.Settings.Governance != pkg.GovOff {
		t.Errorf("unexpected settings %+v", p.Settings)
	}
	if n, _ := p.Repo().Run("rev-list", "--count", "HEAD"); n != "1" {
		t.Errorf("want 1 commit, got %s", n)
	}
}

func TestInitIsIdempotent(t *testing.T) {
	p := newPkg(t)
	if _, err := pkg.Init(p.Root, "other"); err != nil {
		t.Fatal(err)
	}
	if n, _ := p.Repo().Run("rev-list", "--count", "HEAD"); n != "1" {
		t.Errorf("second init must not commit, got %s commits", n)
	}
	q, _ := pkg.Open(p.Root)
	if q.Settings.Name != "demo" {
		t.Errorf("second init must keep the name, got %q", q.Settings.Name)
	}
}

func TestAddEntryRejectsDuplicateID(t *testing.T) {
	p := newPkg(t)
	e := entry.Entry{ID: "a", Title: "A", Kind: "rule"}
	if err := p.AddEntry(e); err != nil {
		t.Fatal(err)
	}
	if err := p.AddEntry(e); err == nil {
		t.Fatal("expected duplicate error")
	}
}

func TestFindRootWalksUp(t *testing.T) {
	p := newPkg(t)
	sub := filepath.Join(p.Root, "apps", "billing")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := pkg.FindRoot(sub)
	if err != nil || got != p.Root {
		t.Fatalf("got %q, %v; want %q", got, err, p.Root)
	}
}

func TestOpenRejectsInvalidGovernance(t *testing.T) {
	p := newPkg(t)
	os.WriteFile(filepath.Join(p.Dir, pkg.SettingsFile), []byte(`{"name":"x","governance":"wild"}`), 0o644)
	if _, err := pkg.Open(p.Root); err == nil {
		t.Fatal("expected error")
	}
}
