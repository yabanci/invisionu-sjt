package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type openaiProvider struct {
	apiKey  string
	model   string
	baseURL string
	http    *http.Client
}

type openaiRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	Messages  []openaiMessage `json:"messages"`
}

type openaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openaiResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

func (p *openaiProvider) Complete(system, userMsg string, maxTokens int) (string, int, error) {
	body, err := json.Marshal(openaiRequest{
		Model:     p.model,
		MaxTokens: maxTokens,
		Messages: []openaiMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: userMsg},
		},
	})
	if err != nil {
		return "", 0, fmt.Errorf("openai.Complete: marshal: %w", err)
	}

	url := p.baseURL + "/chat/completions"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", 0, fmt.Errorf("openai.Complete: new request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.http.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("openai.Complete: do: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", 0, fmt.Errorf("openai.Complete: read body: %w", err)
	}

	var out openaiResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		// Gemini sometimes returns an array instead of an object
		var arr []map[string]interface{}
		if json.Unmarshal(raw, &arr) == nil && len(arr) > 0 {
			if errObj, ok := arr[0]["error"].(map[string]interface{}); ok {
				msg, _ := errObj["message"].(string)
				return "", 0, fmt.Errorf("openai.Complete: api error: %s", msg)
			}
		}
		return "", 0, fmt.Errorf("openai.Complete: unmarshal: %w", err)
	}
	if out.Error != nil {
		return "", 0, fmt.Errorf("openai.Complete: api error %s: %s", out.Error.Type, out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", 0, fmt.Errorf("openai.Complete: empty response")
	}

	return out.Choices[0].Message.Content, out.Usage.TotalTokens, nil
}
