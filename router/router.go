package router

func NewRouter(db *sql.DB) http.Handler {
    mux := http.NewServeMux()

    // Public routes
    mux.HandleFunc("/",              handlers.HomeGET(db))
    mux.HandleFunc("/register",      handlers.Register(db))
    mux.HandleFunc("/login",         handlers.Login(db))
    mux.HandleFunc("/post/",         handlers.PostGET(db))   // /post/{id}

    // Protected routes
    mux.HandleFunc("/logout",        middleware.RequireAuth(handlers.Logout(db)))
    mux.HandleFunc("/post/create",   middleware.RequireAuth(handlers.CreatePost(db)))
    mux.HandleFunc("/post/comment/", middleware.RequireAuth(handlers.CreateCommentPOST(db)))
    mux.HandleFunc("/post/react/",   middleware.RequireAuth(handlers.ReactToPost(db)))
    mux.HandleFunc("/comment/react/",middleware.RequireAuth(handlers.ReactToComment(db)))

    // Wrap entire mux with global middleware
    return middleware.LoadUser(db, mux)
}