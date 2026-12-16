package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPHandler_Root(t *testing.T) {
	h := NewHTTPHandler("delivery-service")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status: %d, want: %d", rec.Code, http.StatusOK)
	}

	wantBody := "Hello from delivery-service (using shared library)\n"
	if got := rec.Body.String(); got != wantBody {
		t.Errorf("got body: %q, want: %q", got, wantBody)
	}

	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("got content type: %q, want text/plain prefix", got)
	}
}

func TestHTTPHandler_ServiceNameInGreeting(t *testing.T) {
	h := NewHTTPHandler("custom-service")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	wantBody := "Hello from custom-service (using shared library)\n"
	if got := rec.Body.String(); got != wantBody {
		t.Errorf("got body: %q, want: %q", got, wantBody)
	}
}
