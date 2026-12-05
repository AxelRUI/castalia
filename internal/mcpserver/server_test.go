package mcpserver_test

import (
	"context"
	"strings"
	"testing"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/mcpserver"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/axelrui/castalia/internal/testutil"
	"github.com/modelcontextprotocol/go-sdk/mcp"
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

func session(t *testing.T, p *pkg.Package, at string) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	ct, st := mcp.NewInMemoryTransports()
	srv := mcpserver.New(mcpserver.WorkTreeLoader(p, at), p.Root)
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close(); ss.Close() })
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String(), res.IsError
}

func seed(t *testing.T, p *pkg.Package) {
	t.Helper()
	for _, e := range []entry.Entry{
		{ID: "global-rule", Title: "Global", Kind: "rule"},
		{ID: "billing-rule", Title: "Billing", Kind: "rule", Scope: []string{"apps/billing/**"}},
		{ID: "other-rule", Title: "Other", Kind: "rule", Scope: []string{"apps/other/**"}},
	} {
		if err := p.AddEntry(e); err != nil {
			t.Fatal(err)
		}
	}
}

func TestIndexToolFiltersByPath(t *testing.T) {
	p := newPkg(t)
	seed(t, p)
	out, isErr := call(t, session(t, p, ""), "index", map[string]any{"path": "apps/billing/src/x.ts"})
	if isErr || !strings.Contains(out, "billing-rule") || !strings.Contains(out, "global-rule") || strings.Contains(out, "other-rule") {
		t.Fatalf("got %q (error=%v)", out, isErr)
	}
}

func TestIndexToolAcceptsWindowsPath(t *testing.T) {
	p := newPkg(t)
	seed(t, p)
	out, _ := call(t, session(t, p, ""), "index", map[string]any{"path": `apps\billing\src\x.ts`})
	if !strings.Contains(out, "billing-rule") {
		t.Fatalf("got %q", out)
	}
}

func TestIndexToolOutsideProjectGivesOnlyGlobal(t *testing.T) {
	p := newPkg(t)
	seed(t, p)
	out, _ := call(t, session(t, p, ""), "index", map[string]any{"path": "../elsewhere"})
	if strings.Contains(out, "billing-rule") || !strings.Contains(out, "global-rule") {
		t.Fatalf("got %q", out)
	}
}

func TestGetUnknownIDReturnsToolError(t *testing.T) {
	p := newPkg(t)
	seed(t, p)
	out, isErr := call(t, session(t, p, ""), "get", map[string]any{"id": "ghost"})
	if !isErr || !strings.Contains(out, "ghost") {
		t.Fatalf("got %q (error=%v)", out, isErr)
	}
}

func TestEmptyPackageIndexIsEmptyNotError(t *testing.T) {
	p := newPkg(t)
	cs := session(t, p, "")
	if _, isErr := call(t, cs, "index", map[string]any{}); isErr {
		t.Error("index on an empty package must not be an error")
	}
	if _, isErr := call(t, cs, "search", map[string]any{"query": "x"}); isErr {
		t.Error("search on an empty package must not be an error")
	}
}

func TestSearchFindsEntriesForPath(t *testing.T) {
	p := newPkg(t)
	seed(t, p)
	out, _ := call(t, session(t, p, ""), "search", map[string]any{"query": "rule", "path": "apps/billing"})
	if !strings.Contains(out, "billing-rule") || strings.Contains(out, "other-rule") {
		t.Fatalf("got %q", out)
	}
}

func TestPinnedTagServesOldContent(t *testing.T) {
	p := newPkg(t)
	if err := p.AddEntry(entry.Entry{ID: "old", Title: "Old", Kind: "rule"}); err != nil {
		t.Fatal(err)
	}
	p.Repo().Commit("v1")
	p.Repo().Tag("v1.0.0")
	if err := p.AddEntry(entry.Entry{ID: "new", Title: "New", Kind: "rule"}); err != nil {
		t.Fatal(err)
	}
	out, _ := call(t, session(t, p, "v1.0.0"), "index", map[string]any{})
	if !strings.Contains(out, "old") || strings.Contains(out, "new [") {
		t.Fatalf("got %q", out)
	}
}
