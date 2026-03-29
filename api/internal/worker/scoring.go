package worker

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/invisionu/sjt-api/internal/model"
)

var dimensionNames = map[int]string{
	1:  "ChallengeInjustice",
	2:  "GrowthMindset",
	3:  "CommunityImpact",
	4:  "Teamwork",
	5:  "Initiative",
	6:  "Integrity",
	7:  "Resilience",
	8:  "LeadershipNoStatus",
	9:  "InterdisciplinaryThinking",
	10: "AccessEquity",
}

type scoringEngine struct {
	claude *claudeClient
}

func newScoringEngine(claude *claudeClient) *scoringEngine {
	return &scoringEngine{claude: claude}
}

func (e *scoringEngine) pass1Score(compactAnswers []model.CompactAnswer) (*model.ScoringResult, string, int, error) {
	answersJSON, err := json.Marshal(compactAnswers)
	if err != nil {
		return nil, "", 0, fmt.Errorf("pass1Score: marshal: %w", err)
	}

	system := `You are a psychometric scoring engine. Return ONLY valid JSON, no explanation.`

	user := fmt.Sprintf(`Score this SJT attempt across 10 leadership dimensions.
Dimensions: 1=ChallengeInjustice 2=GrowthMindset 3=CommunityImpact
4=Teamwork 5=Initiative 6=Integrity 7=Resilience 8=LeadershipNoStatus
9=InterdisciplinaryThinking 10=AccessEquity

Technique weights: FC=1.2 RS=1.3 PB=1.1 FR=0.9 TF=1.0 DT=1.0
Score 0-100 for each dimension based on leadership-positive answer patterns.
Option A is typically most leadership-aligned; rank 1 (Most Me) = best.

Answers (n=number, t=technique, d=dimension, r={option:rank where 1=MostMe 4=LeastMe}):
%s

Return ONLY this JSON: {"scores":{"1":int,"2":int,...,"10":int},"consistency":int,"pair_flags":[{"pair":int,"delta":int}]}`, string(answersJSON))

	resp, tokens, err := e.claude.complete(system, user, 300)
	if err != nil {
		return nil, "", 0, fmt.Errorf("pass1Score: claude: %w", err)
	}

	// Extract JSON from response (may have markdown)
	jsonStr := extractJSON(resp)

	var result model.ScoringResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		// Return defaults if parsing fails
		result = model.ScoringResult{
			Scores:      defaultScores(),
			Consistency: 50,
		}
	}

	return &result, resp, tokens, nil
}

func (e *scoringEngine) pass2Insights(compactAnswers []model.CompactAnswer, questions map[int]*model.Question, flaggedDims []int) (*model.InsightResult, string, int, error) {
	if len(flaggedDims) == 0 {
		return &model.InsightResult{}, "", 0, nil
	}

	dimNames := make([]string, 0, len(flaggedDims))
	for _, d := range flaggedDims {
		dimNames = append(dimNames, dimensionNames[d])
	}

	// Build relevant answers with question text
	type richAnswer struct {
		N    int            `json:"n"`
		Dim  int            `json:"d"`
		Tech string         `json:"t"`
		Body string         `json:"body"`
		Rank map[string]int `json:"r"`
	}

	var richAnswers []richAnswer
	for _, ans := range compactAnswers {
		for _, dim := range flaggedDims {
			if ans.D == dim {
				body := fmt.Sprintf("Question %d (dim %d)", ans.N, ans.D)
				if q, ok := questions[ans.N]; ok {
					body = q.BodyRu
				}
				richAnswers = append(richAnswers, richAnswer{
					N: ans.N, Dim: ans.D, Tech: ans.T, Body: body, Rank: ans.R,
				})
				break
			}
		}
	}

	answersJSON, _ := json.Marshal(richAnswers)

	system := `You are an expert talent assessor for inVision U leadership program.
Be specific, evidence-based, and concise. Return ONLY JSON.`

	user := fmt.Sprintf(`Generate insights for low-scoring dimensions.
Candidate scored low on: %s
Relevant answers with question text and rankings (1=MostMe, 4=LeastMe):
%s

Return ONLY this JSON:
{
  "red_flags": [{"dim":int,"severity":"low|medium|high","note":"...max 80 chars"}],
  "interview_recs": [{"dim":int,"question":"...","why":"...max 60 chars"}]
}`, strings.Join(dimNames, ", "), string(answersJSON))

	resp, tokens, err := e.claude.complete(system, user, 500)
	if err != nil {
		return nil, "", 0, fmt.Errorf("pass2Insights: claude: %w", err)
	}

	jsonStr := extractJSON(resp)

	var result model.InsightResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		result = model.InsightResult{}
	}

	return &result, resp, tokens, nil
}

func extractJSON(s string) string {
	// Remove markdown code blocks
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, "```json"); idx >= 0 {
		s = s[idx+7:]
		if end := strings.Index(s, "```"); end >= 0 {
			s = s[:end]
		}
	} else if idx := strings.Index(s, "```"); idx >= 0 {
		s = s[idx+3:]
		if end := strings.Index(s, "```"); end >= 0 {
			s = s[:end]
		}
	}
	// Find first { and last }
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

func defaultScores() map[string]int {
	scores := make(map[string]int, 10)
	for i := 1; i <= 10; i++ {
		scores[fmt.Sprintf("%d", i)] = 50
	}
	return scores
}

func getDimsBelow(scores map[string]int, threshold int) []int {
	var dims []int
	for i := 1; i <= 10; i++ {
		key := fmt.Sprintf("%d", i)
		if v, ok := scores[key]; ok && v < threshold {
			dims = append(dims, i)
		}
	}
	return dims
}
