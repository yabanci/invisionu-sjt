package checks

import (
	"encoding/json"
	"fmt"
	"time"
)

func CandidateFlowChecks(r *Runner) {
	var token, userID, attemptID string
	ts := fmt.Sprintf("%d", time.Now().UnixNano())
	email := fmt.Sprintf("qa-flow-%s@test.com", ts[:10])

	r.Check("E2E: Register new candidate", func() error {
		var err error
		token, userID, err = r.Register(email, "QaFlow1234", "QA Flow User")
		if err != nil {
			return err
		}
		if token == "" || userID == "" {
			return fmt.Errorf("empty token or userID")
		}
		return nil
	})

	r.Check("E2E: Get profile (not completed)", func() error {
		resp, body, err := r.Get("/api/v1/profile", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		completed, _ := m["profile_completed"].(bool)
		if completed {
			return fmt.Errorf("expected profile_completed=false for new user")
		}
		return nil
	})

	r.Check("E2E: Submit profile", func() error {
		resp, body, err := r.Post("/api/v1/profile", token, map[string]string{
			"school_name": "QA Test School", "city": "Almaty", "home_language": "bilingual",
		})
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
		}
		m, _ := ExpectJSON(body)
		if completed, _ := m["profile_completed"].(bool); !completed {
			return fmt.Errorf("expected profile_completed=true after submit")
		}
		return nil
	})

	r.Check("E2E: Create attempt", func() error {
		resp, body, err := r.Post("/api/v1/attempts", token, map[string]string{
			"channel": "web", "locale": "en",
		})
		if err != nil {
			return err
		}
		if resp.StatusCode != 200 && resp.StatusCode != 201 {
			return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
		}
		var attempt struct {
			ID string `json:"id"`
		}
		json.Unmarshal(body, &attempt)
		attemptID = attempt.ID
		if attemptID == "" {
			return fmt.Errorf("no attempt ID returned")
		}
		return nil
	})

	r.Check("E2E: Fetch questions", func() error {
		resp, body, err := r.Get("/api/v1/questions", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		questions, ok := m["questions"].([]interface{})
		if !ok || len(questions) == 0 {
			return fmt.Errorf("expected non-empty questions array")
		}
		// Verify first question has required fields
		q, _ := questions[0].(map[string]interface{})
		for _, f := range []string{"id", "number", "body", "options", "dimension", "technique"} {
			if _, ok := q[f]; !ok {
				return fmt.Errorf("question missing field %q", f)
			}
		}
		return nil
	})

	r.Check("E2E: Submit answers for first 5 questions", func() error {
		// Get questions first
		_, body, err := r.Get("/api/v1/questions", token)
		if err != nil {
			return err
		}
		var qs struct {
			Questions []struct {
				ID string `json:"id"`
			} `json:"questions"`
		}
		json.Unmarshal(body, &qs)

		limit := 5
		if len(qs.Questions) < limit {
			limit = len(qs.Questions)
		}

		answers := make([]map[string]interface{}, limit)
		for i := 0; i < limit; i++ {
			answers[i] = map[string]interface{}{
				"question_id": qs.Questions[i].ID,
				"rankings":    map[string]int{"A": 1, "B": 2, "C": 3, "D": 4},
			}
		}

		resp, respBody, err := r.Post(fmt.Sprintf("/api/v1/attempts/%s/answers", attemptID), token, map[string]interface{}{
			"answers": answers,
		})
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return fmt.Errorf("status %d: %s", resp.StatusCode, string(respBody))
		}
		m, _ := ExpectJSON(respBody)
		saved, _ := m["saved"].(float64)
		if int(saved) != limit {
			return fmt.Errorf("expected saved=%d, got %v", limit, saved)
		}
		return nil
	})

	r.Check("E2E: Complete attempt triggers analysis", func() error {
		resp, body, err := r.Post(fmt.Sprintf("/api/v1/attempts/%s/complete", attemptID), token, nil)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
		}
		m, _ := ExpectJSON(body)
		if err := ExpectField(m, "analysis_id"); err != nil {
			return err
		}
		status, _ := m["status"].(string)
		if status != "pending" {
			return fmt.Errorf("expected status=pending, got %q", status)
		}
		return nil
	})

	r.Check("E2E: Get analysis returns pending/processing/done", func() error {
		resp, body, err := r.Get(fmt.Sprintf("/api/v1/analysis/%s", attemptID), token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		status, _ := m["status"].(string)
		valid := map[string]bool{"pending": true, "processing": true, "done": true, "failed": true}
		if !valid[status] {
			return fmt.Errorf("unexpected analysis status %q", status)
		}
		return nil
	})

	r.Check("E2E: Double-complete returns error", func() error {
		resp, _, err := r.Post(fmt.Sprintf("/api/v1/attempts/%s/complete", attemptID), token, nil)
		if err != nil {
			return err
		}
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400 for double-complete, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("E2E: Notifications endpoint works", func() error {
		resp, body, err := r.Get("/api/v1/notifications", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		if err := ExpectField(m, "notifications"); err != nil {
			return err
		}
		if err := ExpectField(m, "unread_count"); err != nil {
			return err
		}
		return nil
	})

	r.Check("E2E: Preferences endpoint works", func() error {
		resp, body, err := r.Get("/api/v1/preferences", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		for _, f := range []string{"blind_mode", "onboarding_seen"} {
			if err := ExpectField(m, f); err != nil {
				return err
			}
		}
		return nil
	})
}
