package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// AUTH HANDLERS
// POST /auth/register — create a new account, return JWT
// POST /auth/login    — verify credentials, return JWT
// GET  /auth/me       — return current user profile (protected)
// ─────────────────────────────────────────────────────────────────────────────

// handleRegister creates a new user account and returns a JWT.
// POST /auth/register
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body", nil)
		return
	}

	// Validate inputs — pure function, no DB call
	if errs := ValidateRegister(req.Email, req.Name, req.Password); errs != nil {
		respondError(w, http.StatusUnprocessableEntity, "validation failed", errs)
		return
	}

	// Hash the password before storing
	hash, err := HashPassword(req.Password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not hash password", nil)
		return
	}

	// Persist the user
	user, err := s.users.CreateUser(r.Context(), strings.ToLower(req.Email), req.Name, hash)
	if err != nil {
		// Email already taken
		respondError(w, http.StatusConflict, err.Error(), nil)
		return
	}

	// Issue a JWT
	token, err := GenerateJWT(user.ID, s.jwtSecret)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not generate token", nil)
		return
	}

	respondJSON(w, http.StatusCreated, AuthResponse{Token: token, User: user})
}

// handleLogin verifies credentials and returns a JWT.
// POST /auth/login
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body", nil)
		return
	}

	if strings.TrimSpace(req.Email) == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "email and password are required", nil)
		return
	}

	// Look up the user
	user, found, err := s.users.GetUserByEmail(r.Context(), strings.ToLower(req.Email))
	if err != nil {
		respondError(w, http.StatusInternalServerError, "login failed", nil)
		return
	}

	// Generic error — don't reveal whether email exists or password is wrong
	if !found || !CheckPassword(user.PasswordHash, req.Password) {
		respondError(w, http.StatusUnauthorized, "invalid email or password", nil)
		return
	}

	token, err := GenerateJWT(user.ID, s.jwtSecret)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not generate token", nil)
		return
	}

	respondJSON(w, http.StatusOK, AuthResponse{Token: token, User: user})
}

// handleMe returns the current user's profile.
// GET /auth/me — protected by RequireAuth middleware
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r.Context())

	user, found, err := s.users.GetUserByID(r.Context(), userID)
	if err != nil || !found {
		respondError(w, http.StatusNotFound, "user not found", nil)
		return
	}

	respondJSON(w, http.StatusOK, user)
}
