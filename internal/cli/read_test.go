package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/axelrui/castalia/internal/testutil"
)

// project creates a package with a global entry, a billing entry and an
// "other" entry, and moves the test into apps/billing.
func project(t *testing.T) *pkg.Package {
	t.Helper()
	testutil.IsolateGit(t)
	p, err := pkg.Init(t.TempDir(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range []entry.Entry{
		{ID: "global-rule", Title: "Global", Kind: "rule"},
		{ID: "billing-rule", Title: "Billing", Kind: "rule", Scope: []string{"apps/billing/**"}},
		{ID: "billing-extra", Title: "Billing extra", Kind: "decision", Scope: []string{"apps/billing/**"}},
		{ID: "other-rule", Title: "Other", Kind: "rule", Scope: []string{"apps/other/**"}},
	} {
		if err := p.AddEntry(e); err != nil {
			t.Fatal(err)
		}
	}
	sub := filepath.Join(p.Root, "apps", "billing")
	os.MkdirAll(sub, 0o755)
	t.Chdir(sub)
	return p
}

func TestContextUsesCurrentDirectoryByDefault(t *testing.T) {
	project(t)
	out, _, err := run(t, "context")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "billing-rule") || !strings.Contains(out, "global-rule") || strings.Contains(out, "other-rule") {
		t.Fatalf("unexpected context:\n%s", out)
	}
}

func TestShowResolvesUniquePrefix(t *testing.T) {
	project(t)
	out, _, err := run(t, "show", "glob")
	if err != nil || !strings.Contains(out, "id: global-rule") {
		t.Fatalf("got %q, %v", out, err)
	}
}

func TestShowAmbiguousPrefixListsCandidates(t *testing.T) {
	project(t)
	_, _, err := run(t, "show", "billing")
	if err == nil || !strings.Contains(err.Error(), "billing-rule") || !strings.Contains(err.Error(), "billing-extra") {
		t.Fatalf("got %v", err)
	}
}

func TestContextOnEmptyPackagePrintsNothingAndSucceeds(t *testing.T) {
	testutil.IsolateGit(t)
	p, err := pkg.Init(t.TempDir(), "empty")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(p.Root)
	out, _, err := run(t, "context")
	if err != nil || out != "" {
		t.Fatalf("got %q, %v", out, err)
	}
}

func TestContextOutsideProjectGivesOnlyGlobal(t *testing.T) {
	p := project(t)
	out, _, err := run(t, "context", filepath.Join(p.Root, "..", "elsewhere"))
	if err != nil || strings.Contains(out, "billing-rule") || !strings.Contains(out, "global-rule") {
		t.Fatalf("got %q, %v", out, err)
	}
}
