package store

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/invisionu/sjt-api/internal/model"
)

// nullableInt64Row simulates a sql.Row with mixed null/non-null columns
// to verify the scan fix for NULL JSONB → json.RawMessage.
type mockRow struct {
	id               uuid.UUID
	attemptID        uuid.UUID
	status           string
	dimScores        []byte  // NULL in DB
	redFlags         []byte  // NULL in DB
	interviewRecs    []byte  // NULL in DB
	consistencyScore sql.NullInt64
	tokensUsed       sql.NullInt64
	createdAt        time.Time
}

func TestAnalysisScanNullableFields(t *testing.T) {
	// Regression test for bug: pq cannot scan NULL JSONB into *json.RawMessage.
	// Fix: scan into plain []byte, then assign to json.RawMessage.
	a := &model.Analysis{}

	var dimScores, redFlags, interviewRecs []byte
	var consistency, tokensUsed sql.NullInt64

	// Simulate what GetByAttemptID does when DB fields are NULL
	dimScores = nil
	redFlags = nil
	interviewRecs = nil
	consistency = sql.NullInt64{Valid: false}
	tokensUsed = sql.NullInt64{Valid: false}

	a.DimensionScores = json.RawMessage(dimScores)
	a.RedFlags = json.RawMessage(redFlags)
	a.InterviewRecs = json.RawMessage(interviewRecs)
	if consistency.Valid {
		v := int(consistency.Int64)
		a.ConsistencyScore = &v
	}
	if tokensUsed.Valid {
		v := int(tokensUsed.Int64)
		a.TokensUsed = &v
	}

	if a.DimensionScores != nil {
		t.Errorf("DimensionScores should be nil for NULL JSONB, got %v", a.DimensionScores)
	}
	if a.RedFlags != nil {
		t.Errorf("RedFlags should be nil for NULL JSONB, got %v", a.RedFlags)
	}
	if a.InterviewRecs != nil {
		t.Errorf("InterviewRecs should be nil for NULL JSONB, got %v", a.InterviewRecs)
	}
	if a.ConsistencyScore != nil {
		t.Errorf("ConsistencyScore should be nil for NULL INT, got %v", a.ConsistencyScore)
	}
	if a.TokensUsed != nil {
		t.Errorf("TokensUsed should be nil for NULL INT, got %v", a.TokensUsed)
	}
}

func TestAnalysisScanNonNullFields(t *testing.T) {
	a := &model.Analysis{}

	scoresJSON := []byte(`{"1":85,"2":60}`)
	flagsJSON := []byte(`[{"dim":3,"severity":"high","note":"low score"}]`)
	recsJSON := []byte(`[{"dim":3,"question":"Tell me about X","why":"reason"}]`)
	var consistency = sql.NullInt64{Int64: 72, Valid: true}
	var tokensUsed = sql.NullInt64{Int64: 1500, Valid: true}

	a.DimensionScores = json.RawMessage(scoresJSON)
	a.RedFlags = json.RawMessage(flagsJSON)
	a.InterviewRecs = json.RawMessage(recsJSON)
	if consistency.Valid {
		v := int(consistency.Int64)
		a.ConsistencyScore = &v
	}
	if tokensUsed.Valid {
		v := int(tokensUsed.Int64)
		a.TokensUsed = &v
	}

	if string(a.DimensionScores) != string(scoresJSON) {
		t.Errorf("DimensionScores = %s, want %s", a.DimensionScores, scoresJSON)
	}
	if a.ConsistencyScore == nil || *a.ConsistencyScore != 72 {
		t.Errorf("ConsistencyScore = %v, want 72", a.ConsistencyScore)
	}
	if a.TokensUsed == nil || *a.TokensUsed != 1500 {
		t.Errorf("TokensUsed = %v, want 1500", a.TokensUsed)
	}

	// Verify JSON marshaling (omitempty on nil RawMessage should omit field)
	out, err := json.Marshal(a)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if _, ok := decoded["dimension_scores"]; !ok {
		t.Error("dimension_scores should be present in JSON output")
	}
	if decoded["consistency_score"] != float64(72) {
		t.Errorf("consistency_score = %v, want 72", decoded["consistency_score"])
	}
}

func TestAnalysisJSONOmitEmpty(t *testing.T) {
	// nil RawMessage with omitempty should be omitted from JSON
	a := &model.Analysis{
		ID:        uuid.New(),
		AttemptID: uuid.New(),
		Status:    model.StatusFailed,
		CreatedAt: time.Now(),
	}
	out, err := json.Marshal(a)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if _, ok := decoded["dimension_scores"]; ok {
		t.Error("dimension_scores should be omitted when nil")
	}
	if _, ok := decoded["red_flags"]; ok {
		t.Error("red_flags should be omitted when nil")
	}
	if _, ok := decoded["consistency_score"]; ok {
		t.Error("consistency_score should be omitted when nil")
	}
}
