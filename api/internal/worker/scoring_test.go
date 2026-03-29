package worker

import (
	"fmt"
	"testing"
)

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain json",
			input: `{"scores":{"1":80},"consistency":75,"pair_flags":[]}`,
			want:  `{"scores":{"1":80},"consistency":75,"pair_flags":[]}`,
		},
		{
			name:  "markdown wrapped",
			input: "```json\n{\"scores\":{\"1\":80}}\n```",
			want:  `{"scores":{"1":80}}`,
		},
		{
			name:  "with preamble",
			input: "Here is the result:\n{\"scores\":{\"1\":50}}",
			want:  `{"scores":{"1":50}}`,
		},
		{
			name:  "triple backtick no lang",
			input: "```\n{\"a\":1}\n```",
			want:  `{"a":1}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractJSON(tt.input)
			if got != tt.want {
				t.Errorf("extractJSON(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestGetDimsBelow(t *testing.T) {
	scores := map[string]int{
		"1": 80, "2": 55, "3": 30, "4": 90, "5": 59,
		"6": 60, "7": 100, "8": 45, "9": 70, "10": 20,
	}

	flagged := getDimsBelow(scores, 60)

	// Dims with score < 60: 2(55), 3(30), 5(59), 8(45), 10(20)
	expected := map[int]bool{2: true, 3: true, 5: true, 8: true, 10: true}
	if len(flagged) != 5 {
		t.Errorf("expected 5 flagged dims, got %d: %v", len(flagged), flagged)
	}
	for _, d := range flagged {
		if !expected[d] {
			t.Errorf("unexpected dim %d in flagged", d)
		}
	}
}

func TestDefaultScores(t *testing.T) {
	scores := defaultScores()
	if len(scores) != 10 {
		t.Errorf("defaultScores should have 10 entries, got %d", len(scores))
	}
	for i := 1; i <= 10; i++ {
		key := fmt.Sprintf("%d", i)
		if v, ok := scores[key]; !ok || v != 50 {
			t.Errorf("defaultScores[%s] = %d, want 50", key, v)
		}
	}
}

func TestGetDimsBelowEmpty(t *testing.T) {
	scores := map[string]int{
		"1": 70, "2": 80, "3": 90, "4": 65, "5": 61,
		"6": 100, "7": 75, "8": 62, "9": 88, "10": 70,
	}
	flagged := getDimsBelow(scores, 60)
	if len(flagged) != 0 {
		t.Errorf("expected no flagged dims, got %v", flagged)
	}
}

func TestGetDimsBelowAll(t *testing.T) {
	s2 := map[string]int{
		"1": 10, "2": 20, "3": 30, "4": 40, "5": 50,
		"6": 59, "7": 1, "8": 0, "9": 55, "10": 45,
	}
	flagged := getDimsBelow(s2, 60)
	if len(flagged) != 10 {
		t.Errorf("expected all 10 flagged, got %d: %v", len(flagged), flagged)
	}
}
