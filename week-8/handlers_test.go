package main

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func TestRequireAuthRedirectsWhenNoSession(t *testing.T) {
	server := &Server{authStore: NewMemoryAuthStore()}
	r := chi.NewRouter()
	r.Use(server.requireAuth)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status %d, got %d", http.StatusSeeOther, rr.Code)
	}
	if got := rr.Header().Get("Location"); got != "/login" {
		t.Fatalf("expected redirect to /login, got %q", got)
	}
}

func TestRequireAuthAllowsAuthenticatedUser(t *testing.T) {
	server := &Server{authStore: NewMemoryAuthStore()}
	token, err := server.authStore.CreateSession(context.Background(), "alice")
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}

	r := chi.NewRouter()
	r.Use(server.requireAuth)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: token})
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestProfilePageShowsAuthenticatedUser(t *testing.T) {
	server := &Server{authStore: NewMemoryAuthStore(), logger: zap.NewNop()}
	if _, err := server.authStore.CreateUser(context.Background(), "alice", "s3cr3tP@ss", "Alice Example", "alice@example.com"); err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	token, err := server.authStore.CreateSession(context.Background(), "alice")
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}
	server.templates = &Templates{tmpl: template.Must(template.New("profile.html").Parse(`<html><body><h1>Profile</h1><p>{{.Username}}</p></body></html>`))}

	r := chi.NewRouter()
	r.Use(server.requireAuth)
	r.Get("/profile", server.handleProfile)

	req := httptest.NewRequest(http.MethodGet, "/profile", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: token})
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "alice") {
		t.Fatalf("expected profile page to include username, got %q", rr.Body.String())
	}
}
