// Package httpserver is the appliction http server
package httpserver

import (
	"database/sql"
	"net/http"
)

func NewServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:    address,
		Handler: handler,
	}
}

type API struct {
	Handler http.Handler
}

func New(database *sql.DB) (API, error) {
	server := http.NewServeMux()
	server.HandleFunc("GET /api/health", func(responseWriter http.ResponseWriter, _ *http.Request) {
		RespondWithJSON(responseWriter, http.StatusOK, map[string]any{"ok": true, "api": "to-do"})
	})
	return API{Handler: server}, nil
}
