package handler

import (
	"testing"
)

func TestFindWeakestDimensions(t *testing.T) {
	tests := []struct {
		name   string
		scores map[string]int
		n      int
		want   []int
	}{
		{
			name:   "nil scores returns defaults",
			scores: nil,
			n:      3,
			want:   []int{1, 2, 3},
		},
		{
			name:   "empty scores returns defaults",
			scores: map[string]int{},
			n:      3,
			want:   []int{1, 2, 3},
		},
		{
			name:   "picks lowest 3 scores",
			scores: map[string]int{"1": 90, "2": 20, "3": 50, "4": 10, "5": 80, "6": 70, "7": 30, "8": 60, "9": 40, "10": 100},
			n:      3,
			want:   []int{4, 2, 7},
		},
		{
			name:   "all equal picks first 3 dims",
			scores: map[string]int{"1": 50, "2": 50, "3": 50, "4": 50, "5": 50, "6": 50, "7": 50, "8": 50, "9": 50, "10": 50},
			n:      3,
		},
		{
			name:   "missing dims treated as zero",
			scores: map[string]int{"1": 90, "5": 80},
			n:      3,
		},
		{
			name:   "n larger than available",
			scores: map[string]int{"1": 50},
			n:      15,
		},
		{
			name:   "n equals 1",
			scores: map[string]int{"1": 100, "2": 5, "3": 90, "4": 80, "5": 70, "6": 60, "7": 50, "8": 40, "9": 30, "10": 20},
			n:      1,
			want:   []int{2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findWeakestDimensions(tt.scores, tt.n)

			if tt.want != nil {
				if len(got) != len(tt.want) {
					t.Fatalf("len = %d, want %d", len(got), len(tt.want))
				}
				for i, v := range got {
					if v != tt.want[i] {
						t.Errorf("got[%d] = %d, want %d", i, v, tt.want[i])
					}
				}
			}

			// All results should have correct count
			expectedLen := tt.n
			if expectedLen > 10 {
				expectedLen = 10
			}
			if len(got) != expectedLen {
				t.Errorf("result length = %d, want %d", len(got), expectedLen)
			}

			// All dims must be in range 1..10
			for i, d := range got {
				if d < 1 || d > 10 {
					t.Errorf("got[%d] = %d, out of range 1..10", i, d)
				}
			}
		})
	}
}

func TestFindWeakestDimensions_MissingDimsAreZero(t *testing.T) {
	// Only dim 1 has a score; dims 2-10 are missing → treated as 0.
	// The 3 weakest should all be from the missing dims (score 0), not dim 1 (score 90).
	scores := map[string]int{"1": 90}
	got := findWeakestDimensions(scores, 3)

	for _, d := range got {
		if d == 1 {
			t.Error("dim 1 (score=90) should not be among the 3 weakest when 9 dims have score=0")
		}
	}
}

func TestGetDimName(t *testing.T) {
	tests := []struct {
		name string
		dim  int
		want string
	}{
		{"first dimension", 1, "Challenge Injustice"},
		{"last dimension", 10, "Access & Equity"},
		{"middle dimension", 5, "Initiative"},
		{"zero returns fallback", 0, "Leadership"},
		{"negative returns fallback", -1, "Leadership"},
		{"out of range returns fallback", 11, "Leadership"},
		{"large out of range", 999, "Leadership"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getDimName(tt.dim)
			if got != tt.want {
				t.Errorf("getDimName(%d) = %q, want %q", tt.dim, got, tt.want)
			}
		})
	}
}
