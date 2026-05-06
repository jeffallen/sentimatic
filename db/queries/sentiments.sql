-- name: InsertSentiment :one
INSERT INTO sentiments (input_text, sentiment, is_profane, created_at)
VALUES (?, ?, ?, ?) RETURNING *;

-- name: RecentSentiments :many
SELECT * FROM sentiments ORDER BY created_at DESC LIMIT 10;
