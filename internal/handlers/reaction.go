package handlers

import (
	"net/http"
	"strconv"
)

// TogglePostReaction handles liking or disliking a post.
func (h *Handler) TogglePostReaction(w http.ResponseWriter, r *http.Request) {
	if !h.RequireMethod(w, r, http.MethodPost) {
		return
	}

	user, err := h.Authenticate(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	postIDStr := r.FormValue("post_id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		RenderError(w, r, "Invalid Post ID", http.StatusBadRequest)
		return
	}

	reactionType := r.FormValue("type") // "like" or "dislike"
	if reactionType != "like" && reactionType != "dislike" {
		RenderError(w, r, "Invalid Reaction Type", http.StatusBadRequest)
		return
	}

	err = h.ReactionService.TogglePostReaction(user.ID, postID, reactionType)
	if err != nil {
		RenderError(w, r, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Redirect back to the post or home page
	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

// ToggleCommentReaction handles liking or disliking a comment.
func (h *Handler) ToggleCommentReaction(w http.ResponseWriter, r *http.Request) {
	if !h.RequireMethod(w, r, http.MethodPost) {
		return
	}

	user, err := h.Authenticate(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	commentIDStr := r.FormValue("comment_id")
	commentID, err := strconv.Atoi(commentIDStr)
	if err != nil {
		RenderError(w, r, "Invalid Comment ID", http.StatusBadRequest)
		return
	}

	// "like" or "dislike"
	reactionType := r.FormValue("type")
	if reactionType != "like" && reactionType != "dislike" {
		RenderError(w, r, "Invalid Reaction Type", http.StatusBadRequest)
		return
	}

	err = h.ReactionService.ToggleCommentReaction(user.ID, commentID, reactionType)
	if err != nil {
		RenderError(w, r, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Redirect back to the post
	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}
