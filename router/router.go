package router

import (
	"net/http"

	"forum/handlers"
	"forum/middleware"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	//  Public routes 
	// LoadUser runs on all routes so templates know if user is logged in
	mux.HandleFunc("/", middleware.Chain(
		handlers.HomeGET,
		middleware.Logging(),
		middleware.Method("GET"),
	))

	mux.HandleFunc("/register", middleware.Chain(
		handlers.Register,
		middleware.Logging(),
	))

	mux.HandleFunc("/login", middleware.Chain(
		handlers.Login,
		middleware.Logging(),
	))

	mux.HandleFunc("/post/", middleware.Chain(
		handlers.PostGET,
		middleware.Logging(),
		middleware.Method("GET"),
	))

	// Protected routes (require login) 
	mux.HandleFunc("/logout", middleware.Chain(
		handlers.Logout,
		middleware.Logging(),
		middleware.RequireAuth,
	))

	mux.HandleFunc("/post/create", middleware.Chain(
		handlers.CreatePost,
		middleware.Logging(),
		middleware.RequireAuth,
	))

	mux.HandleFunc("/post/comment/", middleware.Chain(
		handlers.CreateCommentPOST,
		middleware.Logging(),
		middleware.RequireAuth,
		middleware.Method("POST"),
	))

	mux.HandleFunc("/post/react/", middleware.Chain(
		handlers.ReactToPost,
		middleware.Logging(),
		middleware.RequireAuth,
		middleware.Method("POST"),
	))

	mux.HandleFunc("/comment/react/", middleware.Chain(
		handlers.ReactToComment,
		middleware.Logging(),
		middleware.RequireAuth,
		middleware.Method("POST"),
	))

	// wrap entire mux with LoadUser so every handler has user context
	return middleware.LoadUser(mux.ServeHTTP)
}