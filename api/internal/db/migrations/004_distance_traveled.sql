-- Distance Traveled: candidate background profile + adjusted scoring

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS school_name        TEXT,
  ADD COLUMN IF NOT EXISTS city               TEXT,
  ADD COLUMN IF NOT EXISTS school_type        TEXT,
  ADD COLUMN IF NOT EXISTS home_language      TEXT,
  ADD COLUMN IF NOT EXISTS region_type        TEXT,
  ADD COLUMN IF NOT EXISTS friction_score     NUMERIC(4,3) DEFAULT NULL,
  ADD COLUMN IF NOT EXISTS profile_completed  BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE analyses
  ADD COLUMN IF NOT EXISTS friction_score      NUMERIC(4,3),
  ADD COLUMN IF NOT EXISTS adjusted_scores     JSONB,
  ADD COLUMN IF NOT EXISTS friction_breakdown  JSONB,
  ADD COLUMN IF NOT EXISTS essay_scores        JSONB;
