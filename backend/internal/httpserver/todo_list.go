package httpserver

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database/dbgen"
)

func (handler *Handler) getTodoLists(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Token string `json:"token"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	currentSession, found, err := handler.session.CurrentSession(request.Context(), params.Token)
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
	dbTodoLists, err := handler.queries.GetTodoListsByUser(request.Context(), currentSession.Session.UserID)
	if err != nil {
		log.Printf("error getting todo lists: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to get todo lists")
		return
	}
	todoLists := []TodoList{}
	for _, todoList := range dbTodoLists {
		todoLists = append(todoLists, TodoList(todoList))
	}
	RespondWithJSON(responseWriter, http.StatusFound, todoLists)
}

func (handler *Handler) deleteTodoList(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Token      string `json:"token"`
		TodoListID int64  `json:"todo_list_id"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	currentSession, found, err := handler.session.CurrentSession(request.Context(), params.Token)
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
	todoListID, err := handler.queries.DeleteTodoList(request.Context(), params.TodoListID)
	if err != nil {
		log.Printf("error deleting todo list: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to delete todo list")
		return
	}
	RespondWithJSON(responseWriter, http.StatusOK, map[string]int64{
		"user_id":      currentSession.Session.UserID,
		"todo_list_id": todoListID,
	})
}

func (handler *Handler) renameTodoList(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Name       string `json:"name"`
		Token      string `json:"token"`
		TodoListID int64  `json:"todo_list_id"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	currentSession, found, err := handler.session.CurrentSession(request.Context(), params.Token)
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
	dbTodoList, err := handler.queries.UpdateTodoList(request.Context(), dbgen.UpdateTodoListParams{
		Name: params.Name,
		ID:   params.TodoListID,
	})
	if err != nil {
		log.Printf("error updating todo list: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to update todo list")
		return
	}
	RespondWithJSON(responseWriter, http.StatusOK, TodoList{
		ID:        dbTodoList.ID,
		Name:      dbTodoList.Name,
		UserID:    currentSession.Session.UserID,
		CreatedAt: dbTodoList.CreatedAt,
		UpdatedAt: dbTodoList.UpdatedAt,
	})
}

func (handler *Handler) createTodoList(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Name  string `json:"name"`
		Token string `json:"token"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	currentSession, found, err := handler.session.CurrentSession(request.Context(), params.Token)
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
	dbTodoList, err := handler.queries.CreateTodoList(request.Context(), dbgen.CreateTodoListParams{
		Name:   params.Name,
		UserID: currentSession.User.ID,
	})
	if err != nil {
		log.Printf("error creating todo list: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to create todo list")
		return
	}
	RespondWithJSON(responseWriter, http.StatusFound, TodoList{
		ID:        dbTodoList.ID,
		Name:      dbTodoList.Name,
		UserID:    dbTodoList.UserID,
		CreatedAt: dbTodoList.CreatedAt,
		UpdatedAt: dbTodoList.UpdatedAt,
	})
}
