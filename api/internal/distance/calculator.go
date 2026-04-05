package distance

import (
	"math"
	"strings"
)

// FrictionWeights — coefficient weights per the Distance Traveled formula.
// Must sum to 1.0. Research basis:
//
// School Quality (40%): PISA ESCS index weights parental education/occupation
// as primary SES indicator. School type (elite vs rural) is the strongest proxy
// for educational resource access in Kazakhstan.
// Source: PISA 2022, Vol. I "Equity in Education"; OECD ESCS methodology.
//
// Geographic Location (35%): Rural students in Kazakhstan lag 62 PISA points
// behind urban peers — equivalent to ~2 years of schooling. Gap widened from
// 1.82 to 7.08 points between 2012-2018.
// Source: Abdezova (2025) CEU Thesis; Central Asia Program (2019).
//
// Infrastructure Access (25%): Captures internet connectivity, library access,
// tutoring availability — factors that compound school/region disadvantage.
// Source: Broer, Bai & Fonseca (2019) NAEP SES Index; World Bank (2021).
//
// Maximum adjustment ceiling: 15 points out of 100 (15%).
// UK contextual admissions research shows 1-2 grade reductions (~10-20%) don't
// harm university performance. 15% is conservative.
// Source: Durham University Evidence Centre; Sutton Trust (2017).
const (
	WeightSchoolType    = 0.40
	WeightRegionType    = 0.35
	WeightInfraAccess   = 0.25
	AdjustmentCeiling   = 15.0
)

// Profile holds the candidate's self-reported background fields.
type Profile struct {
	SchoolName string
	City       string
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

	score := schoolFriction*WeightSchoolType +
		regionFriction*WeightRegionType +
		extraFriction*WeightInfraAccess

	score = math.Max(0, math.Min(1, score))

	return FrictionResult{
		Score:      score,
		SchoolType: schoolType,
		RegionType: regionType,
		Breakdown: map[string]float64{
			"school_quality":     schoolFriction * WeightSchoolType,
			"geographic_location": regionFriction * WeightRegionType,
			"infrastructure":     extraFriction * WeightInfraAccess,
		},
		Explanation: buildExplanation(schoolType, regionType, score),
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

func buildExplanation(school, region string, score float64) string {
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
