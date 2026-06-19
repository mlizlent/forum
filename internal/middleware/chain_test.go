package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChain(t *testing.T) {
	called := false

	handler := Chain(
		func(w http.ResponseWriter, r *http.Request) {
			called = true
			w.WriteHeader(http.StatusOK)
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	handler(rr, req)

	if !called {
		t.Error("handler not called")
	}
}

func TestMethod_AllowsCorrectMethod(t *testing.T) {
	handler := Chain(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
		Method(http.MethodGet),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected %d got %d",
			http.StatusOK,
			rr.Code,
		)
	}
}

func TestMethod_RejectsWrongMethod(t *testing.T) {
	handler := Chain(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
		Method(http.MethodPost),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	handler(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected %d got %d",
			http.StatusMethodNotAllowed,
			rr.Code,
		)
	}
}