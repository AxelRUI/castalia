package entry

import (
	"reflect"
	"strings"
	"testing"
)

func sample() Entry {
	return Entry{
		ID: "billing-rounding", Title: "Totals round half-even", Kind: "rule",
		Tags: []string{"billing"}, Scope: []string{"apps/billing/**"},
		Refs: []string{"packages/money/round.ts"}, Reviewed: "2026-12-04",
		Body: "Round half-even to 2 decimals.\n",
	}
}

func TestParseMarshalRoundTrip(t *testing.T) {
	want := sample()
	got, err := Parse(want.Marshal())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseRejectsMissingFrontmatter(t *testing.T) {
	if _, err := Parse([]byte("# just markdown\n")); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseAcceptsCRLF(t *testing.T) {
	data := strings.ReplaceAll(string(sample().Marshal()), "\n", "\r\n")
	got, err := Parse([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "billing-rounding" || got.Body != "Round half-even to 2 decimals.\n" {
		t.Fatalf("unexpected entry %+v", got)
	}
}

func TestParseRejectsUnknownFrontmatterKey(t *testing.T) {
	data := `---
id: a
title: A
kind: rule
scopes: [apps/**]
---
body
`
	if _, err := Parse([]byte(data)); err == nil || !strings.Contains(err.Error(), "scopes") {
		t.Fatalf("got %v", err)
	}
}

func TestValidateRejectsBadID(t *testing.T) {
	for _, id := range []string{"Billing", "a_b", "-a", "a--b", ""} {
		e := sample()
		e.ID = id
		if e.Validate() == nil {
			t.Errorf("id %q should be invalid", id)
		}
	}
}

func TestValidateRejectsUnknownKind(t *testing.T) {
	e := sample()
	e.Kind = "note"
	if e.Validate() == nil {
		t.Fatal("expected error")
	}
}

func TestValidateRejectsBadReviewedDate(t *testing.T) {
	e := sample()
	e.Reviewed = "2026-13-40"
	if e.Validate() == nil {
		t.Fatal("expected error")
	}
}

func TestValidateAcceptsSample(t *testing.T) {
	if err := sample().Validate(); err != nil {
		t.Fatal(err)
	}
}
