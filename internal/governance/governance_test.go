package governance_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/governance"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/axelrui/castalia/internal/testutil"
)

func newPkg(t *testing.T, level string) *pkg.Package {
	t.Helper()
	testutil.IsolateGit(t)
	p, err := pkg.Init(t.TempDir(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	cfg := `{"name":"demo","governance":"` + level + `"}`
	if err := os.WriteFile(filepath.Join(p.Dir, pkg.SettingsFile), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	// Commit the settings change so only the entry is pending in the tests.
	p.Repo().Commit("set governance")
	p, err = pkg.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func addEntry(t *testing.T, p *pkg.Package, id string) {
	t.Helper()
	if err := p.AddEntry(entry.Entry{ID: id, Title: "T", Kind: "rule"}); err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, p *pkg.Package, ref string) string {
	t.Helper()
	n, err := p.Repo().Run("rev-list", "--count", ref)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSaveOffCommitsOnMain(t *testing.T) {
	p := newPkg(t, "off")
	addEntry(t, p, "a")
	res, err := governance.Save(p, "Add a")
	if err != nil || !res.Committed || res.Branch != "main" {
		t.Fatalf("got %+v, %v", res, err)
	}
	if count(t, p, "main") != "3" {
		t.Errorf("want 3 commits on main, got %s", count(t, p, "main"))
	}
}

func TestSaveReviewCreatesBranchAndReturnsToMain(t *testing.T) {
	p := newPkg(t, "review")
	addEntry(t, p, "a")
	res, err := governance.Save(p, "Add billing rule")
	if err != nil || !res.Committed || res.Pushed {
		t.Fatalf("got %+v, %v", res, err)
	}
	if !strings.HasPrefix(res.Branch, "castalia/add-billing-rule-") {
		t.Errorf("unexpected branch %q", res.Branch)
	}
	if cur, _ := p.Repo().CurrentBranch(); cur != "main" {
		t.Errorf("must return to main, on %q", cur)
	}
	if count(t, p, res.Branch) != "3" || count(t, p, "main") != "2" {
		t.Errorf("branch has %s commits, main has %s", count(t, p, res.Branch), count(t, p, "main"))
	}
}

func TestSaveStrictFails(t *testing.T) {
	p := newPkg(t, "strict")
	if _, err := governance.Save(p, "x"); err == nil || !strings.Contains(err.Error(), "not implemented") {
		t.Fatalf("got %v", err)
	}
}

func TestSaveWithNothingToCommitSucceedsWithoutCommit(t *testing.T) {
	p := newPkg(t, "off")
	res, err := governance.Save(p, "nothing")
	if err != nil || res.Committed {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestSaveRefusesWhenCheckHasErrors(t *testing.T) {
	p := newPkg(t, "off")
	testutil.Write(t, p.Dir, "entries/bad.md", "no frontmatter")
	if _, err := governance.Save(p, "x"); err == nil || !strings.Contains(err.Error(), "bad.md") {
		t.Fatalf("got %v", err)
	}
}

func TestReleaseRejectsBadTag(t *testing.T) {
	p := newPkg(t, "off")
	for _, tag := range []string{"1.0.0", "v1", "v1.0", "latest"} {
		if governance.Release(p, tag) == nil {
			t.Errorf("tag %q should be rejected", tag)
		}
	}
}

func TestReleaseTagsSavedState(t *testing.T) {
	p := newPkg(t, "off")
	if err := governance.Release(p, "v1.0.0"); err != nil {
		t.Fatal(err)
	}
	if out, _ := p.Repo().Run("tag", "--list", "v1.0.0"); out != "v1.0.0" {
		t.Fatalf("tag missing: %q", out)
	}
	addEntry(t, p, "a")
	if governance.Release(p, "v1.1.0") == nil {
		t.Fatal("release must refuse unsaved changes")
	}
}
