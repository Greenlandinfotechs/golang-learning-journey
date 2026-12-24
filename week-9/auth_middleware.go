package main

import (
	"net/http"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// AUTH MIDDLEWARE
// Reads a Bearer token from the Authorization header, validates it,
// and injects the userID into the request context.
// ─────────────────────────────────────────────────────────────────────────────

// Server is the central struct that holds all dependencies.
// Defined here so middleware methods can access jwtSecret.
type Server struct {
	users     UserStore
	articles  ArticleStore
	favorites FavoriteStore
	news      *NewsClient
	jwtSecret string
}

// NewServer constructs a Server with all dependencies injected.
func NewServer(
	users UserStore,
	articles ArticleStore,
	favorites FavoriteStore,
	news *NewsClient,
	jwtSecret string,
) *Server {
	return &Server{
		users: users, articles: articles, favorites: favorites,
		news: news, jwtSecret: jwtSecret,
	}
}

// RequireAuth is a chi middleware that validates the JWT Bearer token.
// Unauthenticated requests receive 401 Unauthorized.
func (s *Server) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from "Authorization: Bearer <token>"
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondError(w, http.StatusUnauthorized, "authorization header required", nil)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			respondError(w, http.StatusUnauthorized, "authorization header must be 'Bearer <token>'", nil)
			return
		}

		tokenStr := parts[1]

		// Validate the JWT and extract userID
		userID, err := ParseJWT(tokenStr, s.jwtSecret)
		if err != nil {
			respondError(w, http.StatusUnauthorized, "invalid or expired token", nil)
			return
		}

		// Inject userID into context so handlers can read it
		ctx := withUserID(r.Context(), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
