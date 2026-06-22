package handlers

import (
	"database/sql"
	"errors"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"time"

	"forum/internal/middleware"
	"forum/internal/models"
	"forum/internal/services"
)

var (
	ErrUnauthorized     = errors.New("unauthorized")
	ErrMethodNotAllowed = errors.New("method not allowed")
)

type Handler struct {
	DB              *sql.DB
	AuthService     services.AuthService
	PostService     services.PostService
	CommentService  services.CommentService
	ReactionService services.ReactionService
	Templates       *template.Template
}

type PageData struct {
	Title               string
	CurrentUser         *models.User
	ActiveFeed          string
	Categories          []string
	Page                string
	FeedTitle           string
	Posts               []models.Post
	Post                *models.Post
	Comments            []map[string]interface{}
	ProfileUser         map[string]interface{}
	LikedPosts          []models.Post
	RegistrationSuccess bool
	LoginError          bool
	RegisterError       string
}

func NewHandler(db *sql.DB, auth services.AuthService, post services.PostService, comment services.CommentService, reaction services.ReactionService) *Handler {
	funcs := template.FuncMap{
		"formatEAT": formatEAT,
	}

	tmpl, err := template.New("").Funcs(funcs).ParseGlob(filepath.Join("templates", "*.html"))
	if err != nil {
		log.Fatalf("Error parsing templates: %v", err)
	}

	return &Handler{
		DB:              db,
		AuthService:     auth,
		PostService:     post,
		CommentService:  comment,
		ReactionService: reaction,
		Templates:       tmpl,
	}
}

func formatEAT(t time.Time, layout string) string {
	loc, err := time.LoadLocation("Africa/Nairobi")
	if err != nil {
		loc = time.FixedZone("EAT", 3*60*60)
	}

	return t.In(loc).Format(layout)
}

func (h *Handler) Render(w http.ResponseWriter, r *http.Request, page string, data PageData) {
	data.Page = page
	data.CurrentUser = h.GetUser(r)
	data.Categories = h.getCategories()

	err := h.Templates.ExecuteTemplate(w, "base", data)
	if err != nil {
		log.Printf("Error executing template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (h *Handler) getCategories() []string {
	rows, err := h.DB.Query("SELECT name FROM categories ORDER BY id ASC")
	if err != nil {
		return []string{"General", "Technology", "Science", "Sports", "Entertainment", "Health", "Politics", "Education"}
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			continue
		}
		categories = append(categories, name)
	}

	if err := rows.Err(); err != nil || len(categories) == 0 {
		return []string{"General", "Technology", "Science", "Sports", "Entertainment", "Health", "Politics", "Education"}
	}

	return categories
}

func (h *Handler) GetUser(r *http.Request) *models.User {
	if user, ok := r.Context().Value(middleware.UserKey).(*models.User); ok {
		return user
	}
	return nil
}

func (h *Handler) RequireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		RenderError(w, r, "Method Not Allowed", http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func RenderError(w http.ResponseWriter, r *http.Request, message string, status int) {
	http.Error(w, message, status)
}
