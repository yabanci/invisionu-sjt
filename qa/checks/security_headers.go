package checks

import "fmt"

func SecurityHeaderChecks(r *Runner) {
	r.Check("X-Content-Type-Options: nosniff", func() error {
		resp, _, err := r.Get("/health", "")
		if err != nil {
			return err
		}
		v := resp.Header.Get("X-Content-Type-Options")
		if v != "nosniff" {
			return fmt.Errorf("expected 'nosniff', got %q", v)
		}
		return nil
	})

	r.Check("X-Frame-Options: DENY", func() error {
		resp, _, _ := r.Get("/health", "")
		v := resp.Header.Get("X-Frame-Options")
		if v != "DENY" {
			return fmt.Errorf("expected 'DENY', got %q", v)
		}
		return nil
	})

	r.Check("X-XSS-Protection header present", func() error {
		resp, _, _ := r.Get("/health", "")
		v := resp.Header.Get("X-XSS-Protection")
		if v == "" {
			return fmt.Errorf("missing X-XSS-Protection header")
		}
		return nil
	})

	r.Check("Referrer-Policy header present", func() error {
		resp, _, _ := r.Get("/health", "")
		v := resp.Header.Get("Referrer-Policy")
		if v == "" {
			return fmt.Errorf("missing Referrer-Policy header")
		}
		return nil
	})

	r.Check("Content-Security-Policy header present", func() error {
		resp, _, _ := r.Get("/health", "")
		v := resp.Header.Get("Content-Security-Policy")
		if v == "" {
			return fmt.Errorf("missing Content-Security-Policy header")
		}
		return nil
	})

	r.Check("Permissions-Policy header present", func() error {
		resp, _, _ := r.Get("/health", "")
		v := resp.Header.Get("Permissions-Policy")
		if v == "" {
			return fmt.Errorf("missing Permissions-Policy header")
		}
		return nil
	})

	r.Check("No server version disclosure", func() error {
		resp, _, _ := r.Get("/health", "")
		server := resp.Header.Get("Server")
		if server != "" {
			return fmt.Errorf("Server header exposes: %q (remove to prevent fingerprinting)", server)
		}
		return nil
	})
}
