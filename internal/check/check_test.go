package check_test

import (
	"strings"
	"testing"
	"time"

	"github.com/axelrui/castalia/internal/check"
	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/axelrui/castalia/internal/testutil"
)

// gitProject returns a package whose project root is a git repo with one
// committed code file.
func gitProject(t *testing.T) *pkg.Package {
	t.Helper()
	r := testutil.NewRepo(t)
	testutil.Write(t, r.Dir, "apps/x/a.ts", "x")
	testutil.Write(t, r.Dir, "packages/money/round.ts", "x")
	if _, err := r.Commit("code"); err != nil {
		t.Fatal(err)
	}
	p, err := pkg.Init(r.Dir, "demo")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func find(fs []check.Finding, id, sub string) bool {
	for _, f := range fs {
		if f.ID == id && strings.Contains(f.Msg, sub) {
			return true
		}
	}
	return false
}

func run(t *testing.T, p *pkg.Package) []check.Finding {
	t.Helper()
	fs, err := check.Run(p)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func TestDuplicateIDsAreErrors(t *testing.T) {
	p := gitProject(t)
	body := string(entry.Entry{ID: "same", Title: "T", Kind: "rule"}.Marshal())
	testutil.Write(t, p.Dir, "entries/a.md", body)
	testutil.Write(t, p.Dir, "entries/b.md", body)
	fs := run(t, p)
	if !check.HasErrors(fs) || !find(fs, "b.md", "match its id") {
		t.Fatalf("findings: %+v", fs)
	}
}

func TestMalformedEntryIsErrorAndOthersStillChecked(t *testing.T) {
	p := gitProject(t)
	testutil.Write(t, p.Dir, "entries/bad.md", "nope")
	p.AddEntry(entry.Entry{ID: "ok", Title: "T", Kind: "rule", Scope: []string{"zzz/**"}})
	fs := run(t, p)
	if !find(fs, "bad.md", "frontmatter") || !find(fs, "ok", "scope matches no project file") {
		t.Fatalf("findings: %+v", fs)
	}
}

func TestScopeMatchingNothingWarns(t *testing.T) {
	p := gitProject(t)
	p.AddEntry(entry.Entry{ID: "none", Title: "T", Kind: "rule", Scope: []string{"apps/nothing/**"}})
	p.AddEntry(entry.Entry{ID: "some", Title: "T", Kind: "rule", Scope: []string{"apps/x/**"}})
	fs := run(t, p)
	if !find(fs, "none", "matches no project file") || find(fs, "some", "matches no project file") {
		t.Fatalf("findings: %+v", fs)
	}
}

func TestStaleRefWarnsWhenCodeChangedAfterReviewed(t *testing.T) {
	p := gitProject(t)
	p.AddEntry(entry.Entry{ID: "old", Title: "T", Kind: "rule", Refs: []string{"packages/money/round.ts"}, Reviewed: "2000-01-01"})
	if fs := run(t, p); !find(fs, "old", "stale") {
		t.Fatalf("findings: %+v", fs)
	}
}

func TestFreshRefDoesNotWarn(t *testing.T) {
	p := gitProject(t)
	today := time.Now().UTC().Format("2006-01-02")
	p.AddEntry(entry.Entry{ID: "fresh", Title: "T", Kind: "rule", Refs: []string{"packages/money/round.ts"}, Reviewed: today})
	if fs := run(t, p); find(fs, "fresh", "stale") {
		t.Fatalf("findings: %+v", fs)
	}
}

func TestMissingRefAndUnknownSupersedesWarn(t *testing.T) {
	p := gitProject(t)
	p.AddEntry(entry.Entry{ID: "dangling", Title: "T", Kind: "rule", Refs: []string{"gone.ts"}, Supersedes: []string{"ghost"}})
	fs := run(t, p)
	if !find(fs, "dangling", "does not exist") || !find(fs, "dangling", "unknown entry") {
		t.Fatalf("findings: %+v", fs)
	}
}

func TestNonGitProjectSkipsGitChecksWithWarning(t *testing.T) {
	testutil.IsolateGit(t)
	p, err := pkg.Init(t.TempDir(), "nogit")
	if err != nil {
		t.Fatal(err)
	}
	p.AddEntry(entry.Entry{ID: "a", Title: "T", Kind: "rule", Scope: []string{"x/**"}, Refs: []string{"x/y.ts"}, Reviewed: "2000-01-01"})
	fs := run(t, p)
	if check.HasErrors(fs) || !find(fs, "", "not a git repository") || find(fs, "a", "stale") || find(fs, "a", "matches no project file") {
		t.Fatalf("findings: %+v", fs)
	}
}
