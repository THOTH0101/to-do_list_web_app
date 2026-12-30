-- name: CreateSession :exec
INSERT INTO sessions (
  token_hash,
  user_id,
  expires_at,
  last_authenticated_at,
  created_at
)
VALUES (?, ?, ?, ?, ?);

-- name: GetSessionByTokenHash :one
SELECT user_id, expires_at, revoked_at, last_authenticated_at, created_at
FROM sessions
WHERE token_hash = ?;

-- name: RevokeSession :exec
UPDATE sessions
SET revoked_at = ?
WHERE token_hash = ?;
