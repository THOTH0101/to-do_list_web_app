package httpserver

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	sessions "github.com/THOTH0101/to-do_list_web_app/backend/internal/auth/session"
	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database/dbgen"
	"github.com/THOTH0101/to-do_list_web_app/backend/internal/textutils"
)

func (handler *Handler) getOpenTodoItem(responseWriter http.ResponseWriter, request *http.Request) {}

func (handler *Handler) getAllTodoItem(responseWriter http.ResponseWriter, request *http.Request) {}

func (handler *Handler) delelteTodoItem(responseWriter http.ResponseWriter, request *http.Request) {}

func (handler *Handler) markTodoItem(responseWriter http.ResponseWriter, request *http.Request) {
	id, err := strconv.Atoi(request.PathValue("id"))
	if err != nil {
		log.Printf("error parsing id: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	type parameters struct {
		IsDone bool `json:"is_done"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	_, found, err := sessions.Current(request, handler.session)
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
		IsDone: textutils.BoolToInt64(params.IsDone),
		ID:     int64(id),
	})
	if err != nil {
		log.Printf("error updating todo items is_done: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to complete request")
		return
	}
	RespondWithJSON(responseWriter, http.StatusOK, TodoItem{
		ID:          dbTodoItem.ID,
		Description: dbTodoItem.Description,
		TodoListID:  dbTodoItem.TodoListID,
		IsDone:      dbTodoItem.IsDone,
		CreatedAt:   dbTodoItem.CreatedAt,
		UpdatedAt:   dbTodoItem.UpdatedAt,
	})
}

func (handler *Handler) editTodoItem(responseWriter http.ResponseWriter, request *http.Request) {
	id, err := strconv.Atoi(request.PathValue("id"))
	if err != nil {
		log.Printf("error parsing id: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	type parameters struct {
		Description string `json:"description"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	_, found, err := sessions.Current(request, handler.session)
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
		ID:          int64(id),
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
	todoListID, err := strconv.Atoi(request.PathValue("todoListID"))
	if err != nil {
		log.Printf("error parsing todo list id: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	type parameters struct {
		Description string `json:"description"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	_, found, err := sessions.Current(request, handler.session)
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
		TodoListID:  int64(todoListID),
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
