package ai

import (
	"fmt"
	"log"
)

// FailoverProvider tries multiple providers in order, falling back on errors.
type FailoverProvider struct {
	providers []namedProvider
}

type namedProvider struct {
	name     string
	provider Provider
}

// NewFailover creates a provider that tries primary first, then fallbacks in order.
func NewFailover(primary Provider, primaryName string, fallbacks []struct{ Name, Provider, APIKey, Model, BaseURL string }) *FailoverProvider {
	fp := &FailoverProvider{
		providers: []namedProvider{{name: primaryName, provider: primary}},
	}

	for _, fb := range fallbacks {
		p, err := New(fb.Provider, fb.APIKey, fb.Model, fb.BaseURL)
		if err != nil {
			log.Printf("ai.failover: skip %s: %v", fb.Name, err)
			continue
		}
		fp.providers = append(fp.providers, namedProvider{name: fb.Name, provider: p})
	}

	log.Printf("ai.failover: initialized with %d providers: %s", len(fp.providers), fp.names())
	return fp
}

func (fp *FailoverProvider) names() string {
	var names string
	for i, p := range fp.providers {
		if i > 0 {
			names += " → "
		}
		names += p.name
	}
	return names
}

// Complete tries each provider in order until one succeeds.
func (fp *FailoverProvider) Complete(system, userMsg string, maxTokens int) (string, int, error) {
	var lastErr error
	for _, np := range fp.providers {
		resp, tokens, err := np.provider.Complete(system, userMsg, maxTokens)
		if err == nil {
			return resp, tokens, nil
		}
		lastErr = err
		log.Printf("ai.failover: %s failed: %v — trying next", np.name, err)
	}
	return "", 0, fmt.Errorf("all %d providers failed, last error: %w", len(fp.providers), lastErr)
}
