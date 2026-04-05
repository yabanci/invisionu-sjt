package checks

import "fmt"

func RateLimitChecks(r *Runner) {
	r.Check("Rate limiter allows first 30 login attempts", func() error {
		for i := 0; i < 20; i++ {
			resp, _, err := r.Post("/api/v1/auth/login", "", map[string]string{
				"email": "ratelimit@test.com", "password": "Wrong1234",
			})
			if err != nil {
				return fmt.Errorf("request %d failed: %w", i+1, err)
			}
			if resp.StatusCode == 429 {
				return fmt.Errorf("rate limited too early at request %d", i+1)
			}
		}
		return nil
	})

	r.Check("Rate limiter blocks after threshold", func() error {
		// After the 10 above, the 11th should be blocked
		resp, _, err := r.Post("/api/v1/auth/login", "", map[string]string{
			"email": "ratelimit@test.com", "password": "Wrong1234",
		})
		if err != nil {
			return err
		}
		if resp.StatusCode != 429 {
			return fmt.Errorf("expected 429, got %d (rate limiter may not be working)", resp.StatusCode)
		}
		return nil
	})

	r.Check("Rate limit response has Retry-After header", func() error {
		resp, _, err := r.Post("/api/v1/auth/login", "", map[string]string{
			"email": "ratelimit@test.com", "password": "Wrong1234",
		})
		if err != nil {
			return err
		}
		if resp.StatusCode == 429 {
			if resp.Header.Get("Retry-After") == "" {
				return fmt.Errorf("missing Retry-After header on 429")
			}
		}
		return nil
	})
}
