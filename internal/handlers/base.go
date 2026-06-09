package handlers

import (
	"errors"
	"forum/internal/models"
	"forum/internal/services"
	"net/http"
	"time"
)

var (
	ErrUnauthorized     = errors.New("unauthorized")
	ErrMethodNotAllowed = errors.New("method not allowed")
)

type Handler struct {
	AuthService     services.AuthService
	PostService     services.PostService
	CommentService  services.CommentService
	ReactionService services.ReactionService
}

func (h *Handler) Authenticate(r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return nil, ErrUnauthorized
	}
	user, err := h.AuthService.ValidateSession(cookie.Value)
	if err != nil {
		return nil, ErrUnauthorized
	}
	return user, nil
}

func (h *Handler) GetUser(r *http.Request) *models.User {
	user, _ := h.Authenticate(r)
	return user
}

func (h *Handler) RequireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		RenderError(w, r, "Method Not Allowed", http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func (h *Handler) SetSessionCookie(w http.ResponseWriter, session *models.Session) {
	if session == nil {
		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    "",
			Path:     "/",
			Expires:  time.Unix(0, 0),
			HttpOnly: true,
		})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    session.ID,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
	})
}
