package userconfig

import (
	"reflect"
	"testing"

	"github.com/axelrui/castalia/internal/pkg"
)

func isolate(t *testing.T) {
	t.Helper()
	d := t.TempDir()
	for _, k := range []string{"APPDATA", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(k, d)
	}
}

func TestMergeUserWins(t *testing.T) {
	user := pkg.LLMSettings{Model: "mine"}
	team := pkg.LLMSettings{Provider: "openai-compatible", Model: "team", BaseURL: "http://x"}
	got := Merge(user, team)
	want := pkg.LLMSettings{Provider: "openai-compatible", Model: "mine", BaseURL: "http://x"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSetRejectsUnknownKey(t *testing.T) {
	isolate(t)
	if Set("llm.nope", []string{"x"}) == nil {
		t.Fatal("expected error")
	}
}

func TestSetRejectsBadProvider(t *testing.T) {
	isolate(t)
	if Set("llm.provider", []string{"skynet"}) == nil {
		t.Fatal("expected error")
	}
}

func TestConfigNeverStoresAPIKeyValue(t *testing.T) {
	isolate(t)
	if Set("llm.apiKeyEnv", []string{"sk-abc123secret"}) == nil {
		t.Fatal("a raw key must be rejected")
	}
	if err := Set("llm.apiKeyEnv", []string{"OPENAI_API_KEY"}); err != nil {
		t.Fatal(err)
	}
}

func TestSetGetRoundTripAndCommandKeepsFlags(t *testing.T) {
	isolate(t)
	cmd := []string{"pwsh", "-NoProfile", "-File", "x.ps1"}
	if err := Set("llm.command", cmd); err != nil {
		t.Fatal(err)
	}
	got, err := Get("llm.command")
	if err != nil || !reflect.DeepEqual(got, cmd) {
		t.Fatalf("got %v, %v", got, err)
	}
	s, _ := Load()
	if !reflect.DeepEqual(s.Command, cmd) {
		t.Fatalf("Load: %+v", s)
	}
}
