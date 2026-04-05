package state

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestAnswersMapIsolation(t *testing.T) {
	st := &AttemptState{
		Answers: make(map[string]map[string]int),
	}

	st.Answers["q-a"] = map[string]int{"A": 1, "B": 2, "C": 3, "D": 4}
	st.Answers["q-b"] = map[string]int{"A": 4, "B": 3, "C": 2, "D": 1}

	t.Run("modify_q-a_does_not_affect_q-b", func(t *testing.T) {
		st.Answers["q-a"]["A"] = 99
		if st.Answers["q-b"]["A"] != 4 {
			t.Errorf("q-b[A] = %d, want 4 (was mutated by q-a change)", st.Answers["q-b"]["A"])
		}
	})

	t.Run("delete_from_q-a_does_not_affect_q-b", func(t *testing.T) {
		delete(st.Answers["q-a"], "B")
		if _, ok := st.Answers["q-b"]["B"]; !ok {
			t.Error("q-b[B] was deleted when q-a[B] was deleted")
		}
	})
}

func TestEssayAnswersDontOverlapWithSJTAnswers(t *testing.T) {
	st := &AttemptState{
		Answers:      make(map[string]map[string]int),
		EssayAnswers: make(map[string]string),
	}

	// Use same ID in both maps
	sharedID := "shared-uuid"
	st.Answers[sharedID] = map[string]int{"A": 1}
	st.EssayAnswers[sharedID] = "my essay"

	t.Run("sjt_answer_intact", func(t *testing.T) {
		if st.Answers[sharedID]["A"] != 1 {
			t.Errorf("SJT answer = %d, want 1", st.Answers[sharedID]["A"])
		}
	})

	t.Run("essay_answer_intact", func(t *testing.T) {
		if st.EssayAnswers[sharedID] != "my essay" {
			t.Errorf("essay answer = %q, want \"my essay\"", st.EssayAnswers[sharedID])
		}
	})

	t.Run("different_types_no_collision", func(t *testing.T) {
		// Modifying essay does not affect SJT
		st.EssayAnswers[sharedID] = "updated"
		if st.Answers[sharedID]["A"] != 1 {
			t.Error("modifying essay answer corrupted SJT answer")
		}
	})
}

func TestStatusStringValues(t *testing.T) {
	// These values must match what the API backend expects.
	tests := []struct {
		name   string
		status Status
		want   string
	}{
		{"idle", StatusIdle, "idle"},
		{"started", StatusStarted, "started"},
		{"profiling", StatusProfiling, "profiling"},
		{"in_progress", StatusInProgress, "in_progress"},
		{"paused", StatusPaused, "paused"},
		{"completed", StatusCompleted, "completed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.want {
				t.Errorf("Status constant %s = %q, want %q", tt.name, tt.status, tt.want)
			}
		})
	}
}

func TestKeyPrefixFormat(t *testing.T) {
	s := &Store{}

	tests := []struct {
		telegramID int64
		want       string
	}{
		{12345, "attempt:12345"},
		{0, "attempt:0"},
		{9999999999, "attempt:9999999999"},
		{-1, "attempt:-1"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("id_%d", tt.telegramID), func(t *testing.T) {
			got := s.key(tt.telegramID)
			if got != tt.want {
				t.Errorf("key(%d) = %q, want %q", tt.telegramID, got, tt.want)
			}
		})
	}
}

func TestProfileFieldsSurviveJSONRoundTrip(t *testing.T) {
	original := &AttemptState{
		TelegramID:      777,
		Status:          StatusProfiling,
		ProfileStep:     ProfileStepLanguage,
		ProfileSchool:   "NIS Astana",
		ProfileCity:     "Astana",
		ProfileLanguage: "bilingual",
		Token:           "jwt-token-123",
		Locale:          "kk",
		Answers:         make(map[string]map[string]int),
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var restored AttemptState
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"ProfileSchool", restored.ProfileSchool, "NIS Astana"},
		{"ProfileCity", restored.ProfileCity, "Astana"},
		{"ProfileLanguage", restored.ProfileLanguage, "bilingual"},
		{"Token", restored.Token, "jwt-token-123"},
		{"Locale", restored.Locale, "kk"},
		{"Status", string(restored.Status), "profiling"},
		{"ProfileStep", string(restored.ProfileStep), "language"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
			}
		})
	}

	t.Run("TelegramID", func(t *testing.T) {
		if restored.TelegramID != 777 {
			t.Errorf("TelegramID = %d, want 777", restored.TelegramID)
		}
	})
}

