CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email       TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  display_name TEXT NOT NULL,
  jlpt_target  SMALLINT NOT NULL CHECK (jlpt_target BETWEEN 1 AND 5),
  exam_date   DATE,
  created_at  TIMESTAMPTZ DEFAULT NOW(),
  updated_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE words (
  id          SERIAL PRIMARY KEY,
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  kanji       TEXT,
  reading     TEXT NOT NULL,
  meaning     TEXT[] NOT NULL,
  pos         TEXT[],
  frequency   INT DEFAULT 0,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX words_level_idx ON words(jlpt_level);

CREATE TABLE kanji (
  id          SERIAL PRIMARY KEY,
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  character   CHAR(1) NOT NULL UNIQUE,
  meanings    TEXT[] NOT NULL,
  onyomi      TEXT[],
  kunyomi     TEXT[],
  stroke_count SMALLINT,
  frequency   INT DEFAULT 0
);

CREATE TABLE grammar_points (
  id          SERIAL PRIMARY KEY,
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  pattern     TEXT NOT NULL,
  meaning_en  TEXT NOT NULL,
  explanation TEXT NOT NULL,
  example_jp  TEXT NOT NULL,
  example_en  TEXT NOT NULL,
  notes       TEXT,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE questions (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  type        TEXT NOT NULL CHECK (type IN (
    'vocab_meaning', 'vocab_reading', 'kanji_meaning', 'kanji_reading',
    'grammar_choose', 'grammar_error', 'listening', 'reading'
  )),
  stem        TEXT NOT NULL,
  options     JSONB NOT NULL,
  correct_idx SMALLINT NOT NULL,
  word_id     INT REFERENCES words(id),
  kanji_id    INT REFERENCES kanji(id),
  grammar_id  INT REFERENCES grammar_points(id),
  source      TEXT DEFAULT 'manual',
  reviewed    BOOLEAN DEFAULT false,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX questions_level_type_idx ON questions(jlpt_level, type);

CREATE TABLE user_answers (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  question_id     UUID NOT NULL REFERENCES questions(id),
  chosen_idx      SMALLINT NOT NULL,
  is_correct      BOOLEAN NOT NULL,
  time_taken_ms   INT,
  answered_at     TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX user_answers_user_idx ON user_answers(user_id, answered_at DESC);

CREATE TABLE srs_cards (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  item_type       TEXT NOT NULL CHECK (item_type IN ('word', 'kanji', 'grammar')),
  item_id         INT NOT NULL,
  due_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  stability       FLOAT NOT NULL DEFAULT 0,
  difficulty      FLOAT NOT NULL DEFAULT 0,
  elapsed_days    INT NOT NULL DEFAULT 0,
  scheduled_days  INT NOT NULL DEFAULT 0,
  reps            INT NOT NULL DEFAULT 0,
  lapses          INT NOT NULL DEFAULT 0,
  state           SMALLINT NOT NULL DEFAULT 0,
  last_review     TIMESTAMPTZ,
  UNIQUE(user_id, item_type, item_id)
);
CREATE INDEX srs_due_idx ON srs_cards(user_id, due_at);
CREATE INDEX srs_state_idx ON srs_cards(user_id, state);

CREATE TABLE refresh_tokens (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash  TEXT NOT NULL UNIQUE,
  expires_at  TIMESTAMPTZ NOT NULL,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
