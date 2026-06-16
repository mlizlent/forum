package handlers

import (
	"database/sql"
	"errors"
	"forum/internal/middleware"
	"forum/internal/models"
	"forum/internal/services"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/uuid"
	"golang.org/x/crypto/bcrypt"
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
	Title       string
	CurrentUser *models.User
	ActiveFeed  string
	Categories  []string
	Page        string
	FeedTitle   string
	Posts       []models.Post
}

func NewHandler(db *sql.DB, auth services.AuthService, post services.PostService, comment services.CommentService, reaction services.ReactionService) *Handler {
	tmpl, err := template.ParseGlob(filepath.Join("templates", "*.html"))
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
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
	})
}

func (h *Handler) userExistsByEmail(email string) (bool, error) {
	var id int
	err := h.DB.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (h *Handler) userExistsByUsername(username string) (bool, error) {
	var id int
	err := h.DB.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (h *Handler) createUser(email, username, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = h.DB.Exec(
		"INSERT INTO users (email, username, password) VALUES (?, ?, ?)",
		email,
		username,
		string(hashedPassword),
	)
	return err
}

func (h *Handler) getUserByEmail(email string) (*models.User, error) {
	user := &models.User{}
	err := h.DB.QueryRow("SELECT id, email, username, password, created_at FROM users WHERE email = ?", email).
		Scan(&user.ID, &user.Email, &user.Username, &user.Password, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (h *Handler) createSession(userID int) (*models.Session, error) {
	token, err := uuid.NewV4()
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().Add(24 * time.Hour)

	result, err := h.DB.Exec(
		"INSERT INTO sessions (user_id, token, expires_at) VALUES (?, ?, ?)",
		userID,
		token.String(),
		expiresAt,
	)
	if err != nil {
		return nil, err
	}

	sessionID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.Session{
		ID:        int(sessionID),
		Token:     token.String(),
		UserID:    userID,
		ExpiresAt: expiresAt,
	}, nil
}

func (h *Handler) deleteSessionByToken(token string) error {
	_, err := h.DB.Exec("DELETE FROM sessions WHERE token = ?", token)
	return err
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
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := strings.TrimSpace(r.FormValue("password"))
	confirmPassword := strings.TrimSpace(r.FormValue("confirm_password"))

	if email == "" || username == "" || password == "" || confirmPassword == "" {
		http.Error(w, "email, username and password are required", http.StatusBadRequest)
		return
	}

	if password != confirmPassword {
		http.Error(w, "passwords do not match", http.StatusBadRequest)
		return
	}

	emailTaken, err := h.userExistsByEmail(email)
	if err != nil {
		log.Printf("error checking email existence: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if emailTaken {
		http.Error(w, "email already taken", http.StatusBadRequest)
		return
	}

	usernameTaken, err := h.userExistsByUsername(username)
	if err != nil {
		log.Printf("error checking username existence: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if usernameTaken {
		http.Error(w, "username already taken", http.StatusBadRequest)
		return
	}

	if err := h.createUser(email, username, password); err != nil {
		log.Printf("error creating user: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if email == "" || password == "" {
		http.Error(w, "email and password are required", http.StatusBadRequest)
		return
	}

	user, err := h.getUserByEmail(email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		log.Printf("error fetching user: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	session, err := h.createSession(user.ID)
	if err != nil {
		log.Printf("error creating session: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.SetSessionCookie(w, session)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) PostGET(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Post Detail Stub"))
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil {
		h.deleteSessionByToken(cookie.Value)
	}
	h.SetSessionCookie(w, nil)
	http.Redirect(w, r, "/", http.StatusSeeOther)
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
