package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/axelrui/castalia/internal/testutil"
)

// run executes the CLI in the current directory and returns stdout and stderr.
func run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	cmd := NewRootCmd()
	var out, errb bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), errb.String(), err
}

func TestInitCommandWarnsWhenProjectDoesNotIgnorePackage(t *testing.T) {
	project := testutil.NewRepo(t)
	t.Chdir(project.Dir)
	out, _, err := run(t, "init")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, ".castalia/") || !strings.Contains(out, ".gitignore") {
		t.Errorf("expected ignore advice, got %q", out)
	}
	if _, err := os.Stat(filepath.Join(project.Dir, ".gitignore")); err == nil {
		t.Error("init must not modify the project's files")
	}
}

func TestNewCommandCreatesEntry(t *testing.T) {
	testutil.IsolateGit(t)
	t.Chdir(t.TempDir())
	if _, _, err := run(t, "init"); err != nil {
		t.Fatal(err)
	}
	out, _, err := run(t, "new", "billing-rounding", "--title", "Round half-even", "--scope", "apps/billing/**")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(strings.TrimSpace(out)); err != nil {
		t.Fatalf("entry file missing: %v", err)
	}
}
