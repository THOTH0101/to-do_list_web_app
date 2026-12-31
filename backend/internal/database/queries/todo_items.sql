-- name: CreateTodoItem :one
INSERT INTO todo_items (description, todo_list_id)
VALUES (?, ?)
RETURNING *;

-- name: GetTodoItemsByTodoList :many
SELECT * FROM todo_items
WHERE todo_list_id = ?
ORDER BY created_at ASC;

-- name: GetTodoItemByID :one
SELECT * FROM todo_items
WHERE id = ?;

-- name: UpdateTodoItem :one
UPDATE todo_items
SET description = ?, is_done = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteTodoItem :one
DELETE FROM todo_items
WHERE id = ?
RETURNING id;
