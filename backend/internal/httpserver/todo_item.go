package httpserver

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database/dbgen"
)

func (handler *Handler) getOpenTodoItem(responseWriter http.ResponseWriter, request *http.Request) {}

func (handler *Handler) getAllTodoItem(responseWriter http.ResponseWriter, request *http.Request) {}

func (handler *Handler) delelteTodoItem(responseWriter http.ResponseWriter, request *http.Request) {}

func (handler *Handler) markTodoItem(responseWriter http.ResponseWriter, request *http.Request) {}

func (handler *Handler) editTodoItem(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Description string `json:"description"`
		ID          int64  `json:"id"`
		Token       string `json:"token"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	_, found, err := handler.session.CurrentSession(request.Context(), params.Token)
	if err != nil {
		log.Printf("error getting user session: %v", err)
		RespondWithError(responseWriter, http.StatusUnauthorized, "unable to process request")
		return
	}
	if !found {
		log.Println("user session is not found")
		RespondWithError(responseWriter, http.StatusUnauthorized, "unable to process request")
		return
	}
	dbTodoItem, err := handler.queries.UpdateTodoItem(request.Context(), dbgen.UpdateTodoItemParams{
		Description: params.Description,
		ID:          params.ID,
	})
	if err != nil {
		log.Printf("error updating todo item: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to complete request")
		return
	}
	RespondWithJSON(responseWriter, http.StatusOK, TodoItem{
		ID:          dbTodoItem.ID,
		Description: dbTodoItem.Description,
		IsDone:      dbTodoItem.IsDone,
		TodoListID:  dbTodoItem.TodoListID,
		CreatedAt:   dbTodoItem.CreatedAt,
		UpdatedAt:   dbTodoItem.UpdatedAt,
	})
}

func (handler *Handler) createTodoItem(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Description string `json:"description"`
		ID          int64  `json:"id"`
		Token       string `json:"token"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	_, found, err := handler.session.CurrentSession(request.Context(), params.Token)
	if err != nil {
		log.Printf("error getting user session: %v", err)
		RespondWithError(responseWriter, http.StatusUnauthorized, "unable to process request")
		return
	}
	if !found {
		log.Println("user session is not found")
		RespondWithError(responseWriter, http.StatusUnauthorized, "unable to process request")
		return
	}
	dbTodoItem, err := handler.queries.CreateTodoItem(request.Context(), dbgen.CreateTodoItemParams{
		Description: params.Description,
		TodoListID:  params.ID,
	})
	if err != nil {
		log.Printf("error creating todo list: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to create todo item")
		return
	}
	RespondWithJSON(responseWriter, http.StatusFound, TodoItem{
		ID:          dbTodoItem.ID,
		Description: dbTodoItem.Description,
		TodoListID:  dbTodoItem.TodoListID,
		IsDone:      dbTodoItem.IsDone,
		CreatedAt:   dbTodoItem.CreatedAt,
		UpdatedAt:   dbTodoItem.UpdatedAt,
	})
}
