// Package tagging suggests keywords for entries that have none, using an LLM.
package tagging

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/index"
	"github.com/axelrui/castalia/internal/llm"
	"github.com/axelrui/castalia/internal/pkg"
)

const (
	maxTags     = 6
	maxBodyChar = 1500
)

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)

// Normalize turns a tag into lowercase-kebab ("" when nothing is left).
func Normalize(tag string) string {
	return strings.Trim(nonWord.ReplaceAllString(strings.ToLower(tag), "-"), "-")
}

// Suggest asks the model for tags for each entry, preferring words in vocab.
// Ids the model invents are dropped.
func Suggest(ctx context.Context, p llm.Provider, entries []entry.Entry, vocab []string) (map[string][]string, error) {
	if len(entries) == 0 {
		return map[string][]string{}, nil
	}
	known := map[string]bool{}
	var b strings.Builder
	b.WriteString("You label project documentation entries with short keywords (tags) so a coding agent can find them.\n")
	b.WriteString("Reply with ONLY a JSON object mapping each entry id to a list of 2-5 lowercase-kebab tags.\n")
	if len(vocab) > 0 {
		b.WriteString("Prefer reusing these existing tags when they fit: " + strings.Join(vocab, ", ") + "\n")
	}
	b.WriteString("\nEntries:\n")
	for _, e := range entries {
		known[e.ID] = true
		body := e.Body
		if len(body) > maxBodyChar {
			body = body[:maxBodyChar]
		}
		fmt.Fprintf(&b, "\n--- id: %s\ntitle: %s\nkind: %s\n%s\n", e.ID, e.Title, e.Kind, body)
	}

	reply, err := p.Complete(ctx, b.String())
	if err != nil {
		return nil, err
	}
	start, end := strings.Index(reply, "{"), strings.LastIndex(reply, "}")
	if start < 0 || end < start {
		return nil, fmt.Errorf("the model did not return JSON: %.200s", reply)
	}
	var raw map[string][]string
	if err := json.Unmarshal([]byte(reply[start:end+1]), &raw); err != nil {
		return nil, fmt.Errorf("the model returned invalid JSON: %w", err)
	}
	out := map[string][]string{}
	var unknown []string
	for id, tags := range raw {
		if !known[id] {
			unknown = append(unknown, id)
			continue
		}
		seen := map[string]bool{}
		for _, t := range tags {
			if n := Normalize(t); n != "" && !seen[n] && len(seen) < maxTags {
				seen[n] = true
				out[id] = append(out[id], n)
			}
		}
	}
	if len(out) == 0 && len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("the model returned tags only for unknown ids: %s", strings.Join(unknown, ", "))
	}
	return out, nil
}

// Run suggests tags for the package's untagged entries. With apply, it writes
// them after every suggestion is in hand, so a failure leaves files untouched.
func Run(ctx context.Context, prov llm.Provider, p *pkg.Package, apply bool) (map[string][]string, error) {
	idx, _, err := index.Load(index.WorkTree(p.Dir))
	if err != nil {
		return nil, err
	}
	var untagged []entry.Entry
	vocabSet := map[string]bool{}
	for _, e := range idx.All() {
		if len(e.Tags) == 0 {
			untagged = append(untagged, e)
		}
		for _, t := range e.Tags {
			vocabSet[t] = true
		}
	}
	vocab := make([]string, 0, len(vocabSet))
	for t := range vocabSet {
		vocab = append(vocab, t)
	}
	sort.Strings(vocab)

	sugg, err := Suggest(ctx, prov, untagged, vocab)
	if err != nil || !apply {
		return sugg, err
	}
	for _, e := range untagged {
		if tags := sugg[e.ID]; len(tags) > 0 {
			e.Tags = tags
			if err := os.WriteFile(p.EntryPath(e.ID), e.Marshal(), 0o644); err != nil {
				return sugg, err
			}
		}
	}
	return sugg, nil
}
