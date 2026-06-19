package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"forum/internal/handlers"
)

func TestRouter_StaticFileNotFound(t *testing.T) {
	h := &handlers.Handler{}
	router := NewRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/static/missing.css", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /static/missing.css: got status %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestRouter_MethodNotAllowedOnHome(t *testing.T) {
	h := &handlers.Handler{}
	router := NewRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /: got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}