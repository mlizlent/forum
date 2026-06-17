package middleware

import (
	"context"
	"database/sql"
	"forum/internal/models"
	"net/http"
	"time"
)

type contextKey string

const UserKey contextKey = "user"

var sessionDB *sql.DB

// InitSessionDB sets the database connection for session validation.
// Call this from main.go during app initialization.
func InitSessionDB(db *sql.DB) {
	sessionDB = db
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey)
		if user == nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// InitSessionStore initializes the global session store with the given secret key.
// Call this from main.go during app initialization.
// DEPRECATED: Use InitSessionDB instead for database-backed sessions.
func InitSessionStore(secretKey []byte) {
	// This function is kept for compatibility but does nothing.
	// Sessions are now managed via database queries in LoadUser.
}

func LoadUser(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sessionDB == nil {
			// Database not initialized, continue without user
			next.ServeHTTP(w, r)
			return
		}

		// 1. Get session token from cookie
		cookie, err := r.Cookie("session_token")
		if err != nil {
			// No session cookie, continue without user
			next.ServeHTTP(w, r)
			return
		}

		// 2. Query database to validate session
		var session models.Session
		var username string
		var email string

		err = sessionDB.QueryRow(`
			SELECT s.id, s.user_id, s.token, s.expires_at, u.username, u.email 
			FROM sessions s 
			JOIN users u ON s.user_id = u.id 
			WHERE s.token = ?
		`, cookie.Value).
			Scan(&session.ID, &session.UserID, &session.Token, &session.ExpiresAt, &username, &email)
		if err != nil {
			// Session not found or query error, continue without user
			next.ServeHTTP(w, r)
			return
		}

		// 3. Check if session is expired
		if time.Now().After(session.ExpiresAt) {
			// Session expired, continue without user
			next.ServeHTTP(w, r)
			return
		}

		// 4. Create User object and add to context
		user := &models.User{
			ID:       session.UserID,
			Username: username,
			Email:    email,
		}

		ctx := context.WithValue(r.Context(), UserKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
