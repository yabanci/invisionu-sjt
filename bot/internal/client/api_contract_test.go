package client

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// capturedRequest stores the raw request details from an HTTP call.
type capturedRequest struct {
	Method string
	Path   string
	Header http.Header
	Body   json.RawMessage
}

// captureServer returns an httptest.Server that records every request and
// responds with the given status and JSON body.
func captureServer(t *testing.T, status int, responseBody interface{}) (*httptest.Server, *[]capturedRequest) {
	t.Helper()
	var mu sync.Mutex
	var captured []capturedRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		captured = append(captured, capturedRequest{
			Method: r.Method,
			Path:   r.URL.Path,
			Header: r.Header.Clone(),
			Body:   json.RawMessage(raw),
		})
		mu.Unlock()
		w.WriteHeader(status)
		if responseBody != nil {
			json.NewEncoder(w).Encode(responseBody)
		}
	}))
	return srv, &captured
}

func TestRegisterTelegramUserRequestShape(t *testing.T) {
	srv, captured := captureServer(t, 200, map[string]interface{}{
		"tokens": map[string]string{"access_token": "tok"},
	})
	defer srv.Close()

	c := New(srv.URL)
	_, _ = c.RegisterTelegramUser(987654321, "Arsen Oz", "kk")

	if len(*captured) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*captured))
	}
	req := (*captured)[0]

	var body map[string]interface{}
	if err := json.Unmarshal(req.Body, &body); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}

	tests := []struct {
		field string
		want  interface{}
	}{
		{"telegram_id", float64(987654321)},
		{"name", "Arsen Oz"},
		{"locale", "kk"},
	}
	for _, tt := range tests {
		t.Run("field_"+tt.field, func(t *testing.T) {
			got, ok := body[tt.field]
			if !ok {
				t.Fatalf("missing field %q in request body; got keys: %v", tt.field, keys(body))
			}
			if got != tt.want {
				t.Errorf("%s = %v (%T), want %v (%T)", tt.field, got, got, tt.want, tt.want)
			}
		})
	}

	// Verify no extra fields
	if len(body) != 3 {
		t.Errorf("expected 3 fields, got %d: %v", len(body), keys(body))
	}
}

func TestCreateAttemptRequestShape(t *testing.T) {
	srv, captured := captureServer(t, 200, map[string]string{"id": "att-1"})
	defer srv.Close()

	c := New(srv.URL)
	_, _ = c.CreateAttempt("my-token", "ru")

	req := (*captured)[0]
	var body map[string]interface{}
	json.Unmarshal(req.Body, &body)

	t.Run("channel_is_telegram", func(t *testing.T) {
		if body["channel"] != "telegram" {
			t.Errorf("channel = %v, want \"telegram\"", body["channel"])
		}
	})

	t.Run("locale_passed", func(t *testing.T) {
		if body["locale"] != "ru" {
			t.Errorf("locale = %v, want \"ru\"", body["locale"])
		}
	})

	t.Run("only_two_fields", func(t *testing.T) {
		if len(body) != 2 {
			t.Errorf("expected 2 fields, got %d: %v", len(body), keys(body))
		}
	})
}

func TestSubmitAnswersRequestShape(t *testing.T) {
	srv, captured := captureServer(t, 200, nil)
	defer srv.Close()

	c := New(srv.URL)
	answers := []map[string]interface{}{
		{"question_id": "q-abc", "rankings": map[string]int{"A": 1, "B": 2, "C": 3, "D": 4}},
	}
	_ = c.SubmitAnswers("tok", "att-1", answers)

	req := (*captured)[0]
	var body map[string]json.RawMessage
	json.Unmarshal(req.Body, &body)

	t.Run("has_answers_key", func(t *testing.T) {
		if _, ok := body["answers"]; !ok {
			t.Fatal("missing 'answers' key in request body")
		}
	})

	var answerList []map[string]interface{}
	json.Unmarshal(body["answers"], &answerList)

	t.Run("answer_has_question_id", func(t *testing.T) {
		if answerList[0]["question_id"] != "q-abc" {
			t.Errorf("question_id = %v, want q-abc", answerList[0]["question_id"])
		}
	})

	t.Run("rankings_is_map_string_int", func(t *testing.T) {
		rankings, ok := answerList[0]["rankings"].(map[string]interface{})
		if !ok {
			t.Fatalf("rankings is %T, want map", answerList[0]["rankings"])
		}
		if rankings["A"] != float64(1) {
			t.Errorf("rankings[A] = %v, want 1", rankings["A"])
		}
		if rankings["D"] != float64(4) {
			t.Errorf("rankings[D] = %v, want 4", rankings["D"])
		}
	})

	t.Run("attempt_id_in_path", func(t *testing.T) {
		if req.Path != "/api/v1/attempts/att-1/answers" {
			t.Errorf("path = %q, want /api/v1/attempts/att-1/answers", req.Path)
		}
	})
}

