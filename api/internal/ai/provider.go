package ai

import (
	"fmt"
	"net/http"
	"time"
)

// Provider is the single interface every AI backend must implement.
// complete sends a system prompt + user message and returns the text response
// and the total number of tokens consumed.
type Provider interface {
	Complete(system, userMsg string, maxTokens int) (string, int, error)
}

// New returns the Provider for the given providerName.
// Supported values: "anthropic", "openai".
// model may be empty — each provider falls back to a sensible default.
func New(providerName, apiKey, model, baseURL string) (Provider, error) {
	httpClient := &http.Client{Timeout: 60 * time.Second}

	switch providerName {
	case "anthropic", "":
		m := model
		if m == "" {
			m = "claude-sonnet-4-5"
		}
		return &anthropicProvider{apiKey: apiKey, model: m, http: httpClient}, nil
	case "openai", "groq", "gemini":
		m := model
		u := baseURL
		switch {
		case providerName == "groq" && m == "":
			m = "llama-3.3-70b-versatile"
		case providerName == "gemini" && m == "":
			m = "gemini-2.0-flash"
		case m == "":
			m = "gpt-4o"
		}
		if u == "" {
			switch providerName {
			case "groq":
				u = "https://api.groq.com/openai/v1"
			case "gemini":
				u = "https://generativelanguage.googleapis.com/v1beta/openai"
			default:
				u = "https://api.openai.com/v1"
			}
		}
		return &openaiProvider{apiKey: apiKey, model: m, baseURL: u, http: httpClient}, nil
	default:
		return nil, fmt.Errorf("ai.New: unknown provider %q (supported: anthropic, openai, groq, gemini)", providerName)
	}
}
