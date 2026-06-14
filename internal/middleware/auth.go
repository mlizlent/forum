package middleware

import (
	"net/http"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// get session cookie

		// validate session

		// if invalid, reject

		next.ServeHTTP(w, r)
	})
}
