package router

import (
    "net/http"
    "strings"

    "forum/internal/handlers"
    "forum/internal/middleware"
)

func NewRouter(h *handlers.Handler) http.Handler {
    mux := http.NewServeMux()

    // Static files
    mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

    // Public routes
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

    // Post operations (get, create comment, react)
    mux.HandleFunc("/post/", middleware.Chain(
        func(w http.ResponseWriter, r *http.Request) {
            if r.Method == http.MethodGet {
                h.PostGET(w, r)
            } else if r.Method == http.MethodPost {
                if strings.Contains(r.URL.Path, "/comment") {
                    h.CreateCommentPOST(w, r)
                } else if strings.Contains(r.URL.Path, "/upvote") || strings.Contains(r.URL.Path, "/downvote") {
                    h.TogglePostReaction(w, r)
                } else {
                    http.Error(w, "Bad Request", http.StatusBadRequest)
                }
            } else {
                http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
            }
        },
        middleware.Logging(),
    ))

    // Profile page
    mux.HandleFunc("/profile/", middleware.Chain(
        h.ProfileGET,
        middleware.Logging(),
        middleware.Method("GET"),
    ))

    // Comment reactions
    mux.HandleFunc("/comment/", middleware.Chain(
        func(w http.ResponseWriter, r *http.Request) {
            if r.Method == http.MethodPost {
                h.ToggleCommentReaction(w, r)
            } else {
                http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
            }
        },
        middleware.Logging(),
        middleware.RequireAuth,
    ))

    // Protected routes (require login)
    mux.HandleFunc("/logout", middleware.Chain(
        h.Logout,
        middleware.Logging(),
        middleware.RequireAuth,
    ))

    mux.HandleFunc("/my-posts", middleware.Chain(
        h.MyPostsGET,
        middleware.Logging(),
        middleware.RequireAuth,
    ))

    mux.HandleFunc("/liked", middleware.Chain(
	    h.LikedPostsGET,
	    middleware.Logging(),
	    middleware.RequireAuth,
    ))

    // Create post (GET to show form, POST to submit)
    mux.HandleFunc("/post/create", middleware.Chain(
        func(w http.ResponseWriter, r *http.Request) {
            if r.Method == http.MethodGet {
                h.CreatePostGET(w, r)
            } else if r.Method == http.MethodPost {
                h.CreatePostPOST(w, r)
            } else {
                http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
            }
        },
        middleware.Logging(),
        middleware.RequireAuth,
    ))

    // wrap entire mux with LoadUser so every handler has user context
    return middleware.LoadUser(mux.ServeHTTP)
}
