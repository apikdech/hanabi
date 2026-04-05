-- internal/db/queries/plans.sql

-- name: CreateStudyPlan :one
INSERT INTO study_plans (user_id, content, valid_until)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetLatestStudyPlan :one
SELECT * FROM study_plans 
WHERE user_id = $1 
ORDER BY generated_at DESC 
LIMIT 1;
