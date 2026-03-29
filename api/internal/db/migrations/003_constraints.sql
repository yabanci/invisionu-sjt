DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'answers_attempt_question_unique'
  ) THEN
    ALTER TABLE answers ADD CONSTRAINT answers_attempt_question_unique UNIQUE (attempt_id, question_id);
  END IF;
END$$;
