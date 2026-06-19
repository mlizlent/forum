package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"forum/internal/models"
)

func TestPostGET_InvalidID(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodGet, "/post/abc", nil)
	rec := httptest.NewRecorder()

	h.PostGET(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestProfileGET_InvalidID(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodGet, "/profile/abc", nil)
	rec := httptest.NewRecorder()

	h.ProfileGET(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestCreatePostPOST_Unauthorized(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodPost, "/post/create", nil)
	rec := httptest.NewRecorder()

	h.CreatePostPOST(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestCreatePostPOST_MissingFields(t *testing.T) {
	h := &Handler{}

	form := url.Values{"title": {"Hello"}} // content/categories missing
	req := httptest.NewRequest(http.MethodPost, "/post/create", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req = withUser(req, &models.User{ID: 1})
	rec := httptest.NewRecorder()

	h.CreatePostPOST(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}