-- name: DeleteUsers :exec
DELETE FROM users;

-- name: DeleteSessions :exec
DELETE FROM sessions;

-- name: DeleteTodoLists :exec
DELETE FROM todo_lists;

-- name: DeleteTodoItems :exec
DELETE FROM todo_items;