func TestSubmitProfileRequestShape(t *testing.T) {
	srv, captured := captureServer(t, 200, nil)
	defer srv.Close()

	c := New(srv.URL)
	_ = c.SubmitProfile("tok", "NIS Almaty", "Almaty", "bilingual")

	req := (*captured)[0]
	var body map[string]interface{}
	json.Unmarshal(req.Body, &body)

	tests := []struct {
		field string
		want  string
	}{
		{"school_name", "NIS Almaty"},
		{"city", "Almaty"},
		{"home_language", "bilingual"},
	}
	for _, tt := range tests {
		t.Run("field_"+tt.field, func(t *testing.T) {
			got, ok := body[tt.field]
			if !ok {
				t.Fatalf("missing field %q; got keys: %v", tt.field, keys(body))
			}
			if got != tt.want {
				t.Errorf("%s = %v, want %q", tt.field, got, tt.want)
			}
		})
	}

	t.Run("snake_case_fields_only", func(t *testing.T) {
		for k := range body {
			switch k {
			case "school_name", "city", "home_language":
			default:
				t.Errorf("unexpected field %q in request body", k)
			}
		}
	})
}

func TestSubmitEssaysRequestShape(t *testing.T) {
	srv, captured := captureServer(t, 200, nil)
	defer srv.Close()

	c := New(srv.URL)
	essayAnswers := []map[string]string{
		{"essay_question_id": "e-1", "response": "My essay text"},
	}
	_ = c.SubmitEssays("tok", "att-1", essayAnswers)

	req := (*captured)[0]
	var body map[string]json.RawMessage
	json.Unmarshal(req.Body, &body)

	t.Run("has_answers_wrapper", func(t *testing.T) {
		if _, ok := body["answers"]; !ok {
			t.Fatal("missing 'answers' key in request body")
		}
	})

	var answers []map[string]string
	json.Unmarshal(body["answers"], &answers)

	t.Run("essay_question_id_field", func(t *testing.T) {
		if answers[0]["essay_question_id"] != "e-1" {
			t.Errorf("essay_question_id = %q, want e-1", answers[0]["essay_question_id"])
		}
	})

	t.Run("response_field", func(t *testing.T) {
		if answers[0]["response"] != "My essay text" {
			t.Errorf("response = %q, want \"My essay text\"", answers[0]["response"])
		}
	})

	t.Run("path_includes_attempt_id", func(t *testing.T) {
		if req.Path != "/api/v1/attempts/att-1/essays" {
			t.Errorf("path = %q, want /api/v1/attempts/att-1/essays", req.Path)
		}
	})
}

func TestAuthHeaderOnAuthenticatedRequests(t *testing.T) {
	srv, captured := captureServer(t, 200, map[string]interface{}{
		"questions": []interface{}{},
	})
	defer srv.Close()

	c := New(srv.URL)

	calls := []struct {
		name string
		fn   func()
	}{
		{"GetQuestions", func() { c.GetQuestions("secret-jwt") }},
		{"CreateAttempt", func() { c.CreateAttempt("secret-jwt", "en") }},
		{"SubmitAnswers", func() { c.SubmitAnswers("secret-jwt", "a1", nil) }},
		{"CompleteAttempt", func() { c.CompleteAttempt("secret-jwt", "a1") }},
		{"SubmitProfile", func() { c.SubmitProfile("secret-jwt", "s", "c", "l") }},
		{"GetEssayQuestions", func() { c.GetEssayQuestions("secret-jwt") }},
		{"SubmitEssays", func() { c.SubmitEssays("secret-jwt", "a1", nil) }},
		{"GetAnalysis", func() { c.GetAnalysis("secret-jwt", "a1") }},
	}

	for _, call := range calls {
		*captured = nil
		t.Run(call.name, func(t *testing.T) {
			call.fn()
			if len(*captured) == 0 {
				t.Fatal("no request captured")
			}
			auth := (*captured)[0].Header.Get("Authorization")
			if auth != "Bearer secret-jwt" {
				t.Errorf("Authorization = %q, want \"Bearer secret-jwt\"", auth)
			}
		})
	}
}

func TestRegisterTelegramUserNoAuthHeader(t *testing.T) {
	srv, captured := captureServer(t, 200, map[string]interface{}{
		"tokens": map[string]string{"access_token": "t"},
	})
	defer srv.Close()

	c := New(srv.URL)
	c.RegisterTelegramUser(1, "Name", "en")

	auth := (*captured)[0].Header.Get("Authorization")
	if auth != "" {
		t.Errorf("RegisterTelegramUser should not send Authorization header, got %q", auth)
	}
}

