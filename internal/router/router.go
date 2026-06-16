package router

import (
	"net/http"

	"forum/internal/handlers"
	"forum/internal/middleware"
)

func NewRouter(h *handlers.Handler) http.Handler {
	mux := http.NewServeMux()

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	//  Public routes 
	// LoadUser runs on all routes so templates know if user is logged in
	mux.HandleFunc("/", middleware.Chain(
		h.HomeGET,
		middleware.Logging(),
		middleware.Method("GET"),
	))

	mux.HandleFunc("/register", middleware.Chain(
		h.Register,
		middleware.Logging(),
	))

	mux.HandleFunc("/login", middleware.Chain(
		h.Login,
		middleware.Logging(),
	))

	mux.HandleFunc("/post/", middleware.Chain(
		h.PostGET,
		middleware.Logging(),
		middleware.Method("GET"),
	))

	// Protected routes (require login) 
	mux.HandleFunc("/logout", middleware.Chain(
		h.Logout,
		middleware.Logging(),
		middleware.RequireAuth,
	))

	mux.HandleFunc("/post/create", middleware.Chain(
		h.CreatePost,
		middleware.Logging(),
		middleware.RequireAuth,
	))

	mux.HandleFunc("/post/comment/", middleware.Chain(
		h.CreateCommentPOST,
		middleware.Logging(),
		middleware.RequireAuth,
		middleware.Method("POST"),
	))

	mux.HandleFunc("/post/react/", middleware.Chain(
		h.ReactToPost,
		middleware.Logging(),
		middleware.RequireAuth,
		middleware.Method("POST"),
	))

	mux.HandleFunc("/comment/react/", middleware.Chain(
		h.ReactToComment,
		middleware.Logging(),
		middleware.RequireAuth,
		middleware.Method("POST"),
	))

	// wrap entire mux with LoadUser so every handler has user context
	return middleware.LoadUser(mux.ServeHTTP)
}