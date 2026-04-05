package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateQuestion_Validation(t *testing.T) {
	h := &BuilderHandler{} // nil stores — we only test validation, never hit the DB

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{
			name:       "empty body field",
			body:       `{"number":1,"technique":"FC","dimension":1,"body":"","options":[{"label":"A","text":"a"},{"label":"B","text":"b"},{"label":"C","text":"c"},{"label":"D","text":"d"}]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "dimension too low",
			body:       `{"number":1,"technique":"FC","dimension":0,"body":"q?","options":[{"label":"A","text":"a"},{"label":"B","text":"b"},{"label":"C","text":"c"},{"label":"D","text":"d"}]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "dimension too high",
			body:       `{"number":1,"technique":"FC","dimension":11,"body":"q?","options":[{"label":"A","text":"a"},{"label":"B","text":"b"},{"label":"C","text":"c"},{"label":"D","text":"d"}]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "wrong option count - 3 options",
			body:       `{"number":1,"technique":"FC","dimension":1,"body":"q?","options":[{"label":"A","text":"a"},{"label":"B","text":"b"},{"label":"C","text":"c"}]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "wrong option count - 5 options",
			body:       `{"number":1,"technique":"FC","dimension":1,"body":"q?","options":[{"label":"A","text":"a"},{"label":"B","text":"b"},{"label":"C","text":"c"},{"label":"D","text":"d"},{"label":"E","text":"e"}]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "invalid technique",
			body:       `{"number":1,"technique":"XX","dimension":1,"body":"q?","options":[{"label":"A","text":"a"},{"label":"B","text":"b"},{"label":"C","text":"c"},{"label":"D","text":"d"}]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "option missing label",
			body:       `{"number":1,"technique":"FC","dimension":1,"body":"q?","options":[{"label":"","text":"a"},{"label":"B","text":"b"},{"label":"C","text":"c"},{"label":"D","text":"d"}]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "option missing text",
			body:       `{"number":1,"technique":"FC","dimension":1,"body":"q?","options":[{"label":"A","text":""},{"label":"B","text":"b"},{"label":"C","text":"c"},{"label":"D","text":"d"}]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "invalid JSON",
			body:       `not json`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_BODY",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h.CreateQuestion(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rr.Code, tt.wantStatus)
			}
			var resp map[string]string
			if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if resp["code"] != tt.wantCode {
				t.Errorf("code = %q, want %q", resp["code"], tt.wantCode)
			}
		})
	}
}

func TestCreateQuestion_InvalidTechniqueValues(t *testing.T) {
	h := &BuilderHandler{}

	invalidTechniques := []string{"", "XX", "fc", "rs", "FORCE", "random"}
	for _, tech := range invalidTechniques {
		t.Run(tech, func(t *testing.T) {
			body := `{"number":1,"technique":"` + tech + `","dimension":1,"body":"q?","options":[{"label":"A","text":"a"},{"label":"B","text":"b"},{"label":"C","text":"c"},{"label":"D","text":"d"}]}`
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h.CreateQuestion(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Errorf("technique %q: status = %d, want 400", tech, rr.Code)
			}
			var resp map[string]string
			json.Unmarshal(rr.Body.Bytes(), &resp)
			if resp["code"] != "VALIDATION_ERROR" {
				t.Errorf("technique %q: code = %q, want VALIDATION_ERROR", tech, resp["code"])
			}
		})
	}
}

func TestCreateEssayQuestion_Validation(t *testing.T) {
	h := &BuilderHandler{}

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{
			name:       "empty body",
			body:       `{"number":1,"body":"","dimension":5}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "dimension too low",
			body:       `{"number":1,"body":"Describe...","dimension":0}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "dimension too high",
			body:       `{"number":1,"body":"Describe...","dimension":11}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "invalid JSON",
			body:       `{bad`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_BODY",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h.CreateEssayQuestion(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rr.Code, tt.wantStatus)
			}
			var resp map[string]string
			json.Unmarshal(rr.Body.Bytes(), &resp)
			if resp["code"] != tt.wantCode {
				t.Errorf("code = %q, want %q", resp["code"], tt.wantCode)
			}
		})
	}
}
