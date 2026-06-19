package middleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoggingMiddleware(t *testing.T) {
	var buf bytes.Buffer

	log.SetOutput(&buf)

	mw := Logging()

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	logOutput := buf.String()

	if !strings.Contains(logOutput, "Started GET /test") {
		t.Errorf("missing start log")
	}

	if !strings.Contains(logOutput, "Completed GET /test") {
		t.Errorf("missing completion log")
	}
}