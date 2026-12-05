// Package mcpserver exposes the index to agents over the Model Context Protocol.
package mcpserver

import (
	"context"
	"strings"
	"sync"

	"github.com/axelrui/castalia/internal/index"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/axelrui/castalia/internal/scope"
	"github.com/axelrui/castalia/internal/version"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Loader returns the index to serve. It is called on every tool call.
type Loader func() (*index.Index, error)

// WorkTreeLoader reloads the work tree each call, so edits show up at once.
// With at set (a tag), it serves that version, loaded once.
func WorkTreeLoader(p *pkg.Package, at string) Loader {
	if at == "" {
		return func() (*index.Index, error) {
			idx, _, err := index.Load(index.WorkTree(p.Dir))
			return idx, err
		}
	}
	var once sync.Once
	var idx *index.Index
	var err error
	return func() (*index.Index, error) {
		once.Do(func() { idx, _, err = index.Load(index.GitRef(p.Repo(), at)) })
		return idx, err
	}
}

type pathArgs struct {
	Path string `json:"path,omitempty" jsonschema:"file or directory you are working on, relative to the project root"`
}

type getArgs struct {
	ID string `json:"id" jsonschema:"entry id from the index"`
}

type searchArgs struct {
	Query string `json:"query" jsonschema:"words to look for in ids, titles, tags and bodies"`
	Path  string `json:"path,omitempty" jsonschema:"file or directory you are working on, relative to the project root"`
}

func text(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func toolError(s string) *mcp.CallToolResult {
	r := text(s)
	r.IsError = true
	return r
}

func lines(ss []index.Summary) string {
	if len(ss) == 0 {
		return "(no entries apply)"
	}
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = s.Line()
	}
	return strings.Join(out, "\n")
}

// New builds the MCP server. Paths from agents are relative to root (absolute
// paths inside root work too); a path outside root yields only global entries.
func New(load Loader, root string) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "castalia", Version: version.String()}, nil)
	rel := func(p string) string {
		r, _ := scope.ToProjectPath(root, p) // outside root: "" means global only
		return r
	}

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "index",
		Description: "List the project rules, decisions and conventions that apply to the path you are working on (global ones plus those scoped to it). Call this before changing code, then use get for the entries that matter.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in pathArgs) (*mcp.CallToolResult, any, error) {
		idx, err := load()
		if err != nil {
			return toolError(err.Error()), nil, nil
		}
		return text(lines(idx.For(rel(in.Path)))), nil, nil
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "get",
		Description: "Read one entry in full by id.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in getArgs) (*mcp.CallToolResult, any, error) {
		idx, err := load()
		if err != nil {
			return toolError(err.Error()), nil, nil
		}
		e, ok := idx.Get(in.ID)
		if !ok {
			return toolError("unknown entry id: " + in.ID), nil, nil
		}
		return text(string(e.Marshal())), nil, nil
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "search",
		Description: "Search the entries that apply to a path by keyword.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in searchArgs) (*mcp.CallToolResult, any, error) {
		idx, err := load()
		if err != nil {
			return toolError(err.Error()), nil, nil
		}
		return text(lines(idx.Search(in.Query, rel(in.Path)))), nil, nil
	})
	return srv
}
