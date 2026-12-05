package editor

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestDetectAlwaysEndsWithSystem(t *testing.T) {
	c := Detect()
	if last := c[len(c)-1]; last.Argv[0] != System {
		t.Fatalf("last candidate must be the system default: %+v", last)
	}
}

func TestDetectIncludesEnvEditorWithArgs(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "vim -u NONE")
	found := false
	for _, e := range Detect() {
		if reflect.DeepEqual(e.Argv, []string{"vim", "-u", "NONE"}) {
			found = true
		}
	}
	if !found {
		t.Fatal("$EDITOR with arguments must be detected as an argv")
	}
}

func TestOpenWithoutEditorFails(t *testing.T) {
	if Open(nil, "x.md") == nil {
		t.Fatal("expected error")
	}
}

func TestCommandAppendsAbsolutePathLastAndKeepsArgs(t *testing.T) {
	abs, _ := filepath.Abs("a.md")
	argv := []string{"code", "--wait"}
	c := command(argv, abs)
	if want := []string{"code", "--wait", abs}; !reflect.DeepEqual(c.Args, want) {
		t.Fatalf("got %v, want %v", c.Args, want)
	}
	if len(argv) != 2 {
		t.Fatal("the caller's argv must not be modified")
	}
}
