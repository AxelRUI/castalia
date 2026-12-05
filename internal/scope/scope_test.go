package scope

import (
	"path/filepath"
	"testing"
)

func TestNormalizeWindowsPaths(t *testing.T) {
	cases := map[string]string{
		`apps\billing\x.ts`: "apps/billing/x.ts",
		`.\apps\billing`:    "apps/billing",
		"apps//billing/":    "apps/billing",
		"":                  "",
		".":                 "",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAppliesGlobalAlways(t *testing.T) {
	for _, p := range []string{"", "apps/x", "anything/else"} {
		if !Applies(nil, p) {
			t.Errorf("global entry should apply to %q", p)
		}
	}
}

func TestAppliesEmptyPathOnlyGlobal(t *testing.T) {
	if Applies([]string{"apps/**"}, "") {
		t.Fatal("scoped entry must not apply to the empty path")
	}
}

func TestAppliesDirectoryMatchesRecursiveGlob(t *testing.T) {
	s := []string{"apps/billing/**"}
	for _, p := range []string{"apps/billing", "apps/billing/src/x.ts", `apps\billing\x.ts`, "./apps/billing"} {
		if !Applies(s, p) {
			t.Errorf("%q should match", p)
		}
	}
	if Applies(s, "apps/other/x.ts") {
		t.Error("apps/other should not match")
	}
}

func TestAppliesCaseSensitive(t *testing.T) {
	if Applies([]string{"apps/Billing/**"}, "apps/billing/x") {
		t.Fatal("matching must be case-sensitive")
	}
}

func TestToProjectPathOutsideRoot(t *testing.T) {
	root := t.TempDir()
	if _, ok := ToProjectPath(root, filepath.Join(root, "..", "elsewhere")); ok {
		t.Error("absolute path outside root should fail")
	}
	if _, ok := ToProjectPath(root, "../x"); ok {
		t.Error("relative path escaping root should fail")
	}
}

func TestToProjectPathAbsoluteInsideRoot(t *testing.T) {
	root := t.TempDir()
	got, ok := ToProjectPath(root, filepath.Join(root, "apps", "billing"))
	if !ok || got != "apps/billing" {
		t.Fatalf("got %q, %v", got, ok)
	}
	if got, ok := ToProjectPath(root, root); !ok || got != "" {
		t.Fatalf("root itself: got %q, %v", got, ok)
	}
}
