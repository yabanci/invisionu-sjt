package distance

import "testing"

func TestCalculate(t *testing.T) {
	tests := []struct {
		name            string
		profile         Profile
		wantScoreMin    float64
		wantScoreMax    float64
		wantSchoolType  string
		wantRegionType  string
	}{
		{
			name: "NIS Almaty student",
			profile: Profile{
				SchoolName:   "NIS Almaty",
				City:         "Almaty",
				HomeLanguage: "trilingual",
			},
			wantScoreMin:   0.0,
			wantScoreMax:   0.05,
			wantSchoolType: "elite",
			wantRegionType: "metro",
		},
		{
			name: "Rural Kazakh-only school",
			profile: Profile{
				SchoolName:   "Сельская школа №3",
				City:         "Аул Карой",
				HomeLanguage: "kazakh_only",
			},
			wantScoreMin:   0.85,
			wantScoreMax:   1.0,
			wantSchoolType: "rural",
			wantRegionType: "town",
		},
		{
			name: "Standard school in Karaganda",
			profile: Profile{
				SchoolName:   "СОШ №45",
				City:         "karaganda",
				HomeLanguage: "bilingual",
			},
			wantScoreMin:   0.3,
			wantScoreMax:   0.6,
			wantSchoolType: "standard",
			wantRegionType: "city",
		},
		{
			name: "Unknown city defaults gracefully",
			profile: Profile{
				SchoolName:   "Школа №1",
				City:         "Жанааул",
				HomeLanguage: "bilingual",
			},
			wantScoreMin:   0.2,
			wantScoreMax:   0.7,
			wantSchoolType: "standard",
			wantRegionType: "town", // unknown city → town fallback
		},
		{
			name: "All fields empty — neutral default",
			profile: Profile{
				SchoolName:   "",
				City:         "",
				HomeLanguage: "",
			},
			wantScoreMin:   0.4,
			wantScoreMax:   0.6,
			wantSchoolType: "standard",
			wantRegionType: "town",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Calculate(tc.profile)

			if result.Score < tc.wantScoreMin || result.Score > tc.wantScoreMax {
				t.Errorf("Score = %.3f, want [%.3f, %.3f]", result.Score, tc.wantScoreMin, tc.wantScoreMax)
			}
			if result.SchoolType != tc.wantSchoolType {
				t.Errorf("SchoolType = %q, want %q", result.SchoolType, tc.wantSchoolType)
			}
			if result.RegionType != tc.wantRegionType {
				t.Errorf("RegionType = %q, want %q", result.RegionType, tc.wantRegionType)
			}
			if result.Explanation == "" {
				t.Error("Explanation should not be empty")
			}
			if result.Breakdown == nil {
				t.Error("Breakdown should not be nil")
			}
		})
	}
}

func TestAdjustScores(t *testing.T) {
	t.Run("zero friction — no change", func(t *testing.T) {
		raw := map[string]int{"1": 70, "2": 50}
		adjusted := AdjustScores(raw, 0.0)
		for k, v := range raw {
			if adjusted[k] != v {
				t.Errorf("dim %s: got %d, want %d", k, adjusted[k], v)
			}
		}
	})

	t.Run("max friction on zero score", func(t *testing.T) {
		raw := map[string]int{"1": 0}
		adjusted := AdjustScores(raw, 1.0)
		if adjusted["1"] != int(AdjustmentCeiling) {
			t.Errorf("got %d, want %d", adjusted["1"], int(AdjustmentCeiling))
		}
	})

	t.Run("score 100 never adjusted", func(t *testing.T) {
		raw := map[string]int{"1": 100}
		adjusted := AdjustScores(raw, 1.0)
		if adjusted["1"] != 100 {
			t.Errorf("got %d, want 100", adjusted["1"])
		}
	})

	t.Run("never exceeds 100", func(t *testing.T) {
		raw := map[string]int{"1": 90}
		adjusted := AdjustScores(raw, 1.0)
		if adjusted["1"] > 100 {
			t.Errorf("score exceeded 100: %d", adjusted["1"])
		}
	})
}
