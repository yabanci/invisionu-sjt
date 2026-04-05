-- AI Explainability: store per-dimension reasoning
ALTER TABLE analyses
  ADD COLUMN IF NOT EXISTS dimension_explanations JSONB;

-- Automation metrics: track processing time
ALTER TABLE analyses
  ADD COLUMN IF NOT EXISTS processing_started_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS processing_finished_at TIMESTAMPTZ;
