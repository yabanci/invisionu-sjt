package handler

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

func TestContainsAny(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		keywords []string
		want     bool
	}{
		{"exact match", "team", []string{"team"}, true},
		{"substring match", "teamwork is great", []string{"team"}, true},
		{"case insensitive", "TEAM effort", []string{"team"}, true},
		{"no match", "individual effort", []string{"team", "group"}, false},
		{"empty text", "", []string{"team"}, false},
		{"empty keywords", "team", []string{}, false},
		{"multiple keywords first matches", "collaborate together", []string{"together", "collaborate"}, true},
		{"mixed case keyword in text", "Let's Collaborate", []string{"collaborate"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsAny(tt.text, tt.keywords...)
			if got != tt.want {
				t.Errorf("containsAny(%q, %v) = %v, want %v", tt.text, tt.keywords, got, tt.want)
			}
		})
	}
}

func TestComputeBehavioralProfile_EmptyAnswers(t *testing.T) {
	tags, patterns := computeBehavioralProfile(nil, nil)

	if tags != nil {
		t.Errorf("expected nil tags for empty answers, got %v", tags)
	}
	for k, v := range patterns {
		if v != 0 {
			t.Errorf("pattern %q = %f, want 0 for empty answers", k, v)
		}
	}
}

func TestComputeBehavioralProfile_AllPatterns(t *testing.T) {
	qID := uuid.New()
	questions := map[uuid.UUID]*model.Question{
		qID: {
			ID: qID,
			Options: json.RawMessage(`[
				{"label":"A","text":"Work together as a team to collaborate"},
				{"label":"B","text":"Immediately act and take charge"},
				{"label":"C","text":"Think and analyze the situation carefully"},
				{"label":"D","text":"Plan and organize a systematic process"}
			]`),
		},
	}

	answers := []*model.Answer{
		{
			QuestionID: qID,
			Rankings:   json.RawMessage(`{"A":1,"B":2,"C":3,"D":4}`),
		},
	}

	tags, patterns := computeBehavioralProfile(answers, questions)

	// "collaborative" should be strongest since "team"+"together"+"collaborate" ranked #1
	if patterns["collaborative"] <= 0 {
		t.Error("collaborative pattern should be positive")
	}
	if patterns["action_oriented"] <= 0 {
		t.Error("action_oriented pattern should be positive")
	}

	// Tags should be sorted by strength (descending)
	for i := 1; i < len(tags); i++ {
		if tags[i].Strength > tags[i-1].Strength {
			t.Errorf("tags not sorted by strength: [%d]=%f > [%d]=%f",
				i, tags[i].Strength, i-1, tags[i-1].Strength)
		}
	}
}

func TestComputeBehavioralProfile_UnknownQuestionSkipped(t *testing.T) {
	unknownQID := uuid.New()
	answers := []*model.Answer{
		{
			QuestionID: unknownQID,
			Rankings:   json.RawMessage(`{"A":1}`),
		},
	}

	tags, _ := computeBehavioralProfile(answers, map[uuid.UUID]*model.Question{})

	// With no matching question, patterns stay zero; no tags generated above threshold
	if len(tags) > 0 {
		t.Errorf("expected no tags for unmatched questions, got %d", len(tags))
	}
}

func TestComputeBehavioralProfile_MaxThreeTags(t *testing.T) {
	qID := uuid.New()
	questions := map[uuid.UUID]*model.Question{
		qID: {
			ID: qID,
			Options: json.RawMessage(`[
				{"label":"A","text":"Work together as a team to collaborate and discuss compromise"},
				{"label":"B","text":"Immediately act, take charge, experiment with new risk challenge"},
				{"label":"C","text":"Think, analyze, reflect, understand, plan, organize, structure, systematic process"},
				{"label":"D","text":"nothing relevant here at all"}
			]`),
		},
	}

	answers := []*model.Answer{
		{QuestionID: qID, Rankings: json.RawMessage(`{"A":1,"B":1,"C":1,"D":4}`)},
	}

	tags, _ := computeBehavioralProfile(answers, questions)
	if len(tags) > 3 {
		t.Errorf("expected at most 3 tags, got %d", len(tags))
	}
}

func TestComputeBehavioralProfile_InvalidJSON(t *testing.T) {
	qID := uuid.New()
	questions := map[uuid.UUID]*model.Question{
		qID: {
			ID:      qID,
			Options: json.RawMessage(`[{"label":"A","text":"team"}]`),
		},
	}

	answers := []*model.Answer{
		{QuestionID: qID, Rankings: json.RawMessage(`not valid json`)},
	}

	// Should not panic
	tags, _ := computeBehavioralProfile(answers, questions)
	if len(tags) > 0 {
		t.Error("expected no tags for invalid rankings JSON")
	}
}
