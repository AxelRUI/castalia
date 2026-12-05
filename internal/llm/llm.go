// Package llm talks to a language model through a small provider interface.
// Two providers cover most setups: any OpenAI-compatible endpoint (OpenAI,
// Ollama, LM Studio, OpenRouter...) and a user-supplied command.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/axelrui/castalia/internal/pkg"
)

// Provider turns a prompt into an answer.
type Provider interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// ErrNoProvider means no LLM is configured. Everything except LLM features
// works without one.
var ErrNoProvider = errors.New("no LLM provider configured (see `castalia config set llm.provider ...`)")

// FromSettings builds the configured provider.
func FromSettings(s pkg.LLMSettings) (Provider, error) {
	switch s.Provider {
	case "":
		return nil, ErrNoProvider
	case "openai-compatible":
		if s.BaseURL == "" || s.Model == "" {
			return nil, errors.New("llm.baseUrl and llm.model are required for openai-compatible")
		}
		key := ""
		if s.APIKeyEnv != "" {
			if key = os.Getenv(s.APIKeyEnv); key == "" {
				return nil, fmt.Errorf("environment variable %s is empty or not set", s.APIKeyEnv)
			}
		}
		return NewOpenAICompatible(s.BaseURL, s.Model, key, nil), nil
	case "command":
		if len(s.Command) == 0 {
			return nil, errors.New("llm.command is required for the command provider")
		}
		return NewCommand(s.Command), nil
	}
	return nil, fmt.Errorf("unknown llm.provider %q", s.Provider)
}

type openAI struct {
	baseURL, model, apiKey string
	hc                     *http.Client
}

// NewOpenAICompatible calls {baseURL}/chat/completions. A nil client gets a
// 60 s timeout; the Authorization header is sent only when apiKey is set.
func NewOpenAICompatible(baseURL, model, apiKey string, hc *http.Client) Provider {
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	return openAI{strings.TrimRight(baseURL, "/"), model, apiKey, hc}
}

func (o openAI) Complete(ctx context.Context, prompt string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model":    o.model,
		"messages": []map[string]string{{"role": "user", "content": prompt}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if o.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+o.apiKey)
	}
	resp, err := o.hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("LLM request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("LLM returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return "", fmt.Errorf("LLM returned an unexpected reply: %s", strings.TrimSpace(string(raw)))
	}
	return out.Choices[0].Message.Content, nil
}

type command struct{ argv []string }

// NewCommand runs argv with the prompt on stdin and returns its stdout.
func NewCommand(argv []string) Provider { return command{argv} }

func (c command) Complete(ctx context.Context, prompt string) (string, error) {
	cmd := exec.CommandContext(ctx, c.argv[0], c.argv[1:]...)
	cmd.Stdin = strings.NewReader(prompt)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	// Without WaitDelay, a killed shim (npx, .cmd) can leave a child holding
	// the pipes open and Run would block past the deadline.
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("LLM command %q timed out or was cancelled: %w", c.argv[0], ctx.Err())
		}
		return "", fmt.Errorf("LLM command %q failed: %w: %s", c.argv[0], err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}
