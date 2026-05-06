-- name: InsertSentiment :one
INSERT INTO sentiments (input_text, sentiment, is_profane, api_request, api_response, created_at)
VALUES (?, ?, ?, ?, ?, ?) RETURNING *;

-- name: RecentSentiments :many
SELECT * FROM sentiments ORDER BY created_at DESC LIMIT 10;

-- name: GetSentiment :one
SELECT * FROM sentiments WHERE id = ?;
