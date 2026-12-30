-- name: CreateUser :one
INSERT INTO users (email, username, password_hash)
VALUES (?, ?, ?)
ON CONFLICT(email) DO NOTHING
RETURNING *;

-- name: GetUserByUsernameOrEmail :one
SELECT *
FROM users
WHERE username = ? COLLATE NOCASE
   OR email = ? COLLATE NOCASE
LIMIT 1;

-- name: GetUserByID :one
SELECT
  id,
  email,
  username,
  password_hash,
  created_at,
  updated_at
FROM users
WHERE id = ?;
