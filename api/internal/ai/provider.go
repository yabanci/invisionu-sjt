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
	case "openai", "groq", "gemini", "cerebras", "together", "openrouter":
		m := model
		u := baseURL
		if m == "" {
			switch providerName {
			case "groq":
				m = "llama-3.3-70b-versatile"
			case "gemini":
				m = "gemini-2.0-flash"
			case "cerebras":
				m = "llama-3.3-70b"
			case "together":
				m = "meta-llama/Llama-3.3-70B-Instruct-Turbo"
			case "openrouter":
				m = "meta-llama/llama-3.3-70b-instruct:free"
			default:
				m = "gpt-4o"
			}
		}
		if u == "" {
			switch providerName {
			case "groq":
				u = "https://api.groq.com/openai/v1"
			case "gemini":
				u = "https://generativelanguage.googleapis.com/v1beta/openai"
			case "cerebras":
				u = "https://api.cerebras.ai/v1"
			case "together":
				u = "https://api.together.xyz/v1"
			case "openrouter":
				u = "https://openrouter.ai/api/v1"
			default:
				u = "https://api.openai.com/v1"
			}
		}
		return &openaiProvider{apiKey: apiKey, model: m, baseURL: u, http: httpClient}, nil
	default:
		return nil, fmt.Errorf("ai.New: unknown provider %q (supported: anthropic, openai, groq, gemini, cerebras, together, openrouter)", providerName)
	}
}
