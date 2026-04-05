package checks

import (
	"encoding/json"
	"fmt"
	"time"
)

func AdminChecks(r *Runner) {
	token := r.GetAdminToken()

	r.Check("Admin can list invites", func() error {
		resp, _, err := r.Get("/api/v1/admin/invites", token)
		if err != nil {
			return err
		}
		return ExpectStatus(resp, 200)
	})

	r.Check("Admin can create invite", func() error {
		resp, body, err := r.Post("/api/v1/admin/invites", token, map[string]interface{}{
			"count": 1,
		})
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 201); err != nil {
			return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
		}
		m, _ := ExpectJSON(body)
		invites, ok := m["invites"].([]interface{})
		if !ok || len(invites) == 0 {
			return fmt.Errorf("expected invites array with 1 item")
		}
		return nil
	})

	r.Check("Admin can create cohort", func() error {
		ts := fmt.Sprintf("%d", time.Now().UnixNano())
		resp, body, err := r.Post("/api/v1/admin/cohorts", token, map[string]string{
			"name": fmt.Sprintf("QA Cohort %s", ts[:10]), "description": "Automated QA test",
		})
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 201); err != nil {
			return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
		}
		return nil
	})

	r.Check("Admin can list cohorts", func() error {
		resp, _, err := r.Get("/api/v1/admin/cohorts", token)
		if err != nil {
			return err
		}
		return ExpectStatus(resp, 200)
	})

	r.Check("Admin can create webhook", func() error {
		resp, body, err := r.Post("/api/v1/admin/webhooks", token, map[string]interface{}{
			"url":    "https://example.com/qa-test-hook",
			"events": []string{"analysis.completed"},
			"secret": "test-secret",
		})
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 201); err != nil {
			return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
		}
		return nil
	})

	r.Check("Webhook list does NOT expose secrets", func() error {
		_, body, err := r.Get("/api/v1/admin/webhooks", token)
		if err != nil {
			return err
		}
		var m map[string]interface{}
		json.Unmarshal(body, &m)
		webhooks, _ := m["webhooks"].([]interface{})
		for _, w := range webhooks {
			wm, _ := w.(map[string]interface{})
			if secret, ok := wm["secret"]; ok && secret != nil {
				s, _ := secret.(string)
				if s != "" {
					return fmt.Errorf("SECURITY: webhook secret exposed in list response!")
				}
			}
		}
		return nil
	})

	r.Check("Admin can create SJT question", func() error {
		resp, body, err := r.Post("/api/v1/admin/questions", token, map[string]interface{}{
			"number": 999, "technique": "FC", "dimension": 1,
			"body": "QA test question: What would you do?",
			"options": []map[string]string{
				{"label": "A", "text": "Option A"},
				{"label": "B", "text": "Option B"},
				{"label": "C", "text": "Option C"},
				{"label": "D", "text": "Option D"},
			},
		})
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 201); err != nil {
			return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
		}
		return nil
	})

	r.Check("Admin can create essay question", func() error {
		resp, body, err := r.Post("/api/v1/admin/essay-questions", token, map[string]interface{}{
			"number": 99, "body": "QA test essay: Reflect on your experience.", "dimension": 1,
		})
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 201); err != nil {
			return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
		}
		return nil
	})

	r.Check("Admin stats include status_breakdown", func() error {
		_, body, err := r.Get("/api/v1/admin/stats", token)
		if err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		if err := ExpectFieldType(m, "status_breakdown", "object"); err != nil {
			return err
		}
		return nil
	})
}
