package ai

import (
	"context"
	"log"
)

// Client wraps a Provider for simple text completion.
type Client struct {
	provider Provider
}

// NewClient creates a Client. Returns nil if provider can't be initialized.
func NewClient(providerName, apiKey, model, baseURL string) *Client {
	if apiKey == "" {
		return nil
	}
	p, err := New(providerName, apiKey, model, baseURL)
	if err != nil {
		log.Printf("ai.NewClient: %v", err)
		return nil
	}
	return &Client{provider: p}
}

// Complete sends a prompt and returns the response text.
func (c *Client) Complete(_ context.Context, prompt string) (string, error) {
	if c == nil || c.provider == nil {
		return "", nil
	}
	resp, _, err := c.provider.Complete("You are a helpful AI assistant.", prompt, 1000)
	return resp, err
}
