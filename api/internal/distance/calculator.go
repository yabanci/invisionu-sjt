package distance

import (
	"math"
	"strings"
)

// FrictionWeights — coefficient weights per the Distance Traveled formula.
// Must sum to 1.0.
const (
	WeightSchoolType   = 0.40
	WeightRegionType   = 0.30
	WeightExtraOptions = 0.20
	WeightLanguage     = 0.10
)

// Profile holds the candidate's self-reported background fields.
type Profile struct {
	SchoolName   string
	City         string
	HomeLanguage string // 'kazakh_only' | 'russian_only' | 'bilingual' | 'trilingual'
}

// FrictionResult is the computed friction output for a given profile.
type FrictionResult struct {
	Score       float64            `json:"score"`       // 0.0 (no friction) to 1.0 (max friction)
	SchoolType  string             `json:"school_type"` // 'elite' | 'standard' | 'rural'
	RegionType  string             `json:"region_type"` // 'metro' | 'city' | 'town' | 'rural'
	Breakdown   map[string]float64 `json:"breakdown"`
	Explanation string             `json:"explanation"`
}

// Calculate derives a friction score from the candidate's self-reported profile.
// Higher friction = more disadvantaged = scores adjusted upward.
func Calculate(p Profile) FrictionResult {
	schoolType := classifySchool(p.SchoolName)
	regionType := classifyRegion(p.City)

	schoolFriction := schoolTypeFriction(schoolType)
	regionFriction := regionTypeFriction(regionType)
	extraFriction := extraInfraFriction(regionType)
	langFriction := languageFriction(p.HomeLanguage)

	score := schoolFriction*WeightSchoolType +
		regionFriction*WeightRegionType +
		extraFriction*WeightExtraOptions +
		langFriction*WeightLanguage

	score = math.Max(0, math.Min(1, score))

	return FrictionResult{
		Score:      score,
		SchoolType: schoolType,
		RegionType: regionType,
		Breakdown: map[string]float64{
			"school":   schoolFriction * WeightSchoolType,
			"region":   regionFriction * WeightRegionType,
			"extra":    extraFriction * WeightExtraOptions,
			"language": langFriction * WeightLanguage,
		},
		Explanation: buildExplanation(schoolType, regionType, p.HomeLanguage, score),
	}
}

func classifySchool(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	for _, pattern := range EliteSchoolPatterns {
		if strings.Contains(lower, pattern) {
			return "elite"
		}
	}
	ruralPatterns := []string{"rural", "сельск", "ауыл", "ungraded", "малокомплект"}
	for _, p := range ruralPatterns {
		if strings.Contains(lower, p) {
			return "rural"
		}
	}
	return "standard"
}

func classifyRegion(city string) string {
	lower := strings.ToLower(strings.TrimSpace(city))
	if r, ok := KazakhstanCities[lower]; ok {
		return r
	}
	return "town"
}

func schoolTypeFriction(t string) float64 {
	switch t {
	case "elite":
		return 0.0
	case "standard":
		return 0.5
	case "rural":
		return 1.0
	default:
		return 0.5
	}
}

func regionTypeFriction(t string) float64 {
	switch t {
	case "metro":
		return 0.0
	case "city":
		return 0.3
	case "town":
		return 0.7
	case "rural":
		return 1.0
	default:
		return 0.5
	}
}

func extraInfraFriction(region string) float64 {
	switch region {
	case "metro":
		return 0.0
	case "city":
		return 0.2
	case "town":
		return 0.7
	case "rural":
		return 1.0
	default:
		return 0.5
	}
}

func languageFriction(lang string) float64 {
	switch lang {
	case "trilingual":
		return 0.0
	case "bilingual":
		return 0.3
	case "russian_only":
		return 0.6
	case "kazakh_only":
		return 1.0
	default:
		return 0.5
	}
}

func buildExplanation(school, region, lang string, score float64) string {
	parts := []string{}
	if school == "rural" {
		parts = append(parts, "rural school")
	}
	if school == "elite" {
		parts = append(parts, "elite school (NIS/BIL/private)")
	}
	if region == "rural" {
		parts = append(parts, "remote area")
	}
	if region == "metro" {
		parts = append(parts, "metro area")
	}
	if lang == "kazakh_only" {
		parts = append(parts, "Kazakh-only household")
	}
	if lang == "trilingual" {
		parts = append(parts, "trilingual household")
	}

	suffix := " — low educational friction"
	if score > 0.6 {
		suffix = " — high educational friction"
	} else if score > 0.3 {
		suffix = " — moderate educational friction"
	}

	if len(parts) == 0 {
		return "standard background" + suffix
	}
	return strings.Join(parts, ", ") + suffix
}
