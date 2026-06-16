package main

import (
	"fmt"
	"log"
	"net/http"
	"forum/internal/database"
	"forum/internal/handlers"
	"forum/internal/models"
	"forum/internal/router"
	"forum/internal/utils"
	"forum/internal/middleware"
	"forum/templates"
	"forum/static/css"
)
func main() {
	// 1. Initialize Database
	db, err := database.InitDB("forum.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// 2. Initialize Services (Stubs for now)
	// In a real application, you would pass the DB to real service implementations.
	authService := &services.StubAuthService{}
	postService := &services.StubPostService{}
	commentService := &services.StubCommentService{}
	reactionService := &services.StubReactionService{}

	// 3. Initialize Handlers
	h := &handlers.Handler{
		AuthService:     authService,
		PostService:     postService,
		CommentService:  commentService,
		ReactionService: reactionService,
	}

	// 4. Initialize Router
	r := router.NewRouter(h)

	// 5. Start Server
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