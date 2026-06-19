package services

import "testing"

func TestStubReactionService_TogglePostReaction(t *testing.T) {
	s := &StubReactionService{}

	if err := s.TogglePostReaction(1, 1, "upvote"); err != nil {
		t.Errorf("TogglePostReaction returned error: %v", err)
	}
}

func TestStubReactionService_ToggleCommentReaction(t *testing.T) {
	s := &StubReactionService{}

	if err := s.ToggleCommentReaction(1, 1, "downvote"); err != nil {
		t.Errorf("ToggleCommentReaction returned error: %v", err)
	}
}