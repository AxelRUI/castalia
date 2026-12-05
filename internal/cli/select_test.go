package cli

import "testing"

func TestParseKey(t *testing.T) {
	cases := map[string]key{
		"\x1b[A": keyUp, "k": keyUp, "\x1b[B": keyDown, "j": keyDown,
		"\x1b[C": keyNext, "\x1b[D": keyPrev, "\r": keyEnter, "q": keyQuit, "x": keyNone,
	}
	for in, want := range cases {
		if got := parseKey([]byte(in)); got != want {
			t.Errorf("parseKey(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestFitCutsToWidth(t *testing.T) {
	if got := fit("abcdefghij", 6); got != "abcd…" {
		t.Fatalf("got %q", got)
	}
	if got := fit("abc", 6); got != "abc" {
		t.Fatalf("got %q", got)
	}
}
