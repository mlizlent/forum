package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

// TogglePostReaction handles liking or disliking a post.
func (h *Handler) TogglePostReaction(w http.ResponseWriter, r *http.Request) {
	user := h.GetUser(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var postID int
	_, err := fmt.Sscanf(parts[2], "%d", &postID)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	reactionType := parts[3]
	if reactionType != "upvote" && reactionType != "downvote" {
		http.Error(w, "Invalid reaction type", http.StatusBadRequest)
		return
	}

	// Convert URL reaction type to database type
	dbReactionType := "like"
	if reactionType == "downvote" {
		dbReactionType = "dislike"
	}

	_, err = h.DB.Exec(`
		INSERT OR REPLACE INTO reactions (user_id, target_id, target_type, type)
		VALUES (?, ?, 'post', ?)
	`, user.ID, postID, dbReactionType)
	if err != nil {
		log.Printf("error toggling reaction: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+fmt.Sprintf("%d", postID), http.StatusSeeOther)
}

// ToggleCommentReaction handles liking or disliking a comment.
func (h *Handler) ToggleCommentReaction(w http.ResponseWriter, r *http.Request) {
	user := h.GetUser(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var commentID int
	_, err := fmt.Sscanf(parts[2], "%d", &commentID)
	if err != nil {
		http.Error(w, "Invalid comment ID", http.StatusBadRequest)
		return
	}

	reactionType := parts[3]
	if reactionType != "upvote" && reactionType != "downvote" {
		http.Error(w, "Invalid reaction type", http.StatusBadRequest)
		return
	}

	// Convert URL reaction type to database type
	dbReactionType := "like"
	if reactionType == "downvote" {
		dbReactionType = "dislike"
	}

	_, err = h.DB.Exec(`
		INSERT OR REPLACE INTO reactions (user_id, target_id, target_type, type)
		VALUES (?, ?, 'comment', ?)
	`, user.ID, commentID, dbReactionType)
	if err != nil {
		log.Printf("error toggling reaction: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// Redirect back to referring post
	referer := r.Referer()
	if referer != "" {
		http.Redirect(w, r, referer, http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
