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

-- name: GetWordByID :one
SELECT * FROM words WHERE id = $1;

-- name: GetKanjiByID :one
SELECT * FROM kanji WHERE id = $1;

-- name: GetGrammarByID :one
SELECT * FROM grammar_points WHERE id = $1;
