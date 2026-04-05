package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type APIClient struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) *APIClient {
	return &APIClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type Question struct {
	ID        string          `json:"id"`
	Number    int             `json:"number"`
	Technique string          `json:"technique"`
	Dimension int             `json:"dimension"`
	Body      string          `json:"body"`
	Context   *string         `json:"context,omitempty"`
	Options   json.RawMessage `json:"options"`
}

type Option struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

type Attempt struct {
	ID string `json:"id"`
}

type Analysis struct {
	Status          string          `json:"status"`
	DimensionScores json.RawMessage `json:"dimension_scores"`
	ConsistencyScore *int           `json:"consistency_score"`
}

func (c *APIClient) GetQuestions(token string) ([]*Question, error) {
	req, _ := http.NewRequest(http.MethodGet, c.baseURL+"/api/v1/questions", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GetQuestions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("GetQuestions: status %d", resp.StatusCode)
	}

	var result struct {
		Questions []*Question `json:"questions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("GetQuestions: decode: %w", err)
	}
	return result.Questions, nil
}

func (c *APIClient) CreateAttempt(token, locale string) (*Attempt, error) {
	body, _ := json.Marshal(map[string]string{
		"channel": "telegram",
		"locale":  locale,
	})

	req, _ := http.NewRequest(http.MethodPost, c.baseURL+"/api/v1/attempts", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("CreateAttempt: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("CreateAttempt: status %d", resp.StatusCode)
	}

	var attempt Attempt
	if err := json.NewDecoder(resp.Body).Decode(&attempt); err != nil {
		return nil, fmt.Errorf("CreateAttempt: decode: %w", err)
	}
	return &attempt, nil
}

func (c *APIClient) SubmitAnswers(token, attemptID string, answers []map[string]interface{}) error {
	body, _ := json.Marshal(map[string]interface{}{"answers": answers})

	req, _ := http.NewRequest(http.MethodPost,
		fmt.Sprintf("%s/api/v1/attempts/%s/answers", c.baseURL, attemptID),
		bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("SubmitAnswers: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) //nolint:errcheck

	if resp.StatusCode >= 400 {
		return fmt.Errorf("SubmitAnswers: status %d", resp.StatusCode)
	}
	return nil
}

func (c *APIClient) CompleteAttempt(token, attemptID string) error {
	req, _ := http.NewRequest(http.MethodPost,
		fmt.Sprintf("%s/api/v1/attempts/%s/complete", c.baseURL, attemptID),
		nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("CompleteAttempt: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) //nolint:errcheck

	if resp.StatusCode >= 400 {
		return fmt.Errorf("CompleteAttempt: status %d", resp.StatusCode)
	}
	return nil
}

func (c *APIClient) RegisterTelegramUser(telegramID int64, name, locale string) (string, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"telegram_id": telegramID,
		"name":        name,
		"locale":      locale,
	})

	req, _ := http.NewRequest(http.MethodPost, c.baseURL+"/api/v1/auth/register/telegram", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("RegisterTelegramUser: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("RegisterTelegramUser: status %d", resp.StatusCode)
	}

	var result struct {
		Tokens struct {
			AccessToken string `json:"access_token"`
		} `json:"tokens"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("RegisterTelegramUser: decode: %w", err)
	}
	return result.Tokens.AccessToken, nil
}

// SubmitProfile sends the candidate's background profile to POST /api/v1/profile.
func (c *APIClient) SubmitProfile(token, schoolName, city, homeLanguage string) error {
	body, _ := json.Marshal(map[string]string{
		"school_name":   schoolName,
		"city":          city,
		"home_language": homeLanguage,
	})

	req, _ := http.NewRequest(http.MethodPost, c.baseURL+"/api/v1/profile", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("SubmitProfile: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) //nolint:errcheck

	if resp.StatusCode >= 400 {
		return fmt.Errorf("SubmitProfile: status %d", resp.StatusCode)
	}
	return nil
}

type EssayQuestion struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	Body   string `json:"body"`
}

func (c *APIClient) GetEssayQuestions(token string) ([]*EssayQuestion, error) {
	req, _ := http.NewRequest(http.MethodGet, c.baseURL+"/api/v1/essays/questions", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GetEssayQuestions: %w", err)
	}
	defer resp.Body.Close()

	var result []*EssayQuestion
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("GetEssayQuestions: decode: %w", err)
	}
	return result, nil
}

func (c *APIClient) SubmitEssays(token, attemptID string, answers []map[string]string) error {
	body, _ := json.Marshal(map[string]interface{}{"answers": answers})

	req, _ := http.NewRequest(http.MethodPost,
		fmt.Sprintf("%s/api/v1/attempts/%s/essays", c.baseURL, attemptID),
		bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("SubmitEssays: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) //nolint:errcheck

	if resp.StatusCode >= 400 {
		return fmt.Errorf("SubmitEssays: status %d", resp.StatusCode)
	}
	return nil
}

func (c *APIClient) GetAnalysis(token, attemptID string) (*Analysis, error) {
	req, _ := http.NewRequest(http.MethodGet,
		fmt.Sprintf("%s/api/v1/analysis/%s", c.baseURL, attemptID),
		nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GetAnalysis: %w", err)
	}
	defer resp.Body.Close()

	var analysis Analysis
	if err := json.NewDecoder(resp.Body).Decode(&analysis); err != nil {
		return nil, fmt.Errorf("GetAnalysis: decode: %w", err)
	}
	return &analysis, nil
}
