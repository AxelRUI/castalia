package pkg

import "fmt"

// Governance levels.
const (
	GovOff    = "off"
	GovReview = "review"
	GovStrict = "strict"
)

// LLMSettings configures the optional LLM provider.
type LLMSettings struct {
	Provider  string   `json:"provider,omitempty"` // "openai-compatible" or "command"
	BaseURL   string   `json:"baseUrl,omitempty"`
	Model     string   `json:"model,omitempty"`
	APIKeyEnv string   `json:"apiKeyEnv,omitempty"` // name of the env var, never the key
	Command   []string `json:"command,omitempty"`
}

// Settings is the content of .castalia/castalia.json.
type Settings struct {
	Name       string      `json:"name"`
	Governance string      `json:"governance"`
	LLM        LLMSettings `json:"llm"`
}

// Validate checks the governance level.
func (s Settings) Validate() error {
	switch s.Governance {
	case GovOff, GovReview, GovStrict:
		return nil
	}
	return fmt.Errorf("invalid governance %q: use off, review or strict", s.Governance)
}
