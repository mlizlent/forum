package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"forum/internal/middleware"
	"forum/internal/models"
)

func TestFormatEAT(t *testing.T) {
	utc := time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC)

	got := formatEAT(utc, "15:04")
	want := "15:00" // EAT is UTC+3

	if got != want {
		t.Errorf("formatEAT() = %q, want %q", got, want)
	}
}

func TestGetUser(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if u := h.GetUser(req); u != nil {
		t.Errorf("expected nil user, got %+v", u)
	}

	want := &models.User{ID: 1, Username: "alice"}
	ctx := context.WithValue(req.Context(), middleware.UserKey, want)
	req = req.WithContext(ctx)

	if got := h.GetUser(req); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestRequireMethod(t *testing.T) {
	h := &Handler{}

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()

	if h.RequireMethod(rec, req, http.MethodGet) {
		t.Error("expected RequireMethod to return false on mismatch")
	}
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}