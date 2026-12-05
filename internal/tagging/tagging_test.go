package tagging

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/axelrui/castalia/internal/testutil"
)

type fake struct {
	reply string
	err   error
	wait  bool // block until the context ends
}

func (f fake) Complete(ctx context.Context, _ string) (string, error) {
	if f.wait {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return f.reply, f.err
}

func TestNormalize(t *testing.T) {
	cases := map[string]string{"Money Rules": "money-rules", "  --API_v2-- ": "api-v2", "!!!": ""}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSuggestNormalizesTagsAndDropsUnknownIDs(t *testing.T) {
	es := []entry.Entry{{ID: "a", Title: "A", Kind: "rule"}}
	reply := "Sure!\n```json\n{\"a\": [\"Money Rules\", \"money-rules\", \"API\"], \"ghost\": [\"x\"]}\n```"
	got, err := Suggest(context.Background(), fake{reply: reply}, es, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"a": {"money-rules", "api"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSuggestErrorsWhenEveryIDIsUnknown(t *testing.T) {
	es := []entry.Entry{{ID: "a", Title: "A", Kind: "rule"}}
	_, err := Suggest(context.Background(), fake{reply: `{"ghost":["x"]}`}, es, nil)
	if err == nil || !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("got %v", err)
	}
}

func newPkgWithEntry(t *testing.T) (*pkg.Package, string) {
	t.Helper()
	testutil.IsolateGit(t)
	p, err := pkg.Init(t.TempDir(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.AddEntry(entry.Entry{ID: "a", Title: "A", Kind: "rule", Body: "Some text.\n"}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(p.EntryPath("a"))
	if err != nil {
		t.Fatal(err)
	}
	return p, string(before)
}

func TestInvalidJSONReturnsErrorAndApplyChangesNothing(t *testing.T) {
	p, before := newPkgWithEntry(t)
	_, err := Run(context.Background(), fake{reply: "I cannot do that"}, p, true)
	if err == nil {
		t.Fatal("expected error")
	}
	after, _ := os.ReadFile(p.EntryPath("a"))
	if string(after) != before {
		t.Fatal("entry file must not change")
	}
}

func TestProviderErrorChangesNothing(t *testing.T) {
	p, before := newPkgWithEntry(t)
	_, err := Run(context.Background(), fake{err: errors.New("boom")}, p, true)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("got %v", err)
	}
	after, _ := os.ReadFile(p.EntryPath("a"))
	if string(after) != before {
		t.Fatal("entry file must not change")
	}
}

func TestProviderTimeoutChangesNothing(t *testing.T) {
	p, before := newPkgWithEntry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := Run(ctx, fake{wait: true}, p, true); err == nil {
		t.Fatal("expected timeout error")
	}
	after, _ := os.ReadFile(p.EntryPath("a"))
	if string(after) != before {
		t.Fatal("entry file must not change")
	}
}

func TestApplyWritesTagsOnlyWhenRequested(t *testing.T) {
	p, before := newPkgWithEntry(t)
	f := fake{reply: `{"a":["billing"]}`}
	if _, err := Run(context.Background(), f, p, false); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(p.EntryPath("a")); string(now) != before {
		t.Fatal("dry run must not write")
	}
	if _, err := Run(context.Background(), f, p, true); err != nil {
		t.Fatal(err)
	}
	now, _ := os.ReadFile(p.EntryPath("a"))
	e, err := entry.Parse(now)
	if err != nil || !reflect.DeepEqual(e.Tags, []string{"billing"}) || e.Body != "Some text.\n" {
		t.Fatalf("got %+v, %v", e, err)
	}
}
