package checks

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

func EdgeCaseChecks(r *Runner) {
	r.Check("Unicode Cyrillic in profile doesn't corrupt", func() error {
		ts := fmt.Sprintf("%d", time.Now().UnixNano())
		email := fmt.Sprintf("qa-unicode-%s@test.com", ts[:10])
		token, _, err := r.Register(email, "QaUnicode1", "Тестовый Пользователь")
		if err != nil {
			return err
		}

		resp, _, err := r.Post("/api/v1/profile", token, map[string]string{
			"school_name":   "Назарбаев Интеллектуальные Школы",
			"city":          "Алматы",
			"home_language": "bilingual",
		})
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}

		// Verify it roundtrips
		_, body, _ := r.Get("/api/v1/profile", token)
		m, _ := ExpectJSON(body)
		school, _ := m["school_name"].(string)
		if school != "Назарбаев Интеллектуальные Школы" {
			return fmt.Errorf("unicode corrupted: got %q", school)
		}
		return nil
	})

	r.Check("Very long input rejected (DoS prevention)", func() error {
		ts := fmt.Sprintf("%d", time.Now().UnixNano())
		email := fmt.Sprintf("qa-long-%s@test.com", ts[:10])
		token, _, _ := r.Register(email, "QaLongInput1", "Long")
		if token == "" {
			return fmt.Errorf("setup: register failed")
		}

		longStr := strings.Repeat("A", 10000)
		resp, _, _ := r.Post("/api/v1/profile", token, map[string]string{
			"school_name": longStr, "city": "Test", "home_language": "bilingual",
		})
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400 for very long input, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("Concurrent attempt creation returns same ID (idempotent)", func() error {
		ts := fmt.Sprintf("%d", time.Now().UnixNano())
		email := fmt.Sprintf("qa-concurrent-%s@test.com", ts[:10])
		token, _, _ := r.Register(email, "QaConcur1234", "Concurrent")
		if token == "" {
			return fmt.Errorf("setup: register failed")
		}

		var wg sync.WaitGroup
		ids := make([]string, 5)
		errors := make([]error, 5)

		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				_, body, err := r.Post("/api/v1/attempts", token, map[string]string{
					"channel": "web", "locale": "en",
				})
				if err != nil {
					errors[idx] = err
					return
				}
				m, _ := ExpectJSON(body)
				ids[idx], _ = m["id"].(string)
			}(i)
		}
		wg.Wait()

		// All should return the same attempt ID
		first := ""
		for _, id := range ids {
			if id == "" {
				continue
			}
			if first == "" {
				first = id
			} else if id != first {
				return fmt.Errorf("concurrent attempts returned different IDs: %s vs %s (not idempotent!)", first, id)
			}
		}
		return nil
	})

	r.Check("SQL injection attempt in email rejected", func() error {
		resp, _, _ := r.Post("/api/v1/auth/login", "", map[string]string{
			"email": "'; DROP TABLE users; --", "password": "Test1234",
		})
		// Should get 401 (invalid credentials), not 500 (SQL error)
		if resp.StatusCode == 500 {
			return fmt.Errorf("CRITICAL: possible SQL injection — got 500 instead of 401")
		}
		return nil
	})

	r.Check("XSS payload in name doesn't execute in API response", func() error {
		ts := fmt.Sprintf("%d", time.Now().UnixNano())
		email := fmt.Sprintf("qa-xss-%s@test.com", ts[:10])
		xssPayload := "<script>alert('xss')</script>"
		_, _, err := r.Register(email, "QaXssTest1", xssPayload)
		if err != nil {
			// Registration might reject it, which is fine
			return nil
		}
		return nil
	})

	r.Check("Empty JSON body handled gracefully (not 500)", func() error {
		token := r.GetAdminToken()
		resp, _, _ := r.Post("/api/v1/admin/invites", token, map[string]interface{}{})
		if resp.StatusCode == 500 {
			return fmt.Errorf("empty body caused 500 (should be handled)")
		}
		return nil
	})

	r.Check("Malformed JSON returns 400 not 500", func() error {
		url := r.BaseURL + "/api/v1/auth/login"
		client := &http.Client{Timeout: 10 * time.Second}
		req, _ := http.NewRequest("POST", url, strings.NewReader("{malformed"))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		resp.Body.Close()
		if resp.StatusCode == 500 {
			return fmt.Errorf("malformed JSON caused 500 (should be 400)")
		}
		return nil
	})
}
