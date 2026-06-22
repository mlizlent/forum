package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRegister_MissingFields(t *testing.T) {
	h := &Handler{}

	form := url.Values{"email": {"a@b.com"}} // username/password missing
	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Register(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusSeeOther)
	}

	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "register_error=missing_fields") || !strings.Contains(loc, "#register-modal") {
		t.Errorf("got location %q, want it to contain register_error=missing_fields and #register-modal", loc)
	}
}

func TestRegister_PasswordMismatch(t *testing.T) {
	h := &Handler{}

	form := url.Values{
		"email":            {"a@b.com"},
		"username":         {"alice"},
		"password":         {"secret1"},
		"confirm_password": {"secret2"},
	}
	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Register(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusSeeOther)
	}

	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "register_error=passwords_mismatch") || !strings.Contains(loc, "#register-modal") {
		t.Errorf("got location %q, want it to contain register_error=passwords_mismatch and #register-modal", loc)
	}
}

func TestLogin_MissingFields(t *testing.T) {
	h := &Handler{}

	form := url.Values{"email": {"a@b.com"}} // password missing
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}