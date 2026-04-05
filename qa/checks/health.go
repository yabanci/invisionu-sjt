package checks

import "fmt"

func HealthChecks(r *Runner) {
	r.Check("API health endpoint responds", func() error {
		resp, body, err := r.Get("/health", "")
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
		return ExpectField(m, "status")
	})

	r.Check("API returns JSON content-type", func() error {
		resp, _, err := r.Get("/health", "")
		if err != nil {
			return err
		}
		ct := resp.Header.Get("Content-Type")
		if ct == "" || (ct != "application/json" && ct != "application/json; charset=utf-8") {
			return fmt.Errorf("expected JSON content-type, got %q", ct)
		}
		return nil
	})

	r.Check("Unknown endpoint returns 404/405", func() error {
		resp, _, err := r.Get("/api/v1/nonexistent-endpoint-xyz", "")
		if err != nil {
			return err
		}
		if resp.StatusCode != 404 && resp.StatusCode != 405 {
			return fmt.Errorf("expected 404 or 405, got %d", resp.StatusCode)
		}
		return nil
	})
}
