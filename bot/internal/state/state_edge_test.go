package state

import "testing"

func TestEssayPhaseTransition(t *testing.T) {
	st := &AttemptState{
		TelegramID: 1,
		Status:     StatusInProgress,
	}

	if st.EssayPhase {
		t.Error("EssayPhase should default to false")
	}

	st.EssayPhase = true
	if !st.EssayPhase {
		t.Error("EssayPhase should be true after setting")
	}
}

func TestEssayAnswersStorage(t *testing.T) {
	st := &AttemptState{
		EssayAnswers: make(map[string]string),
	}

	st.EssayAnswers["essay-1"] = "First answer"
	st.EssayAnswers["essay-2"] = "Second answer"

	tests := []struct {
		id   string
		want string
	}{
		{"essay-1", "First answer"},
		{"essay-2", "Second answer"},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			got := st.EssayAnswers[tt.id]
			if got != tt.want {
				t.Errorf("EssayAnswers[%q] = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}

func TestProfileStepTransitions(t *testing.T) {
	transitions := []struct {
		name string
		from ProfileStep
		to   ProfileStep
	}{
		{"school to city", ProfileStepSchool, ProfileStepCity},
		{"city to language", ProfileStepCity, ProfileStepLanguage},
	}

	for _, tt := range transitions {
		t.Run(tt.name, func(t *testing.T) {
			st := &AttemptState{ProfileStep: tt.from}
			st.ProfileStep = tt.to
			if st.ProfileStep != tt.to {
				t.Errorf("ProfileStep = %q, want %q", st.ProfileStep, tt.to)
			}
		})
	}
}

func TestMultipleQuestionAnswersNoInterference(t *testing.T) {
	st := &AttemptState{
		Answers: make(map[string]map[string]int),
	}

	st.Answers["q1"] = map[string]int{"A": 1, "B": 2, "C": 3, "D": 4}
	st.Answers["q2"] = map[string]int{"A": 4, "B": 3, "C": 2, "D": 1}

	tests := []struct {
		qID    string
		option string
		want   int
	}{
		{"q1", "A", 1},
		{"q1", "D", 4},
		{"q2", "A", 4},
		{"q2", "D", 1},
	}

	for _, tt := range tests {
		t.Run(tt.qID+"/"+tt.option, func(t *testing.T) {
			got := st.Answers[tt.qID][tt.option]
			if got != tt.want {
				t.Errorf("Answers[%q][%q] = %d, want %d", tt.qID, tt.option, got, tt.want)
			}
		})
	}
}

func TestCompletedStatusIsSettable(t *testing.T) {
	st := &AttemptState{Status: StatusInProgress}
	st.Status = StatusCompleted
	if st.Status != StatusCompleted {
		t.Errorf("Status = %q, want %q", st.Status, StatusCompleted)
	}

	// The struct allows setting back (no enforcement at field level)
	st.Status = StatusInProgress
	if st.Status != StatusInProgress {
		t.Errorf("Status = %q, want %q (no enforcement)", st.Status, StatusInProgress)
	}
}
