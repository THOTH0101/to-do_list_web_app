// Package httpserver is the appliction http server
package httpserver

import (
	"database/sql"
	"net/http"
	"time"

	sessions "github.com/THOTH0101/to-do_list_web_app/backend/internal/auth/session"
	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database/dbgen"
)

func NewServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:    address,
		Handler: handler,
	}
}

type User struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
}

type TodoItem struct {
	ID          int64     `json:"id"`
	TodoListID  int64     `json:"todo_list_id"`
	Description string    `json:"description"`
	IsDone      int64     `json:"is_done"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TodoList struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Session struct {
	ExpiresAt time.Time `json:"expires_at"`
	Token     string    `json:"token"`
}

type API struct {
	Handler http.Handler
}

type Handler struct {
	queries *dbgen.Queries
	session *sessions.Store
}

func New(database *sql.DB) (API, error) {
	server := http.NewServeMux()
	apiHandler := Handler{dbgen.New(database), sessions.NewStore(database)}
	// server health api endpoint
	server.HandleFunc("GET /api/health", func(responseWriter http.ResponseWriter, _ *http.Request) {
		RespondWithJSON(responseWriter, http.StatusOK, map[string]any{"ok": true, "api": "to-do"})
	})
	// user api endpoint
	server.HandleFunc("POST /api/users", apiHandler.createUser)
	server.HandleFunc("POST /api/login", apiHandler.login)
	server.HandleFunc("POST /api/logout", apiHandler.logout)
	// todo list api endpoint
	server.HandleFunc("POST /api/todolists", apiHandler.createTodoList)
	server.HandleFunc("PUT /api/todolists/{id}", apiHandler.renameTodoList)
	server.HandleFunc("DELETE /api/todolists/{id}", apiHandler.deleteTodoList)
	server.HandleFunc("GET /api/todolists", apiHandler.getTodoLists)
	// todo item api endpoint
	server.HandleFunc("POST /api/todoitems/{todoListID}", apiHandler.createTodoItem)
	server.HandleFunc("PATCH /api/todoitems/{id}/description", apiHandler.editTodoItem)
	server.HandleFunc("PATCH /api/todoitems/{id}/is-done", apiHandler.markTodoItem)
	return API{Handler: server}, nil
}
