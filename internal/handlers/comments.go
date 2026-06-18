package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

func (h *Handler) CreateCommentPOST(w http.ResponseWriter, r *http.Request) {
	user := h.GetUser(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	var postID int
	_, err := fmt.Sscanf(parts[2], "%d", &postID)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		http.Error(w, "comment content is required", http.StatusBadRequest)
		return
	}

	_, err = h.DB.Exec(
		"INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)",
		postID, user.ID, content,
	)
	if err != nil {
		log.Printf("error creating comment: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	redirectTo := strings.TrimSpace(r.FormValue("redirect"))
	if redirectTo == "" || !strings.HasPrefix(redirectTo, "/") || strings.HasPrefix(redirectTo, "//") {
		redirectTo = "/post/" + fmt.Sprintf("%d", postID)
	}

	http.Redirect(w, r, redirectTo, http.StatusSeeOther)
}

func (h *Handler) getPostComments(postID int) ([]map[string]interface{}, error) {
	rows, err := h.DB.Query(`
		SELECT c.id, c.user_id, c.content, c.created_at, u.username,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = c.id AND target_type = 'comment' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = c.id AND target_type = 'comment' AND type = 'dislike'), 0) as dislikes
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []map[string]interface{}
	for rows.Next() {
		var id, userID int
		var likes, dislikes int
		var content, username string
		var createdAt time.Time
		err := rows.Scan(&id, &userID, &content, &createdAt, &username, &likes, &dislikes)
		if err != nil {
			return nil, err
		}
		comments = append(comments, map[string]interface{}{
			"ID":         id,
			"UserID":     userID,
			"Content":    content,
			"Username":   username,
			"AuthorName": username,
			"Likes":      likes,
			"Dislikes":   dislikes,
			"CreatedAt":  createdAt,
		})
	}
	return comments, rows.Err()
}
