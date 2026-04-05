package checks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Result struct {
	Name    string `json:"name"`
	Suite   string `json:"suite"`
	Pass    bool   `json:"pass"`
	Message string `json:"message,omitempty"`
	Dur     string `json:"duration"`
}

type Report struct {
	Total   int       `json:"total"`
	Passed  int       `json:"passed"`
	Failed  int       `json:"failed"`
	Skipped int       `json:"skipped"`
	Results []Result  `json:"results"`
	Dur     string    `json:"duration"`
}

type CheckFunc func(r *Runner)

type Runner struct {
	BaseURL    string
	AdminEmail string
	AdminPass  string
	Verbose    bool
	results    []Result
	suite      string
	start      time.Time
	// Cached tokens
	adminToken     string
	candidateToken string
	candidateID    string
	attemptID      string
}

func NewRunner(baseURL, adminEmail, adminPass string, verbose bool) *Runner {
	return &Runner{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		AdminEmail: adminEmail,
		AdminPass:  adminPass,
		Verbose:    verbose,
		start:      time.Now(),
	}
}

func (r *Runner) RunSuite(name string, fn CheckFunc) {
	r.suite = name
	fmt.Printf("▸ %s\n", name)
	fn(r)
	fmt.Println()
}

func (r *Runner) Check(name string, fn func() error) {
	start := time.Now()
	err := fn()
	dur := time.Since(start)

	result := Result{
		Name:  name,
		Suite: r.suite,
		Dur:   dur.Round(time.Millisecond).String(),
	}

	if err != nil {
		result.Pass = false
		result.Message = err.Error()
		fmt.Printf("  ✗ %s — %s (%s)\n", name, err.Error(), result.Dur)
	} else {
		result.Pass = true
		fmt.Printf("  ✓ %s (%s)\n", name, result.Dur)
	}

	r.results = append(r.results, result)
}

func (r *Runner) Report() Report {
	rpt := Report{
		Total:   len(r.results),
		Results: r.results,
		Dur:     time.Since(r.start).Round(time.Millisecond).String(),
	}
	for _, res := range r.results {
		if res.Pass {
			rpt.Passed++
		} else {
			rpt.Failed++
		}
	}
	return rpt
}

func (r *Runner) PrintReport() {
	rpt := r.Report()
	fmt.Println("══════════════════════════════════════════")
	fmt.Printf("  TOTAL: %d  |  PASS: %d  |  FAIL: %d  |  Duration: %s\n",
		rpt.Total, rpt.Passed, rpt.Failed, rpt.Dur)
	fmt.Println("══════════════════════════════════════════")

	if rpt.Failed > 0 {
		fmt.Println("\n  FAILURES:")
		for _, res := range rpt.Results {
			if !res.Pass {
				fmt.Printf("    ✗ [%s] %s: %s\n", res.Suite, res.Name, res.Message)
			}
		}
	}

	if rpt.Failed == 0 {
		fmt.Println("\n  🟢 ALL CHECKS PASSED")
	} else {
		fmt.Printf("\n  🔴 %d CHECK(S) FAILED\n", rpt.Failed)
	}
}

// HTTP helpers

func (r *Runner) Get(path, token string) (*http.Response, []byte, error) {
	return r.do("GET", path, token, nil)
}

func (r *Runner) Post(path, token string, body interface{}) (*http.Response, []byte, error) {
	return r.do("POST", path, token, body)
}

func (r *Runner) Put(path, token string, body interface{}) (*http.Response, []byte, error) {
	return r.do("PUT", path, token, body)
}

func (r *Runner) Delete(path, token string) (*http.Response, []byte, error) {
	return r.do("DELETE", path, token, nil)
}

func (r *Runner) do(method, path, token string, body interface{}) (*http.Response, []byte, error) {
	url := r.BaseURL + path

	var bodyReader io.Reader
	if body != nil {
		j, _ := json.Marshal(body)
		bodyReader = bytes.NewReader(j)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, nil, fmt.Errorf("create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)

	if r.Verbose {
		fmt.Printf("    [%s %s] → %d (%d bytes)\n", method, path, resp.StatusCode, len(data))
	}

	return resp, data, nil
}

func (r *Runner) Login(email, password string) (string, string, error) {
	resp, body, err := r.Post("/api/v1/auth/login", "", map[string]string{
		"email": email, "password": password,
	})
	if err != nil {
		return "", "", err
	}
	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("login failed: %d — %s", resp.StatusCode, string(body))
	}

	var result struct {
		Tokens struct {
			AccessToken string `json:"access_token"`
		} `json:"tokens"`
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", "", fmt.Errorf("parse login response: %w", err)
	}
	return result.Tokens.AccessToken, result.User.ID, nil
}

func (r *Runner) Register(email, password, name string) (string, string, error) {
	resp, body, err := r.Post("/api/v1/auth/register", "", map[string]string{
		"email": email, "password": password, "name": name,
	})
	if err != nil {
		return "", "", err
	}
	if resp.StatusCode != 201 {
		return "", "", fmt.Errorf("register failed: %d — %s", resp.StatusCode, string(body))
	}

	var result struct {
		Tokens struct {
			AccessToken string `json:"access_token"`
		} `json:"tokens"`
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", "", fmt.Errorf("parse register response: %w", err)
	}
	return result.Tokens.AccessToken, result.User.ID, nil
}

func (r *Runner) GetAdminToken() string {
	if r.adminToken != "" {
		return r.adminToken
	}
	token, _, err := r.Login(r.AdminEmail, r.AdminPass)
	if err != nil {
		return ""
	}
	r.adminToken = token
	return token
}

// Assertion helpers

func ExpectStatus(resp *http.Response, expected int) error {
	if resp.StatusCode != expected {
		return fmt.Errorf("expected status %d, got %d", expected, resp.StatusCode)
	}
	return nil
}

func ExpectJSON(body []byte) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("expected valid JSON: %w (body: %s)", err, truncate(string(body), 200))
	}
	return m, nil
}

func ExpectField(m map[string]interface{}, field string) error {
	if _, ok := m[field]; !ok {
		return fmt.Errorf("missing field %q in response (keys: %v)", field, mapKeys(m))
	}
	return nil
}

func ExpectFieldType(m map[string]interface{}, field, typ string) error {
	v, ok := m[field]
	if !ok {
		return fmt.Errorf("missing field %q", field)
	}
	switch typ {
	case "string":
		if _, ok := v.(string); !ok {
			return fmt.Errorf("field %q: expected string, got %T", field, v)
		}
	case "number":
		if _, ok := v.(float64); !ok {
			return fmt.Errorf("field %q: expected number, got %T", field, v)
		}
	case "bool":
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("field %q: expected bool, got %T", field, v)
		}
	case "object":
		if _, ok := v.(map[string]interface{}); !ok {
			return fmt.Errorf("field %q: expected object, got %T", field, v)
		}
	case "array":
		if _, ok := v.([]interface{}); !ok {
			return fmt.Errorf("field %q: expected array, got %T", field, v)
		}
	}
	return nil
}

func mapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
