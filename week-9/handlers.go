package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// ─────────────────────────────────────────────────────────────────────────────
// NEWS HANDLERS
// All handlers in this file are protected by RequireAuth middleware.
// ─────────────────────────────────────────────────────────────────────────────

// handleFetchNews calls the external NewsAPI, stores results in MySQL,
// and returns them to the caller.
// GET /news/fetch?keyword=&language=&from=&to=&page=&page_size=
func (s *Server) handleFetchNews(w http.ResponseWriter, r *http.Request) {
	f := parseNewsFilter(r)

	// Call NewsAPI
	articles, err := s.news.FetchArticles(r.Context(), f)
	if err != nil {
		respondError(w, http.StatusBadGateway, "could not fetch news: "+err.Error(), nil)
		return
	}

	// Persist to MySQL (INSERT IGNORE — safe to call multiple times)
	if err := s.articles.UpsertArticles(r.Context(), articles); err != nil {
		// Non-fatal — return the articles even if storage fails
		respondError(w, http.StatusInternalServerError, "could not store articles: "+err.Error(), nil)
		return
	}

	respondJSON(w, http.StatusOK, paginate(articles, len(articles), f.Page, f.PageSize))
}

// handleListNews returns articles already stored in MySQL with filtering.
// GET /news?keyword=&language=&from=&to=&page=&page_size=
func (s *Server) handleListNews(w http.ResponseWriter, r *http.Request) {
	f := parseNewsFilter(r)

	articles, total, err := s.articles.ListArticles(r.Context(), f)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not list articles", nil)
		return
	}

	respondJSON(w, http.StatusOK, paginate(articles, total, f.Page, f.PageSize))
}

// ─────────────────────────────────────────────────────────────────────────────
// FAVORITE HANDLERS
// ─────────────────────────────────────────────────────────────────────────────

// handleSaveFavorite saves an article to the user's favorites.
// POST /favorites
// Body: {"article_id": 42}
func (s *Server) handleSaveFavorite(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r.Context())

	var body struct {
		ArticleID int `json:"article_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ArticleID == 0 {
		respondError(w, http.StatusBadRequest, "article_id is required", nil)
		return
	}

	fav, err := s.favorites.SaveFavorite(r.Context(), userID, body.ArticleID)
	if err != nil {
		respondError(w, http.StatusConflict, err.Error(), nil)
		return
	}

	respondJSON(w, http.StatusCreated, fav)
}

// handleGetFavorite returns one saved article by favorite ID.
// GET /favorites/{id}
func (s *Server) handleGetFavorite(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r.Context())
	favID, err := parseIntParam(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid favorite ID", nil)
		return
	}

	fav, found, err := s.favorites.GetFavorite(r.Context(), userID, favID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not fetch favorite", nil)
		return
	}
	if !found {
		respondError(w, http.StatusNotFound, "favorite not found", nil)
		return
	}

	respondJSON(w, http.StatusOK, fav)
}

// handleListFavorites returns a paginated list of the user's saved articles.
// GET /favorites?page=&page_size=
func (s *Server) handleListFavorites(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r.Context())
	page := queryInt(r, "page", 1)
	pageSize := queryInt(r, "page_size", 20)

	favs, total, err := s.favorites.ListFavorites(r.Context(), userID, page, pageSize)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not list favorites", nil)
		return
	}

	respondJSON(w, http.StatusOK, paginate(favs, total, page, pageSize))
}

// handleDeleteFavorite removes a saved article.
// DELETE /favorites/{id}
func (s *Server) handleDeleteFavorite(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r.Context())
	favID, err := parseIntParam(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid favorite ID", nil)
		return
	}

	if err := s.favorites.DeleteFavorite(r.Context(), userID, favID); err != nil {
		respondError(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	w.WriteHeader(http.StatusNoContent) // 204 — success, no body
}

// ─────────────────────────────────────────────────────────────────────────────
// ROUTER
// ─────────────────────────────────────────────────────────────────────────────

// Router builds and returns the fully configured chi router.
// The route tree makes the public/protected split immediately visible.
func (s *Server) Router() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)    // logs every request: method, path, status, latency
	r.Use(middleware.Recoverer) // catches panics so the server keeps running

	// ── Public routes — no auth required ─────────────────────────────────
	r.Post("/auth/register", s.handleRegister)
	r.Post("/auth/login", s.handleLogin)
	r.Get("/health", s.handleHealth)
	r.Get("/docs", handleSwaggerDocs)
	r.Get("/docs/openapi.json", handleOpenAPISpec)

	// ── Protected routes — RequireAuth middleware applied ─────────────────
	r.Group(func(r chi.Router) {
		r.Use(s.RequireAuth)

		// Auth: current user profile
		r.Get("/auth/me", s.handleMe)

		// News: fetch from external API and list from DB
		r.Get("/news/fetch", s.handleFetchNews)
		r.Get("/news", s.handleListNews)

		// Favorites: full CRUD
		r.Post("/favorites", s.handleSaveFavorite)
		r.Get("/favorites", s.handleListFavorites)
		r.Get("/favorites/{id}", s.handleGetFavorite)
		r.Delete("/favorites/{id}", s.handleDeleteFavorite)
	})

	return r
}

// handleHealth returns 200 OK for container health checks.
// GET /health
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "newsapi-backend",
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// SHARED HELPERS
// ─────────────────────────────────────────────────────────────────────────────

// respondJSON writes v as a JSON response with the given HTTP status.
func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// respondError writes a standard ErrorResponse JSON body.
func respondError(w http.ResponseWriter, status int, message string, details map[string]string) {
	respondJSON(w, status, ErrorResponse{Error: message, Details: details})
}

// paginate wraps data with pagination metadata.
func paginate(data interface{}, total, page, pageSize int) PaginatedResponse {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	totalPages := total / pageSize
	if total%pageSize != 0 {
		totalPages++
	}
	return PaginatedResponse{
		Data: data, Page: page, PageSize: pageSize,
		TotalCount: total, TotalPages: totalPages,
	}
}

// parseNewsFilter reads all filter query parameters from the request.
func parseNewsFilter(r *http.Request) NewsFilter {
	f := NewsFilter{
		Keyword:  r.URL.Query().Get("keyword"),
		Language: r.URL.Query().Get("language"),
		Page:     queryInt(r, "page", 1),
		PageSize: queryInt(r, "page_size", 20),
	}
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := time.Parse("2006-01-02", fromStr); err == nil {
			f.From = t
		}
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := time.Parse("2006-01-02", toStr); err == nil {
			f.To = t.Add(24*time.Hour - time.Second) // end of the day
		}
	}
	return f
}

// parseIntParam reads a chi URL parameter and converts it to int.
func parseIntParam(r *http.Request, param string) (int, error) {
	raw := chi.URLParam(r, param)
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, err
	}
	return n, nil
}

// queryInt reads an integer query parameter with a fallback default.
func queryInt(r *http.Request, key string, def int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return def
	}
	return n
}
