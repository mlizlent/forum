package handlers

import (
	"database/sql"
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

	if err := h.toggleReaction(user.ID, postID, "post", dbReactionType); err != nil {
		log.Printf("error toggling reaction: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	referer := r.Referer()
	if referer != "" {
		http.Redirect(w, r, referer, http.StatusSeeOther)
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

	if err := h.toggleReaction(user.ID, commentID, "comment", dbReactionType); err != nil {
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

func (h *Handler) toggleReaction(userID, targetID int, targetType, reactionType string) error {
	var existingType string
	err := h.DB.QueryRow(`
		SELECT type
		FROM reactions
		WHERE user_id = ? AND target_id = ? AND target_type = ?
	`, userID, targetID, targetType).Scan(&existingType)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if existingType == reactionType {
		_, err = h.DB.Exec(`
			DELETE FROM reactions
			WHERE user_id = ? AND target_id = ? AND target_type = ?
		`, userID, targetID, targetType)
		return err
	}

	_, err = h.DB.Exec(`
		INSERT OR REPLACE INTO reactions (user_id, target_id, target_type, type)
		VALUES (?, ?, ?, ?)
	`, userID, targetID, targetType, reactionType)
	return err
}
