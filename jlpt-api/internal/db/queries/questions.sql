-- name: CreateQuestion :one
INSERT INTO questions (jlpt_level, type, stem, options, correct_idx, word_id, grammar_id, source)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetQuestion :one
SELECT * FROM questions WHERE id = $1;

-- name: GetRandomQuestionByLevel :one
SELECT * FROM questions 
WHERE jlpt_level = $1 
ORDER BY RANDOM() 
LIMIT 1;

-- name: GetRandomQuestionForItem :one
SELECT * FROM questions 
WHERE jlpt_level = $1 AND (
    word_id = $2 OR kanji_id = $2 OR grammar_id = $2
)
ORDER BY RANDOM()
LIMIT 1;

-- name: CreateUserAnswer :one
INSERT INTO user_answers (user_id, question_id, chosen_idx, is_correct, time_taken_ms)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;
