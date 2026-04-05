package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetQuestions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/questions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("missing or wrong Authorization header")
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"questions": []map[string]interface{}{
				{"id": "q1", "number": 1, "technique": "ranking", "dimension": 1, "body": "Question 1", "options": []map[string]string{{"label": "A", "text": "Option A"}}},
				{"id": "q2", "number": 2, "technique": "ranking", "dimension": 2, "body": "Question 2", "options": []map[string]string{{"label": "B", "text": "Option B"}}},
			},
		})
	}))
	defer srv.Close()

	c := New(srv.URL)
	questions, err := c.GetQuestions("test-token")
	if err != nil {
		t.Fatalf("GetQuestions: %v", err)
	}
	if len(questions) != 2 {
		t.Fatalf("expected 2 questions, got %d", len(questions))
	}
	if questions[0].ID != "q1" {
		t.Errorf("first question ID = %q, want %q", questions[0].ID, "q1")
	}
	if questions[1].Body != "Question 2" {
		t.Errorf("second question Body = %q, want %q", questions[1].Body, "Question 2")
	}
}

func TestCreateAttempt(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		json.NewEncoder(w).Encode(map[string]string{"id": "attempt-123"})
	}))
	defer srv.Close()

	c := New(srv.URL)
	attempt, err := c.CreateAttempt("token", "en")
	if err != nil {
		t.Fatalf("CreateAttempt: %v", err)
	}
	if attempt.ID != "attempt-123" {
		t.Errorf("attempt ID = %q, want %q", attempt.ID, "attempt-123")
	}
}

func TestRegisterTelegramUser(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"tokens": map[string]string{
				"access_token": "jwt-abc-123",
			},
		})
	}))
	defer srv.Close()

	c := New(srv.URL)
	token, err := c.RegisterTelegramUser(99999, "Test User", "en")
	if err != nil {
		t.Fatalf("RegisterTelegramUser: %v", err)
	}
	if token != "jwt-abc-123" {
		t.Errorf("token = %q, want %q", token, "jwt-abc-123")
	}
}

func TestSubmitAnswers(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantErr    bool
	}{
		{"success", http.StatusOK, false},
		{"bad request", http.StatusBadRequest, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			}))
			defer srv.Close()

			c := New(srv.URL)
			err := c.SubmitAnswers("token", "attempt-1", []map[string]interface{}{
				{"question_id": "q1", "rankings": map[string]int{"A": 1}},
			})
			if (err != nil) != tt.wantErr {
				t.Errorf("SubmitAnswers error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCompleteAttempt(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantErr    bool
	}{
		{"success", http.StatusOK, false},
		{"server error", http.StatusInternalServerError, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			}))
			defer srv.Close()

			c := New(srv.URL)
			err := c.CompleteAttempt("token", "attempt-1")
			if (err != nil) != tt.wantErr {
				t.Errorf("CompleteAttempt error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSubmitProfile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/api/v1/profile" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(srv.URL)
	err := c.SubmitProfile("token", "School #1", "Almaty", "bilingual")
	if err != nil {
		t.Fatalf("SubmitProfile: %v", err)
	}
}

func TestGetEssayQuestions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]interface{}{
			{"id": "e1", "number": 1, "body": "Describe a challenge you faced."},
			{"id": "e2", "number": 2, "body": "What motivates you?"},
		})
	}))
	defer srv.Close()

	c := New(srv.URL)
	essays, err := c.GetEssayQuestions("token")
	if err != nil {
		t.Fatalf("GetEssayQuestions: %v", err)
	}
	if len(essays) != 2 {
		t.Fatalf("expected 2 essay questions, got %d", len(essays))
	}
	if essays[0].ID != "e1" {
		t.Errorf("first essay ID = %q, want %q", essays[0].ID, "e1")
	}
	if essays[1].Body != "What motivates you?" {
		t.Errorf("second essay Body = %q, want %q", essays[1].Body, "What motivates you?")
	}
}

func TestSubmitEssays(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(srv.URL)
	err := c.SubmitEssays("token", "attempt-1", []map[string]string{
		{"essay_question_id": "e1", "response": "My answer"},
	})
	if err != nil {
		t.Fatalf("SubmitEssays: %v", err)
	}
}

func TestGetAnalysis(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		score := 85
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":            "completed",
			"dimension_scores":  map[string]int{"leadership": 90, "teamwork": 80},
			"consistency_score": score,
		})
	}))
	defer srv.Close()

	c := New(srv.URL)
	analysis, err := c.GetAnalysis("token", "attempt-1")
	if err != nil {
		t.Fatalf("GetAnalysis: %v", err)
	}
	if analysis.Status != "completed" {
		t.Errorf("status = %q, want %q", analysis.Status, "completed")
	}
	if analysis.ConsistencyScore == nil {
		t.Fatal("consistency_score is nil, expected non-nil")
	}
	if *analysis.ConsistencyScore != 85 {
		t.Errorf("consistency_score = %d, want 85", *analysis.ConsistencyScore)
	}
}
