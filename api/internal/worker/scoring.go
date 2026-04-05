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

	system := `You are a psychometric scoring engine specializing in Situational Judgment Tests (SJT). You score candidates for a university leadership fellowship program. Return ONLY valid JSON, no explanation.`

	user := fmt.Sprintf(`Score this SJT (Situational Judgment Test) attempt across 10 leadership dimensions.

## What is SJT scoring?
SJT presents workplace/leadership scenarios with 4 response options (A, B, C, D). The candidate ranks all 4 from 1 (Most Like Me) to 4 (Least Like Me). Scoring compares the candidate's ranking against the ideal ranking established by subject-matter experts.

## Technique types and what they measure:
- FC (Forced Choice): Measures decision-making under constraint. Candidate must commit to one best action. Weight: 1.2
- RS (Ranking Scenario): Measures prioritization ability. All options have merit; the order reveals values. Weight: 1.3
- PB (Problem-Based): Measures analytical thinking. Requires diagnosing a root cause before acting. Weight: 1.1
- FR (Free Response style): Measures creative problem solving. Less structured, tests independent thinking. Weight: 0.9
- TF (True/False style): Measures judgment and knowledge application. Tests baseline understanding. Weight: 1.0
- DT (Dilemma-Type): Measures ethical reasoning. Options involve competing values with no clear winner. Weight: 1.0

## The 10 leadership dimensions:
1. ChallengeInjustice — Willingness to speak up against unfairness, even at personal cost
2. GrowthMindset — Belief that abilities develop through effort; embracing feedback and failure as learning
3. CommunityImpact — Orientation toward collective benefit over individual gain
4. Teamwork — Ability to collaborate, resolve conflict, and elevate group performance
5. Initiative — Taking action without being asked; proactive problem-solving
6. Integrity — Consistency between stated values and actions; honesty under pressure
7. Resilience — Capacity to recover from setbacks; emotional regulation under stress
8. LeadershipNoStatus — Influencing others through competence and character, not title or authority
9. InterdisciplinaryThinking — Connecting ideas across domains; intellectual curiosity beyond one's field
10. AccessEquity — Commitment to removing barriers and ensuring fair opportunity for all

## Scoring rules:
- Option A is TYPICALLY the most leadership-aligned response, but this varies by question. Evaluate the ranking pattern holistically.
- A candidate who ranks the most effective option as 1 AND the least effective as 4 gets full credit. Partial credit for partially correct orderings.
- Apply technique weights: multiply the raw dimension contribution by the technique weight.
- SCORE DISTRIBUTION GUIDANCE: Most candidates fall in 40-80 range. Scores above 85 are exceptional (top 5%%). Scores below 30 indicate significant concern. Do NOT inflate scores — a candidate who ranks mediocrely should score 50-65, not 75+.
- Consistency measures how coherent the candidate's answers are ACROSS questions testing the same dimension. If they rank leadership-positive in Q3 but leadership-negative in Q7 (both measuring Teamwork), consistency drops.

## Answers:
Format: n=question number, t=technique type, d=dimension number, r={option:rank where 1=MostMe 4=LeastMe}
%s

Return ONLY this JSON: {"scores":{"1":int,"2":int,...,"10":int},"consistency":int,"pair_flags":[{"pair":int,"delta":int}]}
- pair_flags: identify question pairs within the same dimension where the candidate's rankings contradict each other (delta = score difference between the two questions' alignment)`, string(answersJSON))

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

	system := `You are an expert talent assessor for the inVision U leadership fellowship program.
You analyze SJT (Situational Judgment Test) response patterns to identify areas of concern and generate targeted interview questions. Be specific, evidence-based, and constructive — your output helps interviewers have productive conversations, not disqualify candidates. Return ONLY JSON.`

	user := fmt.Sprintf(`Generate insights for dimensions where the candidate scored below the threshold.

## Low-scoring dimensions: %s

## Candidate's answers for these dimensions:
Each answer includes the question text (body), the technique type (t), and the candidate's ranking (r) where 1=MostMe and 4=LeastMe.
%s

## Instructions for red_flags:
- Reference the SPECIFIC question number(s) and what the candidate chose
- Explain the PATTERN: e.g., "In Q3 and Q7 (both Teamwork), candidate ranked collaborative options as 3-4, preferring solo action"
- Severity levels:
  - "low": Slightly below expected, could be situational or cultural difference
  - "medium": Clear pattern of avoiding leadership-positive responses in this dimension
  - "high": Contradictory pattern suggesting misunderstanding or genuine value misalignment
- Keep each note under 120 chars but be specific, not generic

## Instructions for interview_recs:
- Generate behavioral interview questions that probe the specific pattern observed
- The "why" field should explain what pattern this question is designed to explore
- Questions should be open-ended and constructive (e.g., "Tell me about a time when..." not "Why did you score low on...")
- Each question should give the candidate a chance to demonstrate strength in the flagged dimension

Return ONLY this JSON:
{
  "red_flags": [{"dim":int,"severity":"low|medium|high","note":"...max 120 chars, reference question numbers"}],
  "interview_recs": [{"dim":int,"question":"...behavioral interview question","why":"...what pattern this probes, max 80 chars"}]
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

	system := `You are an expert essay assessor for the inVision U leadership fellowship program. Your feedback is read by the admissions committee to make scholarship decisions. You must be specific, evidence-based, and fair. Always QUOTE exact phrases from the candidate's response to justify scores. Return ONLY valid JSON.`

	user := fmt.Sprintf(`Score these candidate essays on 4 rubric dimensions (0-100 each).

## Rubric dimensions:

### critical_thinking (weight: 0.30)
Does the essay analyze beyond surface level? Look for:
- Identifying root causes, not just symptoms
- Considering multiple perspectives or stakeholders
- Acknowledging complexity, trade-offs, or unintended consequences
- Questioning assumptions rather than accepting them

### argumentation (weight: 0.25)
Is there a clear thesis supported by evidence? Look for:
- A discernible claim or position stated early
- Supporting evidence (examples, data, reasoning) linked to the claim
- Logical flow: each paragraph builds on the previous
- A conclusion that synthesizes (not just repeats) the argument

### self_reflection (weight: 0.25)
Does the candidate show genuine self-awareness? Look for:
- Honest assessment of their own role in events (not just blaming others or taking all credit)
- Evidence of learning or changed behavior after an experience
- Awareness of personal biases, limitations, or growth areas
- Distinction between what they believed before vs. after

### specificity (weight: 0.20)
Are there concrete, verifiable details? Look for:
- Named people, places, organizations, or events
- Numbers, dates, timeframes, or measurable outcomes
- Specific actions taken (not "I helped the community" but "I organized a weekly tutoring session for 12 students")
- Sensory or situational details that show the candidate was actually there

## Score range guidance:
- 90-100: Exceptional. Essay demonstrates ALL rubric criteria with specific evidence. Reserved for truly outstanding writing.
- 70-89: Good. Most criteria met with some concrete evidence, but may lack depth in one area.
- 50-69: Adequate. General ideas present but lacking specificity or depth. Reads like it could be anyone's essay.
- 30-49: Below average. Vague, generic, or superficial. Little evidence of genuine reflection.
- 0-29: Poor. Off-topic, incoherent, or minimal effort.

## Feedback requirements:
For each essay, write 3-4 sentences for the review committee. You MUST:
1. QUOTE a specific phrase from the essay (in quotation marks) that demonstrates the strongest rubric dimension
2. QUOTE a specific phrase (or note the absence of specifics) that explains the weakest rubric dimension
3. Give one concrete, actionable suggestion (e.g., "Adding the number of participants or a specific outcome would strengthen the specificity score")
Do NOT use generic phrases like "well-written", "shows promise", or "could be improved". Every sentence must reference the actual text.

## Essays:
%s

Return ONLY this JSON:
{
  "per_essay": [{"essay_question_id":"id","critical_thinking":int,"argumentation":int,"self_reflection":int,"specificity":int,"score":int,"feedback":"..."}],
  "overall": int
}
The "overall" field is the weighted average of all per-essay scores.`, string(inputJSON))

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
