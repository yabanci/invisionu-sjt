-- Shortlist workflow: candidate status + committee notes
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS candidate_status TEXT DEFAULT 'pending'
    CHECK (candidate_status IN ('pending', 'shortlisted', 'waitlisted', 'rejected')),
  ADD COLUMN IF NOT EXISTS status_note TEXT,
  ADD COLUMN IF NOT EXISTS status_changed_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS status_changed_by UUID REFERENCES users(id);

CREATE INDEX IF NOT EXISTS idx_users_candidate_status ON users(candidate_status);

-- Cohort/batch management
CREATE TABLE IF NOT EXISTS cohorts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name TEXT NOT NULL UNIQUE,
  description TEXT,
  starts_at TIMESTAMPTZ,
  ends_at TIMESTAMPTZ,
  active BOOLEAN DEFAULT TRUE,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE attempts
  ADD COLUMN IF NOT EXISTS cohort_id UUID REFERENCES cohorts(id);

CREATE INDEX IF NOT EXISTS idx_attempts_cohort ON attempts(cohort_id);

-- Audit log
CREATE TABLE IF NOT EXISTS audit_log (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  actor_id UUID NOT NULL REFERENCES users(id),
  action TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id UUID,
  metadata JSONB,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_log_actor ON audit_log(actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_target ON audit_log(target_type, target_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_created ON audit_log(created_at DESC);

-- Timer / proctoring: track time spent and integrity signals
ALTER TABLE attempts
  ADD COLUMN IF NOT EXISTS time_spent_seconds INT,
  ADD COLUMN IF NOT EXISTS proctoring_flags JSONB;

-- Notification preferences
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS email_notifications BOOLEAN DEFAULT TRUE;
