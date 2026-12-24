package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// PASSWORD HASHING — stdlib crypto only
// Format stored: "hexSalt:hexSHA256(password+salt)"
// ─────────────────────────────────────────────────────────────────────────────

// HashPassword generates a random 16-byte salt and returns "salt:hash".
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generating salt: %w", err)
	}
	saltHex := hex.EncodeToString(salt)
	h := sha256.Sum256([]byte(password + saltHex))
	return saltHex + ":" + hex.EncodeToString(h[:]), nil
}

// CheckPassword verifies a plain-text password against a stored "salt:hash".
func CheckPassword(stored, candidate string) bool {
	parts := strings.SplitN(stored, ":", 2)
	if len(parts) != 2 {
		return false
	}
	h := sha256.Sum256([]byte(candidate + parts[0]))
	return hex.EncodeToString(h[:]) == parts[1]
}

// ─────────────────────────────────────────────────────────────────────────────
// JWT — HMAC-SHA256, stdlib only
// Format: base64url(header).base64url(payload).base64url(signature)
// We implement a minimal subset — no external library needed.
// ─────────────────────────────────────────────────────────────────────────────

const jwtDuration = 24 * time.Hour

// jwtClaims is the payload embedded in our JWT tokens.
type jwtClaims struct {
	Sub string `json:"sub"` // subject = user ID as string
	Exp int64  `json:"exp"` // expiry = Unix timestamp
	Iat int64  `json:"iat"` // issued at = Unix timestamp
}

// GenerateJWT creates a signed JWT for the given userID.
// The secret is the application's JWT_SECRET environment variable.
func GenerateJWT(userID int, secret string) (string, error) {
	// Header: algorithm and token type
	headerJSON, _ := json.Marshal(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})

	// Payload: claims
	claims := jwtClaims{
		Sub: fmt.Sprintf("%d", userID),
		Iat: time.Now().Unix(),
		Exp: time.Now().Add(jwtDuration).Unix(),
	}
	payloadJSON, _ := json.Marshal(claims)

	// Encode header and payload
	header := base64.RawURLEncoding.EncodeToString(headerJSON)
	payload := base64.RawURLEncoding.EncodeToString(payloadJSON)

	// Sign: HMAC-SHA256(header.payload, secret)
	sig := hmacSign(header+"."+payload, secret)

	return header + "." + payload + "." + sig, nil
}

// ParseJWT validates a JWT string and returns the userID it was issued for.
// Returns an error if the token is malformed, tampered with, or expired.
func ParseJWT(token, secret string) (int, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, fmt.Errorf("malformed token")
	}

	// Verify signature
	expected := hmacSign(parts[0]+"."+parts[1], secret)
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return 0, fmt.Errorf("invalid token signature")
	}

	// Decode payload
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, fmt.Errorf("decoding payload: %w", err)
	}

	var claims jwtClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return 0, fmt.Errorf("parsing claims: %w", err)
	}

	// Check expiry
	if time.Now().Unix() > claims.Exp {
		return 0, fmt.Errorf("token expired")
	}

	// Parse userID
	var userID int
	if _, err := fmt.Sscanf(claims.Sub, "%d", &userID); err != nil {
		return 0, fmt.Errorf("parsing user ID: %w", err)
	}
	return userID, nil
}

// hmacSign computes HMAC-SHA256(message, key) and returns base64url encoding.
func hmacSign(message, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(message))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// ─────────────────────────────────────────────────────────────────────────────
// VALIDATION
// ─────────────────────────────────────────────────────────────────────────────

// ValidateRegister checks registration inputs. Returns field→message map or nil.
func ValidateRegister(email, name, password string) map[string]string {
	errs := map[string]string{}
	email = strings.TrimSpace(email)
	name = strings.TrimSpace(name)

	if email == "" {
		errs["email"] = "email is required"
	} else if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		errs["email"] = "email must be a valid address"
	}
	if name == "" {
		errs["name"] = "name is required"
	}
	if len(password) < 8 {
		errs["password"] = "password must be at least 8 characters"
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ─────────────────────────────────────────────────────────────────────────────
// REQUEST CONTEXT — inject/read userID through the request context
// ─────────────────────────────────────────────────────────────────────────────

type contextKey string

const ctxUserID contextKey = "userID"

// withUserID stores userID in the context — called by auth middleware.
func withUserID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, ctxUserID, id)
}

// userIDFromContext reads the userID injected by auth middleware.
// Returns 0 if not present (unauthenticated).
func userIDFromContext(ctx context.Context) int {
	id, _ := ctx.Value(ctxUserID).(int)
	return id
}
