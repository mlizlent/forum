package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSetAndGetSessionCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	SetSessionCookie(rec, "abc123", time.Now().Add(time.Hour))

	req := &http.Request{Header: http.Header{"Cookie": rec.Header()["Set-Cookie"]}}

	token, err := GetSessionToken(req)
	if err != nil {
		t.Fatalf("GetSessionToken returned error: %v", err)
	}
	if token != "abc123" {
		t.Errorf("got token %q, want %q", token, "abc123")
	}
}

func TestGetSessionToken_NoCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	if _, err := GetSessionToken(req); err == nil {
		t.Error("expected error when no session cookie is set, got nil")
	}
}

func TestClearSessionCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	ClearSessionCookie(rec)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != "" || cookies[0].MaxAge != -1 {
		t.Errorf("ClearSessionCookie did not produce an expiring empty cookie: %+v", cookies)
	}
}