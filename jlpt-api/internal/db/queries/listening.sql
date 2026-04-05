-- name: CreateListeningExercise :one
INSERT INTO listening_exercises (jlpt_level, task_type, script, question, vocab_targets, grammar_targets)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetListeningExercises :many
SELECT * FROM listening_exercises 
WHERE ($1 = 0 OR jlpt_level = $1) 
AND ($2 = '' OR task_type = $2)
AND reviewed = true
ORDER BY created_at DESC
LIMIT 50;

-- name: GetListeningExercise :one
SELECT * FROM listening_exercises WHERE id = $1;

-- name: UpdateListeningExerciseAudio :exec
UPDATE listening_exercises 
SET audio_url = $2, line_audio_urls = $3, duration_ms = $4
WHERE id = $1;
