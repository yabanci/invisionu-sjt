package worker

import (
	"encoding/json"
	"testing"

	"invisionu-sjt/api/internal/model"
)

func TestCompactAnswerSerialization(t *testing.T) {
	tests := []struct {
		name   string
		answer model.CompactAnswer
	}{
		{
			name: "full answer",
			answer: model.CompactAnswer{
				N: 1,
				T: "FC",
				D: 3,
				R: map[string]int{"A": 1, "B": 2, "C": 3, "D": 4},
			},
		},
		{
			name: "empty rankings",
			answer: model.CompactAnswer{
				N: 5,
				T: "RS",
				D: 7,
				R: map[string]int{},
			},
		},
		{
			name: "single ranking",
			answer: model.CompactAnswer{
				N: 10,
				T: "TF",
				D: 1,
				R: map[string]int{"A": 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.answer)
			if err != nil {
				t.Fatalf("failed to marshal CompactAnswer: %v", err)
			}

			var decoded model.CompactAnswer
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("failed to unmarshal CompactAnswer: %v", err)
			}

			if decoded.N != tt.answer.N {
				t.Errorf("N = %d, want %d", decoded.N, tt.answer.N)
			}
			if decoded.T != tt.answer.T {
				t.Errorf("T = %q, want %q", decoded.T, tt.answer.T)
			}
			if decoded.D != tt.answer.D {
				t.Errorf("D = %d, want %d", decoded.D, tt.answer.D)
			}
			if len(decoded.R) != len(tt.answer.R) {
				t.Errorf("R length = %d, want %d", len(decoded.R), len(tt.answer.R))
			}
			for k, v := range tt.answer.R {
				if decoded.R[k] != v {
					t.Errorf("R[%s] = %d, want %d", k, decoded.R[k], v)
				}
			}
		})
	}
}

func TestCompactAnswerSliceSerialization(t *testing.T) {
	answers := []model.CompactAnswer{
		{N: 1, T: "FC", D: 1, R: map[string]int{"A": 1, "B": 4, "C": 2, "D": 3}},
		{N: 2, T: "RS", D: 2, R: map[string]int{"A": 3, "B": 1, "C": 4, "D": 2}},
		{N: 3, T: "PB", D: 3, R: map[string]int{"A": 2, "B": 3, "C": 1, "D": 4}},
	}

	data, err := json.Marshal(answers)
	if err != nil {
		t.Fatalf("failed to marshal slice: %v", err)
	}

	var decoded []model.CompactAnswer
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal slice: %v", err)
	}

	if len(decoded) != len(answers) {
		t.Fatalf("decoded length = %d, want %d", len(decoded), len(answers))
	}

	for i, got := range decoded {
		want := answers[i]
		if got.N != want.N || got.T != want.T || got.D != want.D {
			t.Errorf("answer[%d]: got {N:%d T:%s D:%d}, want {N:%d T:%s D:%d}",
				i, got.N, got.T, got.D, want.N, want.T, want.D)
		}
	}
}

func TestCompactAnswerJSONFieldNames(t *testing.T) {
	answer := model.CompactAnswer{
		N: 1, T: "FC", D: 5,
		R: map[string]int{"A": 1, "B": 2},
	}

	data, err := json.Marshal(answer)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal to map failed: %v", err)
	}

	expectedKeys := []string{"n", "t", "d", "r"}
	for _, key := range expectedKeys {
		if _, ok := raw[key]; !ok {
			t.Errorf("JSON missing key %q", key)
		}
	}

	if len(raw) != len(expectedKeys) {
		t.Errorf("JSON has %d keys, want %d", len(raw), len(expectedKeys))
	}
}

func TestEssayScoreResultValidation(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantErr bool
	}{
		{
			name:    "valid scores",
			json:    `{"per_essay":[{"essay_question_id":"abc","critical_thinking":80,"argumentation":70,"self_reflection":60,"specificity":50,"score":65,"feedback":"good"}],"overall":65}`,
			wantErr: false,
		},
		{
			name:    "empty per_essay",
			json:    `{"per_essay":[],"overall":50}`,
			wantErr: false,
		},
		{
			name:    "minimal valid",
			json:    `{"overall":0}`,
			wantErr: false,
		},
		{
			name:    "invalid json",
			json:    `{not valid}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result model.EssayScoreResult
			err := json.Unmarshal([]byte(tt.json), &result)
			if (err != nil) != tt.wantErr {
				t.Errorf("Unmarshal error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestEssayScoreRoundTrip(t *testing.T) {
	original := model.EssayScoreResult{
		PerEssay: []model.PerEssayScore{
			{
				EssayQuestionID:  "q1",
				CriticalThinking: 85,
				Argumentation:    70,
				SelfReflection:   90,
				Specificity:      60,
				Score:            76,
				Feedback:         "Demonstrated strong analysis through specific examples.",
			},
		},
		Overall: 76,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded model.EssayScoreResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if decoded.Overall != original.Overall {
		t.Errorf("Overall = %d, want %d", decoded.Overall, original.Overall)
	}
	if len(decoded.PerEssay) != 1 {
		t.Fatalf("PerEssay length = %d, want 1", len(decoded.PerEssay))
	}

	got := decoded.PerEssay[0]
	want := original.PerEssay[0]
	if got.CriticalThinking != want.CriticalThinking {
		t.Errorf("CriticalThinking = %d, want %d", got.CriticalThinking, want.CriticalThinking)
	}
	if got.Score != want.Score {
		t.Errorf("Score = %d, want %d", got.Score, want.Score)
	}
	if got.Feedback != want.Feedback {
		t.Errorf("Feedback = %q, want %q", got.Feedback, want.Feedback)
	}
}

func TestScoringResultDeserialization(t *testing.T) {
	tests := []struct {
		name        string
		json        string
		wantScores  int
		wantConsist int
	}{
		{
			name:        "full result",
			json:        `{"scores":{"1":80,"2":70,"3":60,"4":90,"5":55,"6":75,"7":85,"8":65,"9":70,"10":50},"consistency":82,"pair_flags":[{"pair":3,"delta":25}]}`,
			wantScores:  10,
			wantConsist: 82,
		},
		{
			name:        "empty scores",
			json:        `{"scores":{},"consistency":50,"pair_flags":[]}`,
			wantScores:  0,
			wantConsist: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result model.ScoringResult
			if err := json.Unmarshal([]byte(tt.json), &result); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}
			if len(result.Scores) != tt.wantScores {
				t.Errorf("Scores length = %d, want %d", len(result.Scores), tt.wantScores)
			}
			if result.Consistency != tt.wantConsist {
				t.Errorf("Consistency = %d, want %d", result.Consistency, tt.wantConsist)
			}
		})
	}
}
