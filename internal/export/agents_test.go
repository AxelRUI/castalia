package export

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteBlockCreatesFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "AGENTS.md")
	if changed, err := WriteBlock(f); err != nil || !changed {
		t.Fatalf("got %v, %v", changed, err)
	}
	b, _ := os.ReadFile(f)
	if !strings.Contains(string(b), start) || !strings.Contains(string(b), "`index`") {
		t.Fatalf("unexpected content:\n%s", b)
	}
}

func TestWriteBlockReplacesOnlyMarkedSection(t *testing.T) {
	f := filepath.Join(t.TempDir(), "AGENTS.md")
	old := "# Mine\nkeep this\n\n" + start + "\nold text\n" + end + "\n\n## After\nkeep too\n"
	os.WriteFile(f, []byte(old), 0o644)
	if changed, err := WriteBlock(f); err != nil || !changed {
		t.Fatalf("got %v, %v", changed, err)
	}
	got, _ := os.ReadFile(f)
	s := string(got)
	if strings.Contains(s, "old text") || !strings.Contains(s, "keep this") || !strings.Contains(s, "keep too") || strings.Count(s, start) != 1 {
		t.Fatalf("unexpected content:\n%s", s)
	}
}

func TestWriteBlockAppendsToExistingFileWithoutBlock(t *testing.T) {
	f := filepath.Join(t.TempDir(), "CLAUDE.md")
	os.WriteFile(f, []byte("# Rules\n"), 0o644)
	WriteBlock(f)
	got, _ := os.ReadFile(f)
	if !strings.HasPrefix(string(got), "# Rules\n\n"+start) {
		t.Fatalf("unexpected content:\n%s", got)
	}
}

func TestWriteBlockIsIdempotent(t *testing.T) {
	f := filepath.Join(t.TempDir(), "AGENTS.md")
	os.WriteFile(f, []byte("# Mine\n"), 0o644)
	WriteBlock(f)
	if changed, err := WriteBlock(f); err != nil || changed {
		t.Fatalf("second run: %v, %v", changed, err)
	}
}
