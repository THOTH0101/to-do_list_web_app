package httpserver

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/THOTH0101/to-do_list_web_app/backend/internal/auth/password"
	"github.com/THOTH0101/to-do_list_web_app/backend/internal/auth/session"
	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database/dbgen"
)

func (handler *Handler) logout(responseWriter http.ResponseWriter, request *http.Request) {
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
	if found {
		if err := handler.session.RevokeSession(request.Context(), currentSession.Session.Token); err != nil {
			log.Printf("error revoking session: %v", err)
			RespondWithError(responseWriter, http.StatusInternalServerError, "unable to complete request")
			return
		}
	}
	RespondWithJSON(responseWriter, http.StatusOK, map[string]int64{
		"UserID": currentSession.User.ID,
	})
}

func (handler *Handler) login(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	dbUser, err := handler.queries.GetUserByUsernameOrEmail(request.Context(), dbgen.GetUserByUsernameOrEmailParams{
		Email:    params.Username,
		Username: params.Username,
	})
	if err != nil {
		log.Printf("error getting user: %v", err)
		RespondWithError(responseWriter, http.StatusUnauthorized, "incorrect username or password")
		return
	}
	if !password.Verify(params.Password, dbUser.PasswordHash) {
		log.Printf("error verifying password: %v", err)
		RespondWithError(responseWriter, http.StatusUnauthorized, "incorrect username or password")
		return
	}
	session, err := handler.session.CreateSession(request.Context(), dbUser.ID)
	if err != nil {
		log.Printf("error creating session: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to login user")
		return
	}
	RespondWithJSON(responseWriter, http.StatusOK, Session{
		Token:     session.Token,
		ExpiresAt: session.ExpiresAt,
	})
}

func (handler *Handler) createUser(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	params := parameters{}
	if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
		log.Printf("error decoding params: %v", err)
		RespondWithError(responseWriter, http.StatusBadRequest, "invalid request payload")
		return
	}
	hashPassword, err := password.Hash(params.Password)
	if err != nil {
		log.Printf("error hashing password: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to create user")
		return
	}
	dbUser, err := handler.queries.CreateUser(request.Context(), dbgen.CreateUserParams{
		Email:        session.NormalizeEmail(params.Email),
		Username:     params.Username,
		PasswordHash: hashPassword,
	})
	if err != nil {
		log.Printf("error creating user: %v", err)
		RespondWithError(responseWriter, http.StatusInternalServerError, "unable to create user")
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
