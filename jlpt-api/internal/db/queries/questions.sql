-- name: GetRandomQuestionByLevel :one
SELECT * FROM questions 
WHERE jlpt_level = $1
ORDER BY RANDOM()
LIMIT 1;

-- name: GetRandomQuestionForItem :one
SELECT * FROM questions 
WHERE jlpt_level = $1 AND (
    (type LIKE 'vocab%' AND word_id = $3) OR
    (type LIKE 'kanji%' AND kanji_id = $3) OR
    (type LIKE 'grammar%' AND grammar_id = $3)
)
ORDER BY RANDOM()
LIMIT 1;
