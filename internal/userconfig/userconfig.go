// Package userconfig stores personal preferences outside the package, so
// they are never committed (editor, LLM provider). It never stores secrets:
// the API key is read from an environment variable named here.
package userconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/axelrui/castalia/internal/pkg"
)

// File is the content of the user's config.json.
type File struct {
	LLM    pkg.LLMSettings `json:"llm"`
	Editor []string        `json:"editor,omitempty"`
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Path is where the user's config lives.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "castalia", "config.json"), nil
}

// LoadFile reads the config; a missing file is an empty config.
func LoadFile() (File, error) {
	var f File
	path, err := Path()
	if err != nil {
		return f, err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return f, fmt.Errorf("invalid %s: %w", path, err)
	}
	return f, nil
}

// Load returns the user's LLM settings.
func Load() (pkg.LLMSettings, error) {
	f, err := LoadFile()
	return f.LLM, err
}

// Save writes the config.
func Save(f File) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(f, "", "  ")
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

// Keys lists the settable keys.
func Keys() []string {
	k := []string{"llm.provider", "llm.baseUrl", "llm.model", "llm.apiKeyEnv", "llm.command", "editor"}
	sort.Strings(k)
	return k
}

// Get returns the values stored for key (nil when unset).
func Get(key string) ([]string, error) {
	f, err := LoadFile()
	if err != nil {
		return nil, err
	}
	one := func(s string) []string {
		if s == "" {
			return nil
		}
		return []string{s}
	}
	switch key {
	case "llm.provider":
		return one(f.LLM.Provider), nil
	case "llm.baseUrl":
		return one(f.LLM.BaseURL), nil
	case "llm.model":
		return one(f.LLM.Model), nil
	case "llm.apiKeyEnv":
		return one(f.LLM.APIKeyEnv), nil
	case "llm.command":
		return f.LLM.Command, nil
	case "editor":
		return f.Editor, nil
	}
	return nil, unknown(key)
}

func unknown(key string) error {
	return fmt.Errorf("unknown key %q: use one of %s", key, strings.Join(Keys(), ", "))
}

// Set stores values under key after validating them.
func Set(key string, values []string) error {
	if len(values) == 0 {
		return fmt.Errorf("%s needs a value", key)
	}
	f, err := LoadFile()
	if err != nil {
		return err
	}
	single := func() (string, error) {
		if len(values) != 1 {
			return "", fmt.Errorf("%s takes exactly one value", key)
		}
		return values[0], nil
	}
	switch key {
	case "llm.provider":
		v, err := single()
		if err != nil {
			return err
		}
		if v != "openai-compatible" && v != "command" {
			return fmt.Errorf("invalid provider %q: use openai-compatible or command", v)
		}
		f.LLM.Provider = v
	case "llm.baseUrl":
		v, err := single()
		if err != nil {
			return err
		}
		f.LLM.BaseURL = v
	case "llm.model":
		v, err := single()
		if err != nil {
			return err
		}
		f.LLM.Model = v
	case "llm.apiKeyEnv":
		v, err := single()
		if err != nil {
			return err
		}
		if !envName.MatchString(v) {
			return fmt.Errorf("llm.apiKeyEnv is the NAME of an environment variable (e.g. OPENAI_API_KEY), not the key itself")
		}
		f.LLM.APIKeyEnv = v
	case "llm.command":
		f.LLM.Command = values
	case "editor":
		f.Editor = values
	default:
		return unknown(key)
	}
	return Save(f)
}

// Merge overlays the user's settings on the package's: non-empty user fields win.
func Merge(user, pkgSettings pkg.LLMSettings) pkg.LLMSettings {
	out := pkgSettings
	if user.Provider != "" {
		out.Provider = user.Provider
	}
	if user.BaseURL != "" {
		out.BaseURL = user.BaseURL
	}
	if user.Model != "" {
		out.Model = user.Model
	}
	if user.APIKeyEnv != "" {
		out.APIKeyEnv = user.APIKeyEnv
	}
	if len(user.Command) > 0 {
		out.Command = user.Command
	}
	return out
}
