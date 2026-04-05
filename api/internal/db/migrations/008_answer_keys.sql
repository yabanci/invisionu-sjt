-- Answer keys for SJT questions (ground truth scoring)
ALTER TABLE questions
  ADD COLUMN IF NOT EXISTS ideal_ranking JSONB;
