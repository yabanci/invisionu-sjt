package checks

import (
	"encoding/json"
	"fmt"
)

func AuthChecks(r *Runner) {
	r.Check("Login with valid credentials returns tokens", func() error {
		token := r.GetAdminToken()
		if token == "" {
			return fmt.Errorf("failed to get admin token")
		}
		return nil
	})

	r.Check("Login with wrong password returns 401", func() error {
		resp, _, err := r.Post("/api/v1/auth/login", "", map[string]string{
			"email": r.AdminEmail, "password": "wrongpassword",
		})
		if err != nil {
			return err
		}
		return ExpectStatus(resp, 401)
	})

	r.Check("Login error message is generic (no user enumeration)", func() error {
		resp, body, err := r.Post("/api/v1/auth/login", "", map[string]string{
			"email": "nonexistent@example.com", "password": "Test1234",
		})
		if err != nil {
			return err
		}
		if resp.StatusCode != 401 {
			return fmt.Errorf("expected 401, got %d", resp.StatusCode)
		}
		m, err := ExpectJSON(body)
		if err != nil {
			return err
		}
		msg, _ := m["error"].(string)
		if msg != "invalid credentials" {
			return fmt.Errorf("expected generic error, got %q (might leak user existence)", msg)
		}
		return nil
	})

	r.Check("Login response has correct shape", func() error {
		resp, body, err := r.Post("/api/v1/auth/login", "", map[string]string{
			"email": r.AdminEmail, "password": r.AdminPass,
		})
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
		for _, field := range []string{"tokens", "user"} {
			if err := ExpectField(m, field); err != nil {
				return err
			}
		}
		tokens, _ := m["tokens"].(map[string]interface{})
		if tokens == nil {
			return fmt.Errorf("tokens is not an object")
		}
		if _, ok := tokens["access_token"]; !ok {
			return fmt.Errorf("missing tokens.access_token")
		}
		if _, ok := tokens["refresh_token"]; !ok {
			return fmt.Errorf("missing tokens.refresh_token")
		}
		user, _ := m["user"].(map[string]interface{})
		if user == nil {
			return fmt.Errorf("user is not an object")
		}
		for _, f := range []string{"id", "email", "role"} {
			if _, ok := user[f]; !ok {
				return fmt.Errorf("missing user.%s", f)
			}
		}
		return nil
	})

	r.Check("Password never appears in login response", func() error {
		_, body, err := r.Post("/api/v1/auth/login", "", map[string]string{
			"email": r.AdminEmail, "password": r.AdminPass,
		})
		if err != nil {
			return err
		}
		var raw map[string]interface{}
		json_Unmarshal(body, &raw)
		user, _ := raw["user"].(map[string]interface{})
		if user != nil {
			if _, has := user["password"]; has {
				return fmt.Errorf("CRITICAL: password field present in response!")
			}
		}
		return nil
	})

	r.Check("Expired/invalid token returns 401", func() error {
		resp, _, err := r.Get("/api/v1/profile", "invalid.token.here")
		if err != nil {
			return err
		}
		return ExpectStatus(resp, 401)
	})

	r.Check("Missing token returns 401", func() error {
		resp, _, err := r.Get("/api/v1/profile", "")
		if err != nil {
			return err
		}
		return ExpectStatus(resp, 401)
	})

	r.Check("Register with weak password rejected", func() error {
		resp, body, err := r.Post("/api/v1/auth/register", "", map[string]string{
			"email": "weakpass@test.com", "password": "short", "name": "Test",
		})
		if err != nil {
			return err
		}
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400 for weak password, got %d: %s", resp.StatusCode, string(body))
		}
		return nil
	})

	r.Check("Register requires uppercase + digit in password", func() error {
		resp, _, err := r.Post("/api/v1/auth/register", "", map[string]string{
			"email": "nodigit@test.com", "password": "alllowercase", "name": "Test",
		})
		if err != nil {
			return err
		}
		if resp.StatusCode != 400 {
			return fmt.Errorf("expected 400 for password without uppercase, got %d", resp.StatusCode)
		}
		return nil
	})
}

func json_Unmarshal(data []byte, v interface{}) {
	_ = json.Unmarshal(data, v)
}
