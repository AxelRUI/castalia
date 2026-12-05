// Package scope matches entry scopes (globs) against project-relative paths.
package scope

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// Normalize turns an OS path into a clean forward-slash path; "" means the
// project root.
func Normalize(p string) string {
	p = path.Clean(strings.ReplaceAll(p, `\`, "/"))
	if p == "." {
		return ""
	}
	return p
}

// Applies reports whether an entry with this scope applies to p. An empty
// scope is global and always applies; an empty p matches only global entries.
// Matching is case-sensitive.
func Applies(scope []string, p string) bool {
	if len(scope) == 0 {
		return true
	}
	p = Normalize(p)
	if p == "" {
		return false
	}
	for _, g := range scope {
		g = Normalize(g)
		if ok, _ := doublestar.Match(g, p); ok {
			return true
		}
		// "dir/**" also covers the directory itself.
		if dir, found := strings.CutSuffix(g, "/**"); found && dir == p {
			return true
		}
	}
	return false
}

// ToProjectPath converts an absolute or root-relative OS path to a normalized
// project-relative path. It returns false when the path is outside root.
// shortcut: symlinks are not resolved, upgrade if a project relies on them.
func ToProjectPath(root, p string) (string, bool) {
	if filepath.IsAbs(p) {
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return "", false
		}
		p = rel
	}
	n := Normalize(p)
	if n == ".." || strings.HasPrefix(n, "../") || strings.HasPrefix(n, "/") {
		return "", false
	}
	return n, true
}
