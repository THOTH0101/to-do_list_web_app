-- name: CreateUser :one
INSERT INTO users (email, display_name, password_hash)
VALUES (?, ?, ?)
ON CONFLICT(email) DO NOTHING
RETURNING *;
