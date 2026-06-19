package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"forum/internal/models"
)

func TestTogglePostReaction_Unauthorized(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodPost, "/post/1/upvote", nil)
	rec := httptest.NewRecorder()

	h.TogglePostReaction(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestTogglePostReaction_InvalidReactionType(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodPost, "/post/1/sidevote", nil)
	req = withUser(req, &models.User{ID: 1})
	rec := httptest.NewRecorder()

	h.TogglePostReaction(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestToggleCommentReaction_InvalidID(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodPost, "/comment/abc/upvote", nil)
	req = withUser(req, &models.User{ID: 1})
	rec := httptest.NewRecorder()

	h.ToggleCommentReaction(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestToggleCommentReaction_TooFewPathParts(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodPost, "/comment/1", nil)
	req = withUser(req, &models.User{ID: 1})
	rec := httptest.NewRecorder()

	h.ToggleCommentReaction(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}