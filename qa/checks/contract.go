package checks

import "fmt"

func ContractChecks(r *Runner) {
	token := r.GetAdminToken()

	r.Check("GET /questions shape matches frontend", func() error {
		resp, body, err := r.Get("/api/v1/questions", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, err := ExpectJSON(body)
		if err != nil {
			return err
		}
		if err := ExpectFieldType(m, "questions", "array"); err != nil {
			return err
		}
		if err := ExpectFieldType(m, "total", "number"); err != nil {
			return err
		}
		return nil
	})

	r.Check("GET /candidates shape matches frontend", func() error {
		resp, body, err := r.Get("/api/v1/candidates", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, err := ExpectJSON(body)
		if err != nil {
			return err
		}
		if err := ExpectFieldType(m, "candidates", "array"); err != nil {
			return err
		}
		candidates, _ := m["candidates"].([]interface{})
		if len(candidates) > 0 {
			c, _ := candidates[0].(map[string]interface{})
			if err := ExpectField(c, "user"); err != nil {
				return fmt.Errorf("candidate[0] %w", err)
			}
			if err := ExpectField(c, "attempts"); err != nil {
				return fmt.Errorf("candidate[0] %w", err)
			}
			user, _ := c["user"].(map[string]interface{})
			for _, f := range []string{"id", "email", "role"} {
				if _, ok := user[f]; !ok {
					return fmt.Errorf("candidate.user missing %q", f)
				}
			}
		}
		return nil
	})

	r.Check("GET /admin/stats has required fields", func() error {
		resp, body, err := r.Get("/api/v1/admin/stats", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		for _, f := range []string{"total_candidates", "completed", "pending", "status_breakdown"} {
			if err := ExpectField(m, f); err != nil {
				return err
			}
		}
		return nil
	})

	r.Check("GET /admin/invites shape", func() error {
		resp, body, err := r.Get("/api/v1/admin/invites", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		if err := ExpectFieldType(m, "invites", "array"); err != nil {
			return err
		}
		return nil
	})

	r.Check("GET /admin/cohorts shape", func() error {
		resp, body, err := r.Get("/api/v1/admin/cohorts", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		if err := ExpectField(m, "cohorts"); err != nil {
			return err
		}
		return nil
	})

	r.Check("GET /admin/audit shape", func() error {
		resp, body, err := r.Get("/api/v1/admin/audit", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		if err := ExpectField(m, "entries"); err != nil {
			return err
		}
		return nil
	})

	r.Check("GET /admin/webhooks shape", func() error {
		resp, body, err := r.Get("/api/v1/admin/webhooks", token)
		if err != nil {
			return err
		}
		if err := ExpectStatus(resp, 200); err != nil {
			return err
		}
		m, _ := ExpectJSON(body)
		if err := ExpectField(m, "webhooks"); err != nil {
			return err
		}
		return nil
	})

	r.Check("Error responses always have error+code fields", func() error {
		// Hit invalid endpoint with auth
		resp, body, _ := r.Get("/api/v1/analysis/not-a-uuid", token)
		if resp == nil {
			return fmt.Errorf("no response")
		}
		m, _ := ExpectJSON(body)
		if err := ExpectField(m, "error"); err != nil {
			return fmt.Errorf("error response missing 'error' field")
		}
		if err := ExpectField(m, "code"); err != nil {
			return fmt.Errorf("error response missing 'code' field")
		}
		return nil
	})
}