func TestGetQuestionsResponseParsing(t *testing.T) {
	tests := []struct {
		name     string
		response interface{}
		wantLen  int
	}{
		{
			"wrapped_in_questions_key",
			map[string]interface{}{
				"questions": []map[string]interface{}{
					{"id": "q1", "number": 1, "body": "B", "technique": "t", "dimension": 1},
				},
			},
			1,
		},
		{
			"empty_questions_array",
			map[string]interface{}{"questions": []interface{}{}},
			0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := captureServer(t, 200, tt.response)
			defer srv.Close()

			c := New(srv.URL)
			qs, err := c.GetQuestions("tok")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(qs) != tt.wantLen {
				t.Errorf("got %d questions, want %d", len(qs), tt.wantLen)
			}
		})
	}
}

func TestRegisterTelegramUserResponseParsing(t *testing.T) {
	tests := []struct {
		name      string
		response  interface{}
		wantToken string
		wantErr   bool
	}{
		{
			"nested_tokens_access_token",
			map[string]interface{}{
				"tokens": map[string]string{"access_token": "deep-token"},
			},
			"deep-token",
			false,
		},
		{
			"missing_tokens_key_returns_empty",
			map[string]interface{}{"user_id": "123"},
			"",
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := captureServer(t, 200, tt.response)
			defer srv.Close()

			c := New(srv.URL)
			token, err := c.RegisterTelegramUser(1, "N", "en")
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr = %v", err, tt.wantErr)
			}
			if token != tt.wantToken {
				t.Errorf("token = %q, want %q", token, tt.wantToken)
			}
		})
	}
}

func TestErrorStatusHandling(t *testing.T) {
	statuses := []int{400, 401, 403, 404, 500, 502, 503}

	for _, status := range statuses {
		t.Run("SubmitAnswers_"+http.StatusText(status), func(t *testing.T) {
			srv, _ := captureServer(t, status, nil)
			defer srv.Close()

			c := New(srv.URL)
			err := c.SubmitAnswers("t", "a", nil)
			if err == nil {
				t.Errorf("expected error for status %d, got nil", status)
			}
		})

		t.Run("SubmitProfile_"+http.StatusText(status), func(t *testing.T) {
			srv, _ := captureServer(t, status, nil)
			defer srv.Close()

			c := New(srv.URL)
			err := c.SubmitProfile("t", "s", "c", "l")
			if err == nil {
				t.Errorf("expected error for status %d, got nil", status)
			}
		})

		t.Run("CompleteAttempt_"+http.StatusText(status), func(t *testing.T) {
			srv, _ := captureServer(t, status, nil)
			defer srv.Close()

			c := New(srv.URL)
			err := c.CompleteAttempt("t", "a")
			if err == nil {
				t.Errorf("expected error for status %d, got nil", status)
			}
		})

		t.Run("SubmitEssays_"+http.StatusText(status), func(t *testing.T) {
			srv, _ := captureServer(t, status, nil)
			defer srv.Close()

			c := New(srv.URL)
			err := c.SubmitEssays("t", "a", nil)
			if err == nil {
				t.Errorf("expected error for status %d, got nil", status)
			}
		})
	}
}

func TestGetAnalysisResponseParsing(t *testing.T) {
	t.Run("parses_all_fields", func(t *testing.T) {
		score := 92
		srv, _ := captureServer(t, 200, map[string]interface{}{
			"status":            "pending",
			"dimension_scores":  map[string]int{"d1": 80, "d2": 70},
			"consistency_score": score,
		})
		defer srv.Close()

		c := New(srv.URL)
		a, err := c.GetAnalysis("t", "a")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if a.Status != "pending" {
			t.Errorf("status = %q, want pending", a.Status)
		}
		if a.ConsistencyScore == nil || *a.ConsistencyScore != 92 {
			t.Errorf("consistency_score = %v, want 92", a.ConsistencyScore)
		}
		if a.DimensionScores == nil {
			t.Error("dimension_scores is nil")
		}
		var dims map[string]int
		json.Unmarshal(a.DimensionScores, &dims)
		if dims["d1"] != 80 {
			t.Errorf("dimension_scores[d1] = %d, want 80", dims["d1"])
		}
	})

	t.Run("nil_consistency_score", func(t *testing.T) {
		srv, _ := captureServer(t, 200, map[string]interface{}{
			"status":           "in_progress",
			"dimension_scores": nil,
		})
		defer srv.Close()

		c := New(srv.URL)
		a, err := c.GetAnalysis("t", "a")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if a.ConsistencyScore != nil {
			t.Errorf("expected nil consistency_score, got %d", *a.ConsistencyScore)
		}
	})
}

func keys(m map[string]interface{}) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}
