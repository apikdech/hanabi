CREATE TABLE listening_exercises (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  jlpt_level      SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  task_type       TEXT NOT NULL CHECK (task_type IN (
    'topic_comprehension',
    'key_point',
    'general_comprehension',
    'quick_response'
  )),
  script          JSONB NOT NULL,
  question        JSONB NOT NULL,
  audio_url       TEXT,
  line_audio_urls TEXT[],
  duration_ms     INT,
  vocab_targets   TEXT[],
  grammar_targets TEXT[],
  reviewed        BOOLEAN DEFAULT false,
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX listening_level_type_idx ON listening_exercises(jlpt_level, task_type);