func TestTokenPreservedAcrossJSONRoundTrip(t *testing.T) {
	tokens := []string{
		"eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.payload.signature",
		"",
		"short",
		"token-with-special-chars!@#$%",
	}

	for _, token := range tokens {
		t.Run("token_"+token, func(t *testing.T) {
			st := &AttemptState{
				TelegramID: 1,
				Token:      token,
				Answers:    make(map[string]map[string]int),
			}

			data, err := json.Marshal(st)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			var restored AttemptState
			json.Unmarshal(data, &restored)

			if restored.Token != token {
				t.Errorf("token = %q, want %q", restored.Token, token)
			}
		})
	}
}

func TestLargeStateWith100Answers(t *testing.T) {
	st := &AttemptState{
		TelegramID: 42,
		AttemptID:  "attempt-large",
		Status:     StatusInProgress,
		CurrentQ:   100,
		TotalQ:     100,
		Answers:    make(map[string]map[string]int),
		Locale:     "en",
		Token:      "tok",
	}

	for i := 0; i < 100; i++ {
		qID := fmt.Sprintf("q-%03d", i)
		st.Answers[qID] = map[string]int{"A": 1, "B": 2, "C": 3, "D": 4}
	}

	t.Run("100_answers_stored", func(t *testing.T) {
		if len(st.Answers) != 100 {
			t.Fatalf("expected 100 answers, got %d", len(st.Answers))
		}
	})

	t.Run("json_round_trip_preserves_all", func(t *testing.T) {
		data, err := json.Marshal(st)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}

		var restored AttemptState
		if err := json.Unmarshal(data, &restored); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}

		if len(restored.Answers) != 100 {
			t.Fatalf("after round-trip: %d answers, want 100", len(restored.Answers))
		}

		// Spot-check a few
		for _, idx := range []int{0, 49, 99} {
			qID := fmt.Sprintf("q-%03d", idx)
			rankings := restored.Answers[qID]
			if rankings == nil {
				t.Errorf("answer for %s is nil", qID)
				continue
			}
			if rankings["A"] != 1 || rankings["D"] != 4 {
				t.Errorf("%s: A=%d D=%d, want A=1 D=4", qID, rankings["A"], rankings["D"])
			}
		}
	})

	t.Run("each_question_has_4_rankings", func(t *testing.T) {
		for qID, rankings := range st.Answers {
			if len(rankings) != 4 {
				t.Errorf("%s has %d rankings, want 4", qID, len(rankings))
			}
		}
	})
}

func TestEssayFieldsJSONRoundTrip(t *testing.T) {
	st := &AttemptState{
		TelegramID:   1,
		EssayPhase:   true,
		CurrentEssay: 2,
		TotalEssays:  5,
		EssayAnswers: map[string]string{
			"e-1": "First response",
			"e-2": "Second response",
		},
		Answers: make(map[string]map[string]int),
	}

	data, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var restored AttemptState
	json.Unmarshal(data, &restored)

	t.Run("essay_phase_preserved", func(t *testing.T) {
		if !restored.EssayPhase {
			t.Error("EssayPhase = false, want true")
		}
	})

	t.Run("current_essay_preserved", func(t *testing.T) {
		if restored.CurrentEssay != 2 {
			t.Errorf("CurrentEssay = %d, want 2", restored.CurrentEssay)
		}
	})

	t.Run("essay_answers_preserved", func(t *testing.T) {
		if len(restored.EssayAnswers) != 2 {
			t.Fatalf("EssayAnswers length = %d, want 2", len(restored.EssayAnswers))
		}
		if restored.EssayAnswers["e-1"] != "First response" {
			t.Errorf("e-1 = %q, want \"First response\"", restored.EssayAnswers["e-1"])
		}
	})
}

func TestAttemptStateJSONFieldNames(t *testing.T) {
	st := &AttemptState{
		TelegramID: 1,
		AttemptID:  "a",
		CurrentQ:   5,
		TotalQ:     10,
		Status:     StatusInProgress,
		Locale:     "en",
		Token:      "t",
		Answers:    map[string]map[string]int{"q1": {"A": 1}},
	}

	data, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	requiredFields := []string{
		"telegram_id", "attempt_id", "current_q", "total_q",
		"answers", "status", "locale", "updated_at",
	}

	for _, field := range requiredFields {
		t.Run("has_field_"+field, func(t *testing.T) {
			if _, ok := raw[field]; !ok {
				t.Errorf("missing JSON field %q", field)
			}
		})
	}
}
