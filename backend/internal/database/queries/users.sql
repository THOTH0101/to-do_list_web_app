-- name: CreateUser :one
INSERT INTO users (email, username, password_hash)
VALUES (?, ?, ?)
ON CONFLICT(email) DO NOTHING
RETURNING *;
