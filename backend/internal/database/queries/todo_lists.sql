-- name: CreateTodoList :one
INSERT INTO todo_lists (name, user_id)
VALUES (?, ?)
RETURNING *;

-- name: GetTodoListsByUser :many
SELECT * FROM todo_lists
WHERE user_id = ?;

-- name: GetTodoListByID :one
SELECT * FROM todo_lists
WHERE id = ?;

-- name: UpdateTodoList :one
UPDATE todo_lists
SET name = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteTodoList :one
DELETE FROM todo_lists
WHERE id = ?
RETURNING id;
