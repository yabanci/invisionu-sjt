package checks

import (
	"fmt"
	"time"
)

func AuthzChecks(r *Runner) {
	// Register a fresh candidate for IDOR tests
	var candidateToken, candidateID string

	r.Check("Register test candidate for authz tests", func() error {
		ts := fmt.Sprintf("%d", time.Now().UnixNano())
		email := fmt.Sprintf("qa-authz-%s@test.com", ts[:10])
		var err error
		candidateToken, candidateID, err = r.Register(email, "QaTest1234", "QA Candidate")
		if err != nil {
			return err
		}
		if candidateToken == "" {
			return fmt.Errorf("no token returned")
		}
		return nil
	})

	r.Check("Candidate cannot access /candidates (committee-only)", func() error {
		resp, _, err := r.Get("/api/v1/candidates", candidateToken)
		if err != nil {
			return err
		}
		if resp.StatusCode != 403 {
			return fmt.Errorf("expected 403, got %d (IDOR: candidate can list all candidates!)", resp.StatusCode)
		}
		return nil
	})

	r.Check("Candidate cannot access /admin/stats", func() error {
		resp, _, err := r.Get("/api/v1/admin/stats", candidateToken)
		if err != nil {
			return err
		}
		if resp.StatusCode != 403 {
			return fmt.Errorf("expected 403, got %d (candidate accessing admin!)", resp.StatusCode)
		}
		return nil
	})

	r.Check("Candidate cannot access /admin/invites", func() error {
		resp, _, err := r.Get("/api/v1/admin/invites", candidateToken)
		if err != nil {
			return err
		}
		if resp.StatusCode != 403 {
			return fmt.Errorf("expected 403, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("Candidate cannot access /admin/audit", func() error {
		resp, _, err := r.Get("/api/v1/admin/audit", candidateToken)
		if err != nil {
			return err
		}
		if resp.StatusCode != 403 {
			return fmt.Errorf("expected 403, got %d", resp.StatusCode)
		}
		return nil
	})

	r.Check("Candidate cannot update another candidate's status", func() error {
		resp, _, err := r.Put("/api/v1/candidates/00000000-0000-0000-0000-000000000000/status", candidateToken, map[string]string{
			"status": "shortlisted", "note": "hacked",
		})
		if err != nil {
			return err
		}
		if resp.StatusCode != 403 {
			return fmt.Errorf("expected 403, got %d (IDOR: candidate can change status!)", resp.StatusCode)
		}
		return nil
	})

	r.Check("Candidate cannot access other user's analysis", func() error {
		// Try to access a random UUID analysis
		resp, _, err := r.Get("/api/v1/analysis/00000000-0000-0000-0000-000000000001", candidateToken)
		if err != nil {
			return err
		}
		// Should be 404 (not found) or 403 (forbidden), not 200
		if resp.StatusCode == 200 {
			return fmt.Errorf("IDOR: candidate can access arbitrary analysis!")
		}
		return nil
	})

	_ = candidateID
}
