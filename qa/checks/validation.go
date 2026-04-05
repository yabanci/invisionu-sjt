package checks

import (
	"fmt"
	"time"
)

func ValidationChecks(r *Runner) {
	token := r.GetAdminToken()

	r.Check("Empty email rejected on register", func() error {
		resp, _, _ := r.Post("/api/v1/auth/register", "", map[string]string{
			"email": "", "password": "Test1234", "name": "Test",
		})
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("Invalid email format rejected", func() error {
		resp, _, _ := r.Post("/api/v1/auth/register", "", map[string]string{
			"email": "not-an-email", "password": "Test1234", "name": "Test",
		})
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("Profile rejects invalid home_language", func() error {
		ts := fmt.Sprintf("%d", time.Now().UnixNano())
		email := fmt.Sprintf("qa-val-%s@test.com", ts[:10])
		ct, _, _ := r.Register(email, "QaValid1234", "Validator")
		if ct == "" {
			return fmt.Errorf("setup: register failed")
		}

		resp, _, _ := r.Post("/api/v1/profile", ct, map[string]string{
			"school_name": "Test", "city": "Test", "home_language": "klingon",
		})
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400 for invalid language, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("Profile rejects empty school name", func() error {
		ts := fmt.Sprintf("%d", time.Now().UnixNano())
		email := fmt.Sprintf("qa-val2-%s@test.com", ts[:10])
		ct, _, _ := r.Register(email, "QaValid1234", "Validator")
		if ct == "" {
			return fmt.Errorf("setup: register failed")
		}

		resp, _, _ := r.Post("/api/v1/profile", ct, map[string]string{
			"school_name": "", "city": "Test", "home_language": "bilingual",
		})
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400 for empty school, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("Shortlist rejects invalid status", func() error {
		resp, _, _ := r.Put("/api/v1/candidates/00000000-0000-0000-0000-000000000000/status", token, map[string]string{
			"status": "invalid_status", "note": "",
		})
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400 for invalid status, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("Webhook rejects invalid event type", func() error {
		resp, _, _ := r.Post("/api/v1/admin/webhooks", token, map[string]interface{}{
			"url": "https://example.com/hook", "events": []string{"invalid.event"},
		})
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400 for invalid event, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("Question builder rejects dimension > 10", func() error {
		resp, _, _ := r.Post("/api/v1/admin/questions", token, map[string]interface{}{
			"number": 999, "technique": "FC", "dimension": 15, "body": "Test question?",
			"options": []map[string]string{{"label": "A", "text": "a"}, {"label": "B", "text": "b"}, {"label": "C", "text": "c"}, {"label": "D", "text": "d"}},
		})
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400 for dimension>10, got %d", resp.StatusCode)
		}
		return nil
	})
}
