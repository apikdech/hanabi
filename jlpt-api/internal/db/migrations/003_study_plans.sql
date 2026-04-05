-- internal/db/migrations/003_study_plans.sql

CREATE TABLE study_plans (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  content     JSONB NOT NULL,
  generated_at TIMESTAMPTZ DEFAULT NOW(),
  valid_until TIMESTAMPTZ
);

CREATE INDEX study_plans_user_idx ON study_plans(user_id, generated_at DESC);
