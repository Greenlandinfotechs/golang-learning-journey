package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// INTEGRATION TESTS — HTTP handlers via httptest, MockStore, no real MySQL
// ─────────────────────────────────────────────────────────────────────────────

// testBackgroundCtx returns a plain background context for tests.
func testBackgroundCtx() context.Context { return context.Background() }

// newTestServer creates a Server with a fresh MockStore and a fixed JWT secret.
func newTestServer() (*Server, *MockStore) {
	mock := &MockStore{}
	s := NewServer(mock, mock, mock, nil, "test-secret")
	return s, mock
}

// authHeader builds an Authorization header for the given userID.
func authHeader(t *testing.T, userID int) string {
	t.Helper()
	tok, err := GenerateJWT(userID, "test-secret")
	if err != nil {
		t.Fatalf("could not generate test JWT: %v", err)
	}
	return "Bearer " + tok
}

// postJSON builds a POST request with a JSON body.
func postJSON(path string, body interface{}) *http.Request {
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	r.Header.Set("Content-Type", "application/json")
	return r
}

// ── POST /auth/register ───────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	s, _ := newTestServer()
	req := postJSON("/auth/register", map[string]string{
		"email": "test@example.com", "name": "Emmanuel", "password": "password123",
	})
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("register = %d, want 201", rr.Code)
	}
	var resp AuthResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Token == "" {
		t.Error("register should return a JWT token")
	}
	if resp.User.Email != "test@example.com" {
		t.Errorf("user email = %q, want test@example.com", resp.User.Email)
	}
}

func TestRegister_MissingFields(t *testing.T) {
	s, _ := newTestServer()
	req := postJSON("/auth/register", map[string]string{"email": ""})
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("empty register = %d, want 422", rr.Code)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	s, mock := newTestServer()
	// Pre-seed a user with that email
	mock.CreateUser(testBackgroundCtx(), "taken@example.com", "Existing", "hash")
	mock.CreateUserErr = nil // reset so next call triggers duplicate detection
	// The mock returns "duplicate email" when email already exists
	req := postJSON("/auth/register", map[string]string{
		"email": "taken@example.com", "name": "New", "password": "password123",
	})
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("duplicate email = %d, want 409", rr.Code)
	}
}

// ── POST /auth/login ──────────────────────────────────────────────────────────

func TestLogin_Success(t *testing.T) {
	s, mock := newTestServer()
	// Register a user first so login can find them
	hash, _ := HashPassword("password123")
	mock.Users = append(mock.Users, User{
		ID: 1, Email: "user@example.com", Name: "Emmanuel",
		PasswordHash: hash, CreatedAt: time.Now(),
	})

	req := postJSON("/auth/login", map[string]string{
		"email": "user@example.com", "password": "password123",
	})
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("login = %d, want 200\nbody: %s", rr.Code, rr.Body.String())
	}
	var resp AuthResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Token == "" {
		t.Error("login should return a JWT token")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	s, mock := newTestServer()
	hash, _ := HashPassword("correctpassword")
	mock.Users = append(mock.Users, User{
		ID: 1, Email: "user@example.com", PasswordHash: hash,
	})

	req := postJSON("/auth/login", map[string]string{
		"email": "user@example.com", "password": "wrongpassword",
	})
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("wrong password = %d, want 401", rr.Code)
	}
}

// ── GET /auth/me ──────────────────────────────────────────────────────────────

func TestGetMe_Authenticated(t *testing.T) {
	s, mock := newTestServer()
	mock.Users = append(mock.Users, User{
		ID: 1, Email: "user@example.com", Name: "Emmanuel",
	})

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", authHeader(t, 1))
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("GET /auth/me = %d, want 200", rr.Code)
	}
	var user User
	json.NewDecoder(rr.Body).Decode(&user)
	if user.Email != "user@example.com" {
		t.Errorf("user email = %q, want user@example.com", user.Email)
	}
}

func TestGetMe_Unauthenticated(t *testing.T) {
	s, _ := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("unauthenticated /auth/me = %d, want 401", rr.Code)
	}
}

// ── GET /news ─────────────────────────────────────────────────────────────────

