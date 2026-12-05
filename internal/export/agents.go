// Package export writes Castalia instructions for agents that only read files.
package export

import (
	"errors"
	"os"
	"strings"
)

const (
	start = "<!-- castalia:start -->"
	end   = "<!-- castalia:end -->"
)

const block = start + `
## Project context (Castalia)

Business rules, decisions and conventions for this project are kept in Castalia.
Do not guess them; look them up for the path you are working on:

1. Call the ` + "`index`" + ` MCP tool with that path (or run ` + "`castalia context <path>`" + `).
2. Read the entries that apply with ` + "`get`" + ` (or ` + "`castalia show <id>`" + `).
3. Follow them. If a rule seems wrong or outdated, say so instead of working around it.
` + end + "\n"

// WriteBlock creates file, or replaces the marked block inside it, leaving the
// rest untouched. It reports whether the file changed.
func WriteBlock(file string) (bool, error) {
	old, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	cur := string(old)
	var next string
	i, j := strings.Index(cur, start), strings.Index(cur, end)
	switch {
	case i >= 0 && j > i:
		next = cur[:i] + block + strings.TrimPrefix(cur[j+len(end):], "\n")
	case cur == "":
		next = block
	default:
		next = strings.TrimRight(cur, "\n") + "\n\n" + block
	}
	if next == cur {
		return false, nil
	}
	return true, os.WriteFile(file, []byte(next), 0o644)
}
