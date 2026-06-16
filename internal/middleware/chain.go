package middleware

import "net/http"

type Middleware func(http.Handler) http.Handler

func Chain(h http.HandlerFunc, mws ...Middleware) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var current http.Handler = h
		// Apply middlewares in reverse order so the first one in the slice is the outermost
		for i := len(mws) - 1; i >= 0; i-- {
			current = mws[i](current)
		}
		current.ServeHTTP(w, r)
	}
}

func Method(m string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != m {
				http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
