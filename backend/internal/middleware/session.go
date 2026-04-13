package middleware

import (
	"context"
	"net/http"
	"sync"

	"github.com/google/uuid"
)

type contextKey string

const userIDKey contextKey = "userID"

type Store struct {
	mu sync.Map // sessionToken -> uuid.UUID
}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) Create(userID uuid.UUID) string {
	token := uuid.New().String()
	s.mu.Store(token, userID)
	return token
}

func (s *Store) Lookup(token string) (uuid.UUID, bool) {
	val, ok := s.mu.Load(token)
	if !ok {
		return uuid.Nil, false
	}
	return val.(uuid.UUID), true
}

func (s *Store) Delete(token string) {
	s.mu.Delete(token)
}

func RequireAuth(store *Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session")
			if err != nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			userID, ok := store.Lookup(cookie.Value)
			if !ok {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) uuid.UUID {
	val, _ := ctx.Value(userIDKey).(uuid.UUID)
	return val
}
