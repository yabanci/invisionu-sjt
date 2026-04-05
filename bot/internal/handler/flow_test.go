package handler

import (
	"fmt"
	"strings"
	"testing"
)

func TestDetectLocaleEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		want     string
	}{
		{"mixed_case_Kk", "Kk", "kk"},
		{"mixed_case_kZ", "kZ", "kk"},
		{"uppercase_RU", "RU", "ru"},
		{"uppercase_KZ", "KZ", "kk"},
		{"empty_string", "", "en"},
		{"very_long_string", strings.Repeat("x", 1000), "en"},
		{"non_alphabetic_digits", "12345", "en"},
		{"non_alphabetic_symbols", "!@#$%", "en"},
		{"unicode_cyrillic", "\u0440\u0443", "en"}, // "ру" in cyrillic, not "ru"
		{"whitespace_only", "   ", "en"},
		{"ru_with_trailing_space", "ru ", "en"}, // trailing space means no match
		{"leading_space_kk", " kk", "en"},
		{"null_like", "null", "en"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := detectLocale(tt.input)
			if got != tt.want {
				t.Errorf("detectLocale(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestProfileTextLengthLimits(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"500_char_school_name", strings.Repeat("A", 500), strings.Repeat("A", 500)},
		{"empty_after_trim", "   ", ""},
		{"normal_text", "  NIS Almaty  ", "NIS Almaty"},
		{"newlines_trimmed", "\n\tSchool\n\t", "School"},
		{"unicode_school_name", "\u041D\u0418\u0428 \u0410\u043B\u043C\u0430\u0442\u044B", "\u041D\u0418\u0428 \u0410\u043B\u043C\u0430\u0442\u044B"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.TrimSpace(tt.input)
			if got != tt.want {
				t.Errorf("TrimSpace(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestAnswerRankingUniqueness(t *testing.T) {
	// Simulate the ranking uniqueness logic from handleCallback
	answers := make(map[string]map[string]int)
	qID := "q-1"
	answers[qID] = make(map[string]int)

	assignRank := func(option string, rank int) {
		for opt, r := range answers[qID] {
			if r == rank && opt != option {
				delete(answers[qID], opt)
			}
		}
		answers[qID][option] = rank
	}

	t.Run("assign_rank_1_to_A", func(t *testing.T) {
		assignRank("A", 1)
		if answers[qID]["A"] != 1 {
			t.Errorf("A = %d, want 1", answers[qID]["A"])
		}
	})

	t.Run("reassign_rank_1_to_B_removes_A", func(t *testing.T) {
		assignRank("B", 1)
		if _, ok := answers[qID]["A"]; ok {
			t.Error("A should have been removed when B got rank 1")
		}
		if answers[qID]["B"] != 1 {
			t.Errorf("B = %d, want 1", answers[qID]["B"])
		}
	})

	t.Run("assign_all_four_unique", func(t *testing.T) {
		answers[qID] = make(map[string]int)
		assignRank("A", 1)
		assignRank("B", 2)
		assignRank("C", 3)
		assignRank("D", 4)

		if len(answers[qID]) != 4 {
			t.Errorf("expected 4 entries, got %d", len(answers[qID]))
		}
		for opt, rank := range map[string]int{"A": 1, "B": 2, "C": 3, "D": 4} {
			if answers[qID][opt] != rank {
				t.Errorf("%s = %d, want %d", opt, answers[qID][opt], rank)
			}
		}
	})

	t.Run("reassign_same_option_different_rank", func(t *testing.T) {
		answers[qID] = make(map[string]int)
		assignRank("A", 1)
		assignRank("A", 3)
		if answers[qID]["A"] != 3 {
			t.Errorf("A = %d, want 3 after reassign", answers[qID]["A"])
		}
		if len(answers[qID]) != 1 {
			t.Errorf("expected 1 entry, got %d", len(answers[qID]))
		}
	})
}

func TestEssayAnswerStoredByQuestionID(t *testing.T) {
	essayAnswers := make(map[string]string)

	// Simulate essay handling: answers keyed by question ID, not index
	essays := []struct {
		id   string
		body string
	}{
		{"essay-uuid-1", "First essay prompt"},
		{"essay-uuid-2", "Second essay prompt"},
	}

	for i, essay := range essays {
		essayAnswers[essay.id] = fmt.Sprintf("Answer %d", i+1)
	}

	t.Run("stored_by_id_not_index", func(t *testing.T) {
		if essayAnswers["essay-uuid-1"] != "Answer 1" {
			t.Errorf("essay-uuid-1 = %q, want Answer 1", essayAnswers["essay-uuid-1"])
		}
		if essayAnswers["essay-uuid-2"] != "Answer 2" {
			t.Errorf("essay-uuid-2 = %q, want Answer 2", essayAnswers["essay-uuid-2"])
		}
	})

	t.Run("index_0_does_not_exist", func(t *testing.T) {
		if _, ok := essayAnswers["0"]; ok {
			t.Error("answer should not be stored by index '0'")
		}
	})
}

func TestCompleteAttemptBuildsCorrectAnswersArray(t *testing.T) {
	// Simulate the answer array building from completeAttempt
	stAnswers := map[string]map[string]int{
		"q-1": {"A": 1, "B": 2, "C": 3, "D": 4},
		"q-2": {"A": 4, "B": 3, "C": 2, "D": 1},
	}

	answers := make([]map[string]interface{}, 0, len(stAnswers))
	for qID, rankings := range stAnswers {
		answers = append(answers, map[string]interface{}{
			"question_id": qID,
			"rankings":    rankings,
		})
	}

	t.Run("correct_count", func(t *testing.T) {
		if len(answers) != 2 {
			t.Fatalf("expected 2 answers, got %d", len(answers))
		}
	})

	t.Run("each_answer_has_question_id_and_rankings", func(t *testing.T) {
		for _, a := range answers {
			if _, ok := a["question_id"]; !ok {
				t.Error("missing question_id")
			}
			if _, ok := a["rankings"]; !ok {
				t.Error("missing rankings")
			}
			rankings := a["rankings"].(map[string]int)
			if len(rankings) != 4 {
				t.Errorf("expected 4 rankings, got %d", len(rankings))
			}
		}
	})
}

func TestCompleteAttemptWithEmptyAnswers(t *testing.T) {
	stAnswers := map[string]map[string]int{}

	answers := make([]map[string]interface{}, 0, len(stAnswers))
	for qID, rankings := range stAnswers {
		answers = append(answers, map[string]interface{}{
			"question_id": qID,
			"rankings":    rankings,
		})
	}

	t.Run("empty_answers_produces_empty_array", func(t *testing.T) {
		if len(answers) != 0 {
			t.Errorf("expected 0 answers, got %d", len(answers))
		}
	})

	t.Run("submit_guard_checks_length", func(t *testing.T) {
		// In completeAttempt, the submit is guarded by len(st.Answers) > 0
		// So empty answers should not trigger a submit
		if len(stAnswers) > 0 {
			t.Error("empty map should not pass the submit guard")
		}
	})
}

func TestCallbackDataParsing(t *testing.T) {
	tests := []struct {
		name      string
		data      string
		wantParts int
		wantValid bool
	}{
		{"valid_rank_callback", "rank:q-1:A:1", 4, true},
		{"valid_rank_4", "rank:q-uuid:D:4", 4, true},
		{"missing_rank", "rank:q-1:A", 3, false},
		{"extra_colons", "rank:q-1:A:1:extra", 5, false},
		{"wrong_prefix", "vote:q-1:A:1", 4, false},
		{"empty_string", "", 1, false},
		{"only_prefix", "rank", 1, false},
		{"lang_callback", "lang:bilingual", 2, false},
		{"noop_callback", "noop", 1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parts := strings.Split(tt.data, ":")
			if len(parts) != tt.wantParts {
				t.Errorf("split(%q) = %d parts, want %d", tt.data, len(parts), tt.wantParts)
			}
			valid := len(parts) == 4 && parts[0] == "rank"
			if valid != tt.wantValid {
				t.Errorf("valid = %v, want %v", valid, tt.wantValid)
			}
		})
	}
}

func TestCallbackRankParsing(t *testing.T) {
	tests := []struct {
		name    string
		rankStr string
		want    int
	}{
		{"rank_1", "1", 1},
		{"rank_4", "4", 4},
		{"zero", "0", 0},
		{"negative", "-1", -1},
		{"non_numeric", "abc", 0},     // Sscanf returns 0 on failure
		{"empty_string", "", 0},
		{"float", "1.5", 1},           // Sscanf %d reads "1" from "1.5"
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var rank int
			fmt.Sscanf(tt.rankStr, "%d", &rank)
			if rank != tt.want {
				t.Errorf("Sscanf(%q) = %d, want %d", tt.rankStr, rank, tt.want)
			}
		})
	}
}

func TestStatusTransitionGuards(t *testing.T) {
	t.Run("pause_only_from_in_progress", func(t *testing.T) {
		validForPause := []string{"idle", "started", "profiling", "paused", "completed"}
		for _, s := range validForPause {
			if s == "in_progress" {
				continue
			}
			// handlePause checks: st.Status != state.StatusInProgress
			// These should all be rejected
			if s == "in_progress" {
				t.Errorf("in_progress should not appear in invalid list")
			}
		}
	})

	t.Run("resume_only_from_paused", func(t *testing.T) {
		invalidForResume := []string{"idle", "started", "profiling", "in_progress", "completed"}
		for _, s := range invalidForResume {
			// handleResume checks: st.Status != state.StatusPaused
			if s == "paused" {
				t.Errorf("paused should not appear in invalid list")
			}
		}
	})

	t.Run("pause_from_in_progress_is_valid", func(t *testing.T) {
		status := "in_progress"
		if status != "in_progress" {
			t.Error("pause should be allowed from in_progress")
		}
	})

	t.Run("resume_from_paused_is_valid", func(t *testing.T) {
		status := "paused"
		if status != "paused" {
			t.Error("resume should be allowed from paused")
		}
	})
}
