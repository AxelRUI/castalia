package index_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/index"
	"github.com/axelrui/castalia/internal/testutil"
)

func writeEntry(t *testing.T, dir string, e entry.Entry) {
	t.Helper()
	testutil.Write(t, dir, "entries/"+e.ID+".md", string(e.Marshal()))
}

func load(t *testing.T, dir string) (*index.Index, []index.Problem) {
	t.Helper()
	idx, problems, err := index.Load(index.WorkTree(dir))
	if err != nil {
		t.Fatal(err)
	}
	return idx, problems
}

func ids(s []index.Summary) []string {
	var out []string
	for _, x := range s {
		out = append(out, x.ID)
	}
	return out
}

func fixture(t *testing.T) string {
	dir := t.TempDir()
	writeEntry(t, dir, entry.Entry{ID: "global-rule", Title: "Global", Kind: "rule"})
	writeEntry(t, dir, entry.Entry{ID: "billing-rule", Title: "Billing money", Kind: "rule", Scope: []string{"apps/billing/**"}, Tags: []string{"money"}, Body: "round half-even"})
	writeEntry(t, dir, entry.Entry{ID: "other-rule", Title: "Other", Kind: "rule", Scope: []string{"apps/other/**"}})
	return dir
}

func TestForIncludesGlobalAndScoped(t *testing.T) {
	idx, _ := load(t, fixture(t))
	got := ids(idx.For("apps/billing/src/x.ts"))
	if len(got) != 2 || got[0] != "billing-rule" || got[1] != "global-rule" {
		t.Fatalf("got %v", got)
	}
}

func TestForOutsideProjectReturnsOnlyGlobal(t *testing.T) {
	idx, _ := load(t, fixture(t))
	if got := ids(idx.For("")); len(got) != 1 || got[0] != "global-rule" {
		t.Fatalf("got %v", got)
	}
}

func TestLoadSkipsMalformedEntryAndReportsProblem(t *testing.T) {
	dir := fixture(t)
	testutil.Write(t, dir, "entries/broken.md", "no frontmatter at all")
	idx, problems := load(t, dir)
	if len(problems) != 1 || problems[0].File != "broken.md" {
		t.Fatalf("problems: %+v", problems)
	}
	if len(idx.All()) != 3 {
		t.Fatalf("good entries must still load, got %d", len(idx.All()))
	}
}

func TestLoadReportsDuplicateIDs(t *testing.T) {
	dir := fixture(t)
	testutil.Write(t, dir, "entries/zzz.md", string(entry.Entry{ID: "global-rule", Title: "Dup", Kind: "rule"}.Marshal()))
	_, problems := load(t, dir)
	if len(problems) != 1 || problems[0].File != "zzz.md" {
		t.Fatalf("problems: %+v", problems)
	}
}

func TestLoadRejectsFileNameThatDiffersFromID(t *testing.T) {
	dir := fixture(t)
	testutil.Write(t, dir, "entries/foo.md", string(entry.Entry{ID: "bar", Title: "Bar", Kind: "rule"}.Marshal()))
	idx, problems := load(t, dir)
	if len(problems) != 1 || problems[0].File != "foo.md" {
		t.Fatalf("problems: %+v", problems)
	}
	if _, ok := idx.Get("bar"); ok {
		t.Fatal("mismatched entry must not be served")
	}
}

func TestEmptyPackageReturnsEmptyIndex(t *testing.T) {
	for _, dir := range []string{t.TempDir(), func() string {
		d := t.TempDir()
		os.MkdirAll(filepath.Join(d, "entries"), 0o755)
		return d
	}()} {
		idx, problems := load(t, dir)
		if len(idx.For("apps/x")) != 0 || len(idx.Search("x", "")) != 0 || len(problems) != 0 {
			t.Fatal("expected empty index")
		}
	}
}

func TestSearchRanksTitleBeforeBody(t *testing.T) {
	dir := t.TempDir()
	writeEntry(t, dir, entry.Entry{ID: "a-body", Title: "Alpha", Kind: "rule", Body: "mentions rounding here"})
	writeEntry(t, dir, entry.Entry{ID: "b-title", Title: "Rounding policy", Kind: "rule"})
	idx, _ := load(t, dir)
	got := ids(idx.Search("ROUNDING", ""))
	if len(got) != 2 || got[0] != "b-title" || got[1] != "a-body" {
		t.Fatalf("got %v", got)
	}
}

func TestGitRefSourceReadsTaggedVersion(t *testing.T) {
	r := testutil.NewRepo(t)
	writeEntry(t, r.Dir, entry.Entry{ID: "old", Title: "Old", Kind: "rule"})
	r.Commit("v1")
	r.Tag("v1.0.0")
	writeEntry(t, r.Dir, entry.Entry{ID: "new", Title: "New", Kind: "rule"})
	r.Commit("v2")
	idx, _, err := index.Load(index.GitRef(r, "v1.0.0"))
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(idx.For("")); len(got) != 1 || got[0] != "old" {
		t.Fatalf("got %v", got)
	}
}
