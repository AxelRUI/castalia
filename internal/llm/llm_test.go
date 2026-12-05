package llm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/axelrui/castalia/internal/pkg"
)

func TestOpenAICompatibleSendsBearerAndParsesReply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("bad request: %s %v", r.URL.Path, r.Header)
		}
		var body struct {
			Model    string `json:"model"`
			Messages []struct{ Content string }
		}
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
		if body.Model != "m1" || len(body.Messages) != 1 || body.Messages[0].Content != "hi" {
			t.Errorf("bad body: %s", b)
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"hello"}}]}`))
	}))
	defer srv.Close()
	got, err := NewOpenAICompatible(srv.URL+"/v1/", "m1", "secret", nil).Complete(context.Background(), "hi")
	if err != nil || got != "hello" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestOpenAICompatibleWithoutKeySendsNoAuthHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, has := r.Header["Authorization"]; has {
			t.Error("no Authorization header expected")
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()
	if _, err := NewOpenAICompatible(srv.URL, "m", "", nil).Complete(context.Background(), "x"); err != nil {
		t.Fatal(err)
	}
}

func TestOpenAICompatibleSurfacesHTTPErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "quota exceeded", http.StatusTooManyRequests)
	}))
	defer srv.Close()
	_, err := NewOpenAICompatible(srv.URL, "m", "", nil).Complete(context.Background(), "x")
	if err == nil || !strings.Contains(err.Error(), "429") || !strings.Contains(err.Error(), "quota") {
		t.Fatalf("got %v", err)
	}
}

func TestOpenAICompatibleTimesOut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()
	hc := &http.Client{Timeout: 50 * time.Millisecond}
	if _, err := NewOpenAICompatible(srv.URL, "m", "", hc).Complete(context.Background(), "x"); err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestFromSettingsNoProvider(t *testing.T) {
	if _, err := FromSettings(pkg.LLMSettings{}); !errors.Is(err, ErrNoProvider) {
		t.Fatalf("got %v", err)
	}
}

func TestFromSettingsMissingEnvKeyFails(t *testing.T) {
	t.Setenv("CASTALIA_TEST_KEY", "")
	_, err := FromSettings(pkg.LLMSettings{Provider: "openai-compatible", BaseURL: "http://x", Model: "m", APIKeyEnv: "CASTALIA_TEST_KEY"})
	if err == nil || !strings.Contains(err.Error(), "CASTALIA_TEST_KEY") {
		t.Fatalf("got %v", err)
	}
}

// TestHelperProcess is the program the command provider runs in tests.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("CASTALIA_HELPER") != "1" {
		return
	}
	b, _ := io.ReadAll(os.Stdin)
	os.Stdout.WriteString("echo:" + string(b))
	os.Exit(0)
}

func TestCommandProviderReportsCancellation(t *testing.T) {
	t.Setenv("CASTALIA_HELPER", "1")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := NewCommand([]string{os.Args[0], "-test.run=TestHelperProcess"})
	if _, err := p.Complete(ctx, "x"); err == nil || !strings.Contains(err.Error(), "timed out or was cancelled") {
		t.Fatalf("got %v", err)
	}
}

func TestCommandProviderPipesStdin(t *testing.T) {
	t.Setenv("CASTALIA_HELPER", "1")
	p := NewCommand([]string{os.Args[0], "-test.run=TestHelperProcess"})
	got, err := p.Complete(context.Background(), "prompt text")
	if err != nil || got != "echo:prompt text" {
		t.Fatalf("got %q, %v", got, err)
	}
}
