package sessions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database/dbgen"
)

const (
	defaultSessionTTL = 30 * 24 * time.Hour
	CookieName        = "session_id"
)

type User struct {
	ID           int64
	Email        string
	Username     string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Session struct {
	UserID              int64
	ExpiresAt           time.Time
	RevokedAt           *string
	LastAuthenticatedAt string
	CreatedAt           string
	Token               string
}

type CurrentSession struct {
	Session Session
	User    User
}

type Store struct {
	queries *dbgen.Queries
	now     func() time.Time
	random  io.Reader
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func NewStore(database *sql.DB) *Store {
	return &Store{queries: dbgen.New(database), now: time.Now, random: rand.Reader}
}

func HashSessionToken(token string) string {
	tokenHash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(tokenHash[:])
}

func formatTimestamp(timestamp time.Time) string {
	return timestamp.UTC().Format("2006-01-02T15:04:05.000Z")
}

func SetCookie(responseWriter http.ResponseWriter, session Session) {
	http.SetCookie(responseWriter, &http.Cookie{
		Name:     CookieName,
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

func ClearCookie(responseWriter http.ResponseWriter) {
	http.SetCookie(responseWriter, &http.Cookie{
		Name:     CookieName,
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (store *Store) FindUserByID(ctx context.Context, userID int64) (User, bool, error) {
	row, err := store.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, false, nil
		}
		return User{}, false, fmt.Errorf("find user by ID: %w", err)
	}
	return User{
		ID:           row.ID,
		Email:        row.Email,
		Username:     row.Username,
		PasswordHash: row.PasswordHash,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}, true, nil
}

func Current(request *http.Request, store *Store) (CurrentSession, bool, error) {
	cookie, err := request.Cookie(CookieName)
	if err != nil {
		return CurrentSession{}, false, nil
	}
	return store.CurrentSession(request.Context(), cookie.Value)
}

func (store *Store) CreateSession(ctx context.Context, userID int64) (Session, error) {
	now := store.now().UTC()
	expiresAt := now.Add(defaultSessionTTL)
	tokenBytes := make([]byte, 32)
	if _, err := io.ReadFull(store.random, tokenBytes); err != nil {
		return Session{}, fmt.Errorf("generate session token: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)
	nowISO := formatTimestamp(now)
	if err := store.queries.CreateSession(ctx, dbgen.CreateSessionParams{
		TokenHash:           HashSessionToken(token),
		UserID:              userID,
		ExpiresAt:           formatTimestamp(expiresAt),
		LastAuthenticatedAt: nowISO,
		CreatedAt:           nowISO,
	}); err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return Session{
		UserID:              userID,
		ExpiresAt:           expiresAt,
		LastAuthenticatedAt: nowISO,
		CreatedAt:           nowISO,
		Token:               token,
	}, nil
}

func (store *Store) CurrentSession(ctx context.Context, token string) (CurrentSession, bool, error) {
	if token == "" {
		return CurrentSession{}, false, nil
	}
	row, err := store.queries.GetSessionByTokenHash(ctx, HashSessionToken(token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CurrentSession{}, false, nil
		}
		return CurrentSession{}, false, fmt.Errorf("find session: %w", err)
	}
	expiresAt, err := time.Parse(time.RFC3339, row.ExpiresAt)
	if err != nil || row.RevokedAt != nil || !store.now().Before(expiresAt) {
		return CurrentSession{}, false, nil
	}
	user, found, err := store.FindUserByID(ctx, row.UserID)
	if err != nil || !found {
		return CurrentSession{}, false, err
	}
	return CurrentSession{
		Session: Session{
			UserID:              row.UserID,
			ExpiresAt:           expiresAt,
			RevokedAt:           row.RevokedAt,
			LastAuthenticatedAt: row.LastAuthenticatedAt,
			CreatedAt:           row.CreatedAt,
			Token:               token,
		},
		User: user,
	}, true, nil
}

func (store *Store) RevokeSession(ctx context.Context, token string) error {
	revokedAt := formatTimestamp(store.now().UTC())
	if err := store.queries.RevokeSession(ctx, dbgen.RevokeSessionParams{
		RevokedAt: &revokedAt,
		TokenHash: HashSessionToken(token),
	}); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}
