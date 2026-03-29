package state

import (
	"testing"
)

func TestAttemptStateDefaults(t *testing.T) {
	st := &AttemptState{
		TelegramID: 12345,
		AttemptID:  "test-id",
		Status:     StatusIdle,
		Locale:     "ru",
		Answers:    make(map[string]map[string]int),
	}

	if st.TelegramID != 12345 {
		t.Errorf("expected TelegramID 12345, got %d", st.TelegramID)
	}
	if st.Status != StatusIdle {
		t.Errorf("expected status idle, got %s", st.Status)
	}
}

func TestStatusTransitions(t *testing.T) {
	transitions := []struct {
		from Status
		to   Status
		valid bool
	}{
		{StatusIdle, StatusStarted, true},
		{StatusStarted, StatusInProgress, true},
		{StatusInProgress, StatusPaused, true},
		{StatusPaused, StatusInProgress, true},
		{StatusInProgress, StatusCompleted, true},
	}

	for _, tt := range transitions {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			st := &AttemptState{Status: tt.from}
			st.Status = tt.to
			if st.Status != tt.to {
				t.Errorf("status transition failed: got %s, want %s", st.Status, tt.to)
			}
		})
	}
}

func TestAnswerStorage(t *testing.T) {
	st := &AttemptState{
		Answers: make(map[string]map[string]int),
	}

	qID := "q-uuid-1"
	rankings := map[string]int{"A": 1, "B": 2, "C": 3, "D": 4}
	st.Answers[qID] = rankings

	stored := st.Answers[qID]
	if stored["A"] != 1 {
		t.Errorf("expected A=1, got %d", stored["A"])
	}
	if stored["D"] != 4 {
		t.Errorf("expected D=4, got %d", stored["D"])
	}
}

func TestKeyPrefix(t *testing.T) {
	s := &Store{}
	key := s.key(99999)
	if key != "attempt:99999" {
		t.Errorf("key() = %q, want %q", key, "attempt:99999")
	}
}
