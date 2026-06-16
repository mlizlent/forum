package main

import (
	"log"
	"net/http"
	"time"

	"forum/internal/database"
	"forum/internal/handlers"
	"forum/internal/middleware"
	"forum/internal/router"
	"forum/internal/services"
)

func main() {
	// 1. Initialize Database
	db, err := database.InitDB("forum.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// 2. Initialize Session Database
	middleware.InitSessionDB(db)

	// 3. Initialize Services (Stubs for now)
	authService := &services.StubAuthService{}
	postService := &services.StubPostService{}
	commentService := &services.StubCommentService{}
	reactionService := &services.StubReactionService{}

	// 4. Initialize Handlers
	h := handlers.NewHandler(db, authService, postService, commentService, reactionService)

	// 5. Initialize Router
	r := router.NewRouter(h)

	// 6. Start Server
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Starting server on http://localhost:8080")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}
