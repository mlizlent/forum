package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"forum/internal/middleware"
	"forum/internal/models"
)

func withUser(req *http.Request, u *models.User) *http.Request {
	ctx := context.WithValue(req.Context(), middleware.UserKey, u)
	return req.WithContext(ctx)
}

func TestCreateCommentPOST_Unauthorized(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodPost, "/post/1/comment", nil)
	rec := httptest.NewRecorder()

	h.CreateCommentPOST(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestCreateCommentPOST_InvalidPostID(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodPost, "/post/abc/comment", nil)
	req = withUser(req, &models.User{ID: 1})
	rec := httptest.NewRecorder()

	h.CreateCommentPOST(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestCreateCommentPOST_EmptyContent(t *testing.T) {
	h := &Handler{}

	form := url.Values{"content": {"   "}}
	req := httptest.NewRequest(http.MethodPost, "/post/1/comment", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req = withUser(req, &models.User{ID: 1})
	rec := httptest.NewRecorder()

	h.CreateCommentPOST(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}