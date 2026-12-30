package httpserver

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/THOTH0101/to-do_list_web_app/backend/internal/auth/password"
	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database/dbgen"
)

func (handler *Handler) login(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Username string `json:"email"`
		Password string `json:"password"`
	}
}

func (handler *Handler) createUser(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %w", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	hashPassword, err := password.Hash(params.Password)
	if err != nil {
		log.Printf("error hashing password: %w", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "couldn't create user")
		return
	}
	dbUser, err := handler.queries.CreateUser(request.Context(), dbgen.CreateUserParams{
		Email:        params.Email,
		Username:     params.Username,
		PasswordHash: hashPassword,
	})
	if err != nil {
		log.Printf("error creating user: %w", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "couldn't create user")
		return
	}
	RespondWithJSON(responseWriter, http.StatusCreated, User{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
		Username:  dbUser.Username,
	})
}
