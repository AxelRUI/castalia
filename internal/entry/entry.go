// Package entry is the model of a context entry: markdown with YAML frontmatter.
package entry

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Kinds is the closed set of entry kinds.
var Kinds = []string{"rule", "decision", "architecture", "convention"}

var idRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Entry is one piece of context. Empty Scope means global.
type Entry struct {
	ID         string   `yaml:"id"`
	Title      string   `yaml:"title"`
	Kind       string   `yaml:"kind"`
	Tags       []string `yaml:"tags,omitempty"`
	Scope      []string `yaml:"scope,omitempty"`
	Refs       []string `yaml:"refs,omitempty"`
	Reviewed   string   `yaml:"reviewed,omitempty"`
	Supersedes []string `yaml:"supersedes,omitempty"`
	Body       string   `yaml:"-"`
}

// Parse reads an entry: frontmatter between `---` lines, then the body.
func Parse(data []byte) (Entry, error) {
	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	s = strings.TrimPrefix(s, string(rune(0xFEFF))) // UTF-8 BOM
	if !strings.HasPrefix(s, "---\n") {
		return Entry{}, errors.New("missing frontmatter (file must start with ---)")
	}
	rest := s[len("---\n"):]
	var front, body string
	if i := strings.Index(rest, "\n---\n"); i >= 0 {
		front, body = rest[:i], rest[i+len("\n---\n"):]
	} else if strings.HasSuffix(rest, "\n---") {
		front = strings.TrimSuffix(rest, "\n---")
	} else {
		return Entry{}, errors.New("unterminated frontmatter (missing closing ---)")
	}
	var e Entry
	dec := yaml.NewDecoder(strings.NewReader(front))
	dec.KnownFields(true) // a typo like "scopes:" must not silently make the entry global
	if err := dec.Decode(&e); err != nil && !errors.Is(err, io.EOF) {
		return Entry{}, fmt.Errorf("invalid frontmatter: %w", err)
	}
	e.Body = strings.TrimLeft(body, "\n")
	return e, nil
}

// Marshal renders the entry; Parse(Marshal(e)) returns e.
func (e Entry) Marshal() []byte {
	front, _ := yaml.Marshal(e)
	var b bytes.Buffer
	b.WriteString("---\n")
	b.Write(front)
	b.WriteString("---\n")
	if e.Body != "" {
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(e.Body, "\n"))
		b.WriteString("\n")
	}
	return b.Bytes()
}

// Validate checks the frontmatter values.
func (e Entry) Validate() error {
	if !idRe.MatchString(e.ID) {
		return fmt.Errorf("invalid id %q: use lowercase letters, digits and single dashes", e.ID)
	}
	if strings.TrimSpace(e.Title) == "" {
		return errors.New("title is empty")
	}
	ok := false
	for _, k := range Kinds {
		ok = ok || k == e.Kind
	}
	if !ok {
		return fmt.Errorf("invalid kind %q: use one of %s", e.Kind, strings.Join(Kinds, ", "))
	}
	if e.Reviewed != "" {
		if _, err := time.Parse("2006-01-02", e.Reviewed); err != nil {
			return fmt.Errorf("invalid reviewed date %q: use YYYY-MM-DD", e.Reviewed)
		}
	}
	return nil
}
