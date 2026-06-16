package services

import (
	"database/sql"
	"errors"
	"forum/internal/models"
	"time"
)

type AuthService interface {
	ValidateSession(token string) (*models.User, error)
}

type PostService interface {
	// Add methods as needed
}

type CommentService interface {
	// Add methods as needed
}

type ReactionService interface {
	TogglePostReaction(userID, postID int, reactionType string) error
	ToggleCommentReaction(userID, commentID int, reactionType string) error
}

type DBAuthService struct {
	DB *sql.DB
}

func (s *DBAuthService) ValidateSession(token string) (*models.User, error) {
	var user models.User
	var expiresAt time.Time
	err := s.DB.QueryRow(`
		SELECT u.id, u.email, u.username, u.password, u.created_at, s.expires_at
		FROM sessions s
		JOIN users u ON s.user_id = u.id
		WHERE s.token = ?
	`, token).
		Scan(&user.ID, &user.Email, &user.Username, &user.Password, &user.CreatedAt, &expiresAt)
	if err != nil {
		return nil, err
	}
	if time.Now().After(expiresAt) {
		return nil, errors.New("session expired")
	}
	return &user, nil
}

type StubAuthService struct{}

type StubPostService struct{}

type StubCommentService struct{}

type StubReactionService struct{}

func (s *StubReactionService) TogglePostReaction(userID, postID int, reactionType string) error {
	return nil
}

func (s *StubReactionService) ToggleCommentReaction(userID, commentID int, reactionType string) error {
	return nil
}
