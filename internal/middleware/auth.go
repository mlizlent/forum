package middleware

import (
	"net/http"
)

type contextKey string

const UserKey contextKey = "user"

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

func LoadUser(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// This is a placeholder. In a real app, you would:
		// 1. Get session token from cookie
		// 2. Validate session and get user
		// 3. Add user to context
		
		// For now, we'll just call next. 
		// Real implementation should be added when AuthService is fully integrated.
		next.ServeHTTP(w, r)
	})
}
