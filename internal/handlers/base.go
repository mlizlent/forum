package handlers

import (
	"database/sql"
	"errors"
	"fmt"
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
	posts, err := h.getAllPosts()
	if err != nil {
		log.Printf("error fetching posts: %v", err)
		posts = []models.Post{}
	}

	data := PageData{
		Title:      "Home",
		ActiveFeed: "all",
		FeedTitle:  "All Posts",
		Posts:      posts,
	}
	h.Render(w, r, "index", data)
}

func (h *Handler) getAllPosts() ([]models.Post, error) {
	rows, err := h.DB.Query(`
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username, 
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM comments WHERE post_id = p.id), 0) as comments
		FROM posts p
		JOIN users u ON p.user_id = u.id
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt,
			&post.AuthorName, &post.Likes, &post.CommentCount)
		if err != nil {
			return nil, err
		}
		post.Categories = []string{"General"}
		posts = append(posts, post)
	}
	return posts, rows.Err()
}

func (h *Handler) getPostByID(postID int) (*models.Post, error) {
	var post models.Post

	err := h.DB.QueryRow(`
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM comments WHERE post_id = p.id), 0) as comments
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?
	`, postID).Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt,
		&post.AuthorName, &post.Likes, &post.CommentCount)
	if err != nil {
		return nil, err
	}
	post.Categories = []string{"General"}
	return &post, nil
}

func (h *Handler) createPost(userID int, title, content string) (*models.Post, error) {
	result, err := h.DB.Exec(
		"INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)",
		userID, title, content,
	)
	if err != nil {
		return nil, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return h.getPostByID(int(postID))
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

func (h *Handler) CreatePostGET(w http.ResponseWriter, r *http.Request) {
	data := PageData{Title: "Create Post"}
	h.Render(w, r, "create_post", data)
}

func (h *Handler) CreatePostPOST(w http.ResponseWriter, r *http.Request) {
	user := h.GetUser(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))

	if title == "" || content == "" {
		http.Error(w, "title and content are required", http.StatusBadRequest)
		return
	}

	post, err := h.createPost(user.ID, title, content)
	if err != nil {
		log.Printf("error creating post: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+fmt.Sprintf("%d", post.ID), http.StatusSeeOther)
}

func (h *Handler) PostGET(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	var postID int
	_, err := fmt.Sscanf(parts[2], "%d", &postID)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.getPostByID(postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		log.Printf("error fetching post: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	comments, err := h.getPostComments(postID)
	if err != nil {
		log.Printf("error fetching comments: %v", err)
		comments = []map[string]interface{}{}
	}

	data := PageData{
		Title: post.Title,
		Posts: []models.Post{*post},
	}
	data.Page = "post_detail"
	data.CurrentUser = h.GetUser(r)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.Templates.ExecuteTemplate(w, "post_detail", map[string]interface{}{
		"Post":     post,
		"Comments": comments,
		"User":     data.CurrentUser,
	})
}

func (h *Handler) getPostComments(postID int) ([]map[string]interface{}, error) {
	rows, err := h.DB.Query(`
		SELECT c.id, c.user_id, c.content, c.created_at, u.username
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
		var content, username string
		var createdAt time.Time
		err := rows.Scan(&id, &userID, &content, &createdAt, &username)
		if err != nil {
			return nil, err
		}
		comments = append(comments, map[string]interface{}{
			"ID":        id,
			"UserID":    userID,
			"Content":   content,
			"Username":  username,
			"CreatedAt": createdAt,
		})
	}
	return comments, rows.Err()
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil {
		h.deleteSessionByToken(cookie.Value)
	}
	h.SetSessionCookie(w, nil)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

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

	http.Redirect(w, r, "/post/"+fmt.Sprintf("%d", postID), http.StatusSeeOther)
}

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

func (h *Handler) ProfileGET(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	var userID int
	_, err := fmt.Sscanf(parts[2], "%d", &userID)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var username string
	var email string
	var createdAt time.Time
	err = h.DB.QueryRow("SELECT id, username, email, created_at FROM users WHERE id = ?", userID).Scan(&userID, &username, &email, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		log.Printf("error fetching user: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	userPosts, err := h.getUserPosts(userID)
	if err != nil {
		log.Printf("error fetching user posts: %v", err)
		userPosts = []models.Post{}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.Templates.ExecuteTemplate(w, "profile", map[string]interface{}{
		"ProfileUser": map[string]interface{}{
			"Username":       username,
			"Email":          email,
			"ProfilePicture": "",
		},
		"Posts": userPosts,
		"User":  h.GetUser(r),
	})
}

func (h *Handler) getUserPosts(userID int) ([]models.Post, error) {
	rows, err := h.DB.Query(`
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM comments WHERE post_id = p.id), 0) as comments
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt,
			&post.AuthorName, &post.Likes, &post.CommentCount)
		if err != nil {
			return nil, err
		}
		post.Categories = []string{"General"}
		posts = append(posts, post)
	}
	return posts, rows.Err()
}

func RenderError(w http.ResponseWriter, r *http.Request, message string, status int) {
	http.Error(w, message, status)
}