func TestListNews_Authenticated(t *testing.T) {
	s, mock := newTestServer()
	mock.Articles = []Article{
		{ID: 1, Title: "Go 1.22 Released", Language: "en", PublishedAt: time.Now()},
		{ID: 2, Title: "Python vs Go", Language: "en", PublishedAt: time.Now()},
	}

	req := httptest.NewRequest(http.MethodGet, "/news", nil)
	req.Header.Set("Authorization", authHeader(t, 1))
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("GET /news = %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var resp PaginatedResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.TotalCount != 2 {
		t.Errorf("total_count = %d, want 2", resp.TotalCount)
	}
}

func TestListNews_FilterByLanguage(t *testing.T) {
	s, mock := newTestServer()
	mock.Articles = []Article{
		{ID: 1, Title: "English Article", Language: "en", PublishedAt: time.Now()},
		{ID: 2, Title: "French Article", Language: "fr", PublishedAt: time.Now()},
	}

	req := httptest.NewRequest(http.MethodGet, "/news?language=fr", nil)
	req.Header.Set("Authorization", authHeader(t, 1))
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	var resp PaginatedResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.TotalCount != 1 {
		t.Errorf("filter language=fr: total_count = %d, want 1", resp.TotalCount)
	}
}

func TestListNews_Unauthenticated(t *testing.T) {
	s, _ := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/news", nil)
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("unauthenticated /news = %d, want 401", rr.Code)
	}
}

// ── POST /favorites ───────────────────────────────────────────────────────────

func TestSaveFavorite_Success(t *testing.T) {
	s, mock := newTestServer()
	mock.Articles = []Article{{ID: 5, Title: "My Article", PublishedAt: time.Now()}}

	req := postJSON("/favorites", map[string]int{"article_id": 5})
	req.Header.Set("Authorization", authHeader(t, 1))
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("save favorite = %d, want 201\nbody: %s", rr.Code, rr.Body.String())
	}
	var fav Favorite
	json.NewDecoder(rr.Body).Decode(&fav)
	if fav.ArticleID != 5 {
		t.Errorf("favorite article_id = %d, want 5", fav.ArticleID)
	}
}

func TestSaveFavorite_MissingArticleID(t *testing.T) {
	s, _ := newTestServer()
	req := postJSON("/favorites", map[string]int{"article_id": 0})
	req.Header.Set("Authorization", authHeader(t, 1))
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("missing article_id = %d, want 400", rr.Code)
	}
}

// ── GET /favorites ────────────────────────────────────────────────────────────

func TestListFavorites_ReturnsOnlyUsersFavorites(t *testing.T) {
	s, mock := newTestServer()
	art := Article{ID: 1, Title: "Article", PublishedAt: time.Now()}
	mock.Articles = []Article{art}
	// User 1 has one favorite, user 2 has one
	mock.Favorites = []Favorite{
		{ID: 1, UserID: 1, ArticleID: 1, Article: &art},
		{ID: 2, UserID: 2, ArticleID: 1, Article: &art},
	}

	req := httptest.NewRequest(http.MethodGet, "/favorites", nil)
	req.Header.Set("Authorization", authHeader(t, 1)) // logged in as user 1
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	var resp PaginatedResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.TotalCount != 1 {
		t.Errorf("list favorites for user 1: total = %d, want 1", resp.TotalCount)
	}
}

// ── DELETE /favorites/{id} ────────────────────────────────────────────────────

func TestDeleteFavorite_Success(t *testing.T) {
	s, mock := newTestServer()
	art := Article{ID: 1, Title: "Test", PublishedAt: time.Now()}
	mock.Articles = []Article{art}
	mock.Favorites = []Favorite{{ID: 3, UserID: 1, ArticleID: 1, Article: &art}}

	req := httptest.NewRequest(http.MethodDelete, "/favorites/3", nil)
	req.Header.Set("Authorization", authHeader(t, 1))
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("delete favorite = %d, want 204", rr.Code)
	}
}

// ── GET /health ───────────────────────────────────────────────────────────────

func TestHealthCheck(t *testing.T) {
	s, _ := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("health = %d, want 200", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "ok") {
		t.Error("health response should contain 'ok'")
	}
}

// ── GET /docs ─────────────────────────────────────────────────────────────────

func TestSwaggerDocs(t *testing.T) {
	s, _ := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/docs", nil)
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("docs = %d, want 200", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "openapi") {
		t.Error("docs should contain OpenAPI spec")
	}
}
