-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name, jlpt_target, exam_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1 LIMIT 1;

-- name: CreateWord :one
INSERT INTO words (jlpt_level, kanji, reading, meaning, pos)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: CreateGrammarPoint :one
INSERT INTO grammar_points (jlpt_level, pattern, meaning_en, explanation, example_jp, example_en, notes)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;
