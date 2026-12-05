package gitx_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/axelrui/castalia/internal/testutil"
)

func TestCommitReturnsFalseWhenNothingChanged(t *testing.T) {
	r := testutil.NewRepo(t)
	testutil.Write(t, r.Dir, "a.txt", "a")
	if ok, err := r.Commit("first"); err != nil || !ok {
		t.Fatalf("first commit: %v, %v", ok, err)
	}
	if ok, err := r.Commit("again"); err != nil || ok {
		t.Fatalf("second commit should be a no-op: %v, %v", ok, err)
	}
}

func TestLastCommitTimeForPaths(t *testing.T) {
	r := testutil.NewRepo(t)
	testutil.Write(t, r.Dir, "a.txt", "a")
	r.Commit("a")
	if tm, found, err := r.LastCommitTime([]string{"a.txt"}); err != nil || !found || tm.IsZero() {
		t.Fatalf("got %v, %v, %v", tm, found, err)
	}
	if _, found, err := r.LastCommitTime([]string{"missing.txt"}); err != nil || found {
		t.Fatalf("missing path: found=%v err=%v", found, err)
	}
}

func TestShowAndListTreeAtTag(t *testing.T) {
	r := testutil.NewRepo(t)
	testutil.Write(t, r.Dir, "entries/x.md", "old\n")
	r.Commit("v1")
	if err := r.Tag("v1.0.0"); err != nil {
		t.Fatal(err)
	}
	testutil.Write(t, r.Dir, "entries/x.md", "new\n")
	r.Commit("v2")

	b, err := r.Show("v1.0.0", "entries/x.md")
	if err != nil || string(b) != "old\n" {
		t.Fatalf("Show: %q, %v", b, err)
	}
	files, err := r.ListTree("v1.0.0", "entries")
	if err != nil || len(files) != 1 || files[0] != "entries/x.md" {
		t.Fatalf("ListTree: %v, %v", files, err)
	}
}

func TestLsFilesExcludesIgnored(t *testing.T) {
	r := testutil.NewRepo(t)
	testutil.Write(t, r.Dir, ".gitignore", "ignored.txt\n")
	testutil.Write(t, r.Dir, "kept.txt", "k")
	testutil.Write(t, r.Dir, "ignored.txt", "i")
	files, err := r.LsFiles()
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(files, ",")
	if !strings.Contains(all, "kept.txt") || strings.Contains(all, "ignored.txt") {
		t.Fatalf("unexpected files: %v", files)
	}
}

func TestCommitKeepsConfiguredIdentity(t *testing.T) {
	r := testutil.NewRepo(t)
	r.Run("config", "user.name", "Real Author")
	r.Run("config", "user.email", "real@example.com")
	testutil.Write(t, r.Dir, "a.txt", "a")
	r.Commit("a")
	if got, _ := r.Run("log", "-1", "--format=%an"); got != "Real Author" {
		t.Fatalf("author = %q", got)
	}
}

func TestCommitFallsBackToCastaliaIdentity(t *testing.T) {
	r := testutil.NewRepo(t)
	testutil.Write(t, r.Dir, "a.txt", "a")
	r.Commit("a")
	if got, _ := r.Run("log", "-1", "--format=%an"); got != "castalia" {
		t.Fatalf("author = %q", got)
	}
}

func TestInheritedGitDirDoesNotRedirectCommands(t *testing.T) {
	other := testutil.NewRepo(t)
	r := testutil.NewRepo(t)
	t.Setenv("GIT_DIR", filepath.Join(other.Dir, ".git"))
	if got, err := r.Run("rev-parse", "--git-dir"); err != nil || got != ".git" {
		t.Fatalf("got %q, %v", got, err)
	}
}
