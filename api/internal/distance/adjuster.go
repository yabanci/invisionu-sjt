package distance

import "math"

// AdjustmentCeiling is the maximum point boost at friction=1.0, score=0.
const AdjustmentCeiling = 15.0

// AdjustScores takes raw dimension scores (0–100) and applies the friction
// multiplier to produce adjusted scores.
//
// Formula: adjusted = raw + (friction * ceiling * (1 - raw/100))
//
// Properties:
//   - A score of 100 is never adjusted (already perfect)
//   - A score of 0 gets the maximum boost
//   - Higher friction = larger boost
//   - Max boost is 15 points (ceiling) at friction=1.0, score=0
func AdjustScores(raw map[string]int, friction float64) map[string]int {
	adjusted := make(map[string]int, len(raw))
	for dim, score := range raw {
		boost := friction * AdjustmentCeiling * (1.0 - float64(score)/100.0)
		newScore := float64(score) + boost
		if newScore > 100 {
			newScore = 100
		}
		adjusted[dim] = int(math.Round(newScore))
	}
	return adjusted
}
