package worker

import (
	"encoding/json"
	"fmt"
	"strings"

	"invisionu-sjt/api/internal/ai"
	"invisionu-sjt/api/internal/model"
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
	ai ai.Provider
}

func newScoringEngine(provider ai.Provider) *scoringEngine {
	return &scoringEngine{ai: provider}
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

	resp, tokens, err := e.ai.Complete(system, user, 300)
	if err != nil {
		return nil, "", 0, fmt.Errorf("pass1Score: ai: %w", err)
	}

	jsonStr := extractJSON(resp)

	var result model.ScoringResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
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
					body = q.Body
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

	resp, tokens, err := e.ai.Complete(system, user, 500)
	if err != nil {
		return nil, "", 0, fmt.Errorf("pass2Insights: ai: %w", err)
	}

	jsonStr := extractJSON(resp)

	var result model.InsightResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		result = model.InsightResult{}
	}

	return &result, resp, tokens, nil
}

func extractJSON(s string) string {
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

func (e *scoringEngine) pass3EssayScoring(essays []*essayForScoring) (*model.EssayScoreResult, string, int, error) {
	if len(essays) == 0 {
		return nil, "", 0, nil
	}

	type essayInput struct {
		ID       string `json:"id"`
		Question string `json:"question"`
		Response string `json:"response"`
	}

	inputs := make([]essayInput, len(essays))
	for i, e := range essays {
		inputs[i] = essayInput{ID: e.QuestionID, Question: e.QuestionBody, Response: e.Response}
	}
	inputJSON, _ := json.Marshal(inputs)

	system := `You are an expert essay assessor for a university leadership program. Your feedback is read by the admissions committee to make decisions. Be specific and evidence-based — always quote or reference concrete phrases from the candidate's response. Return ONLY valid JSON.`

	user := fmt.Sprintf(`Score these candidate essays on 4 rubric dimensions (0-100 each):
- critical_thinking: depth of analysis, considering multiple perspectives, logical reasoning
- argumentation: clear structure (claim → evidence → conclusion), coherence, evidence-based claims
- self_reflection: genuine self-awareness, growth mindset, honest assessment of own role
- specificity: concrete examples with names/dates/details, real situations (not vague platitudes)

For each essay, provide:
- scores on all 4 dimensions (0-100)
- an overall score (0-100) = weighted average of the 4 dimensions
- a "feedback" string: 3-4 sentences for the review committee. MUST:
  (1) Quote or paraphrase a specific part of the response that supports the highest-scoring rubric
  (2) Quote or paraphrase a specific part that explains the lowest-scoring rubric
  (3) Give one concrete suggestion for improvement
  Do NOT use generic phrases like "well-written" or "could be better". Point to the text.

Essays:
%s

Return ONLY this JSON:
{
  "per_essay": [{"essay_question_id":"id","critical_thinking":int,"argumentation":int,"self_reflection":int,"specificity":int,"score":int,"feedback":"..."}],
  "overall": int
}
The "overall" field is the average of all per-essay scores.`, string(inputJSON))

	resp, tokens, err := e.ai.Complete(system, user, 1500)
	if err != nil {
		return nil, "", 0, fmt.Errorf("pass3EssayScoring: ai: %w", err)
	}

	jsonStr := extractJSON(resp)

	var result model.EssayScoreResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		result = model.EssayScoreResult{Overall: 50}
	}

	return &result, resp, tokens, nil
}

type essayForScoring struct {
	QuestionID   string
	QuestionBody string
	Response     string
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
