package services

import (
	"forum/internal/models"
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

type StubAuthService struct{}

func (s *StubAuthService) ValidateSession(token string) (*models.User, error) {
	return &models.User{ID: 1, Username: "stub_user"}, nil
}

type StubPostService struct{}

type StubCommentService struct{}

type StubReactionService struct{}

func (s *StubReactionService) TogglePostReaction(userID, postID int, reactionType string) error {
	return nil
}

func (s *StubReactionService) ToggleCommentReaction(userID, commentID int, reactionType string) error {
	return nil
}
