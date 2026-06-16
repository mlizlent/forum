package handlers

import (
	"errors"
	"forum/internal/models"
	"forum/internal/services"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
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
	Templates       *template.Template
}

type PageData struct {
	Title       string
	CurrentUser *models.User
	ActiveFeed  string
	Categories  []string
	Page        string
	FeedTitle   string
	Posts       []models.Post
}

func NewHandler(auth services.AuthService, post services.PostService, comment services.CommentService, reaction services.ReactionService) *Handler {
	tmpl, err := template.ParseGlob(filepath.Join("templates", "*.html"))
	if err != nil {
		log.Fatalf("Error parsing templates: %v", err)
	}

	return &Handler{
		AuthService:     auth,
		PostService:     post,
		CommentService:  comment,
		ReactionService: reaction,
		Templates:       tmpl,
	}
}

func (h *Handler) Render(w http.ResponseWriter, r *http.Request, page string, data PageData) {
	data.Page = page
	data.CurrentUser = h.GetUser(r)
	// TODO: Fetch categories from service
	data.Categories = []string{"General", "Tech", "News"}

	err := h.Templates.ExecuteTemplate(w, "base", data)
	if err != nil {
		log.Printf("Error executing template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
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

func (h *Handler) HomeGET(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title:      "Home",
		ActiveFeed: "all",
		FeedTitle:  "All Posts",
		// In a real app, you would fetch posts from PostService
		Posts: []models.Post{
			{
				ID:           1,
				Title:        "Welcome to the Forum",
				Content:      "This is a stub post to verify template rendering.",
				AuthorName:   "Admin",
				Likes:        10,
				CommentCount: 2,
				Categories:   []string{"General", "Announcement"},
			},
		},
	}
	h.Render(w, r, "index", data)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Register Stub"))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Login Stub"))
}

func (h *Handler) PostGET(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Post Detail Stub"))
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Logout Stub"))
}

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create Post Stub"))
}

func (h *Handler) CreateCommentPOST(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create Comment Stub"))
}

func (h *Handler) ReactToPost(w http.ResponseWriter, r *http.Request) {
	h.TogglePostReaction(w, r)
}

func (h *Handler) ReactToComment(w http.ResponseWriter, r *http.Request) {
	h.ToggleCommentReaction(w, r)
}

func RenderError(w http.ResponseWriter, r *http.Request, message string, status int) {
	http.Error(w, message, status)
}
