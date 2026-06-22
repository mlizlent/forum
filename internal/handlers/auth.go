package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"forum/internal/models"

	"github.com/gofrs/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.Render(w, r, "register", PageData{Title: "Register"})
		return
	}

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := strings.TrimSpace(r.FormValue("password"))
	confirmPassword := strings.TrimSpace(r.FormValue("confirm_password"))

	if email == "" || username == "" || password == "" || confirmPassword == "" {
		http.Redirect(w, r, "/?register_error=missing_fields#register-modal", http.StatusSeeOther)
		return
	}

	if password != confirmPassword {
		http.Redirect(w, r, "/?register_error=passwords_mismatch#register-modal", http.StatusSeeOther)
		return
	}

	emailTaken, err := h.userExistsByEmail(email)
	if err != nil {
		log.Printf("error checking email existence: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if emailTaken {
		http.Redirect(w, r, "/?register_error=email_taken#register-modal", http.StatusSeeOther)
		return
	}

	usernameTaken, err := h.userExistsByUsername(username)
	if err != nil {
		log.Printf("error checking username existence: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if usernameTaken {
		http.Redirect(w, r, "/?register_error=username_taken#register-modal", http.StatusSeeOther)
		return
	}

	if err := h.createUser(email, username, password); err != nil {
		log.Printf("error creating user: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/?registered=true#login-modal", http.StatusSeeOther)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.Render(w, r, "login", PageData{Title: "Login"})
		return
	}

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
			redirectToLoginError(w, r)
			return
		}
		log.Printf("error fetching user: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		redirectToLoginError(w, r)
		return
	}

	// invalidates any session that was active elsewhere.
	if err := h.invalidateSessionsForUser(user.ID); err != nil {
		log.Printf("error invalidating old sessions: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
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

func redirectToLoginError(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/?login_error=true#login-modal", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil {
		h.deleteSessionByToken(cookie.Value)
	}
	h.SetSessionCookie(w, nil)
	http.Redirect(w, r, "/", http.StatusSeeOther)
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

func (h *Handler) invalidateSessionsForUser(userID int) error {
	_, err := h.DB.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
	return err
}

func (h *Handler) deleteSessionByToken(token string) error {
	_, err := h.DB.Exec("DELETE FROM sessions WHERE token = ?", token)
	return err
}