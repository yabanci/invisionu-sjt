package ai

import (
	"context"
	"testing"
)

func TestNewClient_EmptyAPIKey(t *testing.T) {
	c := NewClient("anthropic", "", "model", "")
	if c != nil {
		t.Error("NewClient with empty API key should return nil")
	}
}

func TestNewClient_InvalidProvider(t *testing.T) {
	c := NewClient("nonexistent", "key", "model", "")
	if c != nil {
		t.Error("NewClient with invalid provider should return nil")
	}
}

func TestComplete_NilClient(t *testing.T) {
	var c *Client
	resp, err := c.Complete(context.Background(), "hello")
	if err != nil {
		t.Errorf("Complete on nil client should not error, got: %v", err)
	}
	if resp != "" {
		t.Errorf("Complete on nil client should return empty string, got: %q", resp)
	}
}

func TestComplete_NilProvider(t *testing.T) {
	c := &Client{provider: nil}
	resp, err := c.Complete(context.Background(), "hello")
	if err != nil {
		t.Errorf("Complete with nil provider should not error, got: %v", err)
	}
	if resp != "" {
		t.Errorf("Complete with nil provider should return empty string, got: %q", resp)
	}
}
