package main

import (
	"strings"
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// UNIT TESTS — Auth logic (no DB, no HTTP, no network)
// ─────────────────────────────────────────────────────────────────────────────

// ── Password hashing ──────────────────────────────────────────────────────────

func TestHashPassword_ReturnsStoredFormat(t *testing.T) {
	hash, err := HashPassword("mypassword123")
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}
	// Stored format must be "salt:hash"
	parts := strings.Split(hash, ":")
	if len(parts) != 2 {
		t.Errorf("expected salt:hash format, got %q", hash)
	}
	if parts[0] == "" || parts[1] == "" {
		t.Error("salt and hash must both be non-empty")
	}
}

func TestCheckPassword_CorrectPassword(t *testing.T) {
	hash, _ := HashPassword("secret")
	if !CheckPassword(hash, "secret") {
		t.Error("CheckPassword() should return true for correct password")
	}
}

func TestCheckPassword_WrongPassword(t *testing.T) {
	hash, _ := HashPassword("secret")
	if CheckPassword(hash, "wrongpassword") {
		t.Error("CheckPassword() should return false for wrong password")
	}
}

func TestCheckPassword_MalformedStored(t *testing.T) {
	if CheckPassword("notasalthash", "anything") {
		t.Error("malformed stored hash should return false")
	}
}

func TestHashPassword_TwoCallsProduceDifferentHashes(t *testing.T) {
	// Different salts → different hashes even for the same password
	h1, _ := HashPassword("samepassword")
	h2, _ := HashPassword("samepassword")
	if h1 == h2 {
		t.Error("same password should produce different hashes (random salt)")
	}
}

// ── JWT ───────────────────────────────────────────────────────────────────────

func TestGenerateAndParseJWT(t *testing.T) {
	secret := "test-secret"
	token, err := GenerateJWT(42, secret)
	if err != nil {
		t.Fatalf("GenerateJWT() error: %v", err)
	}
	if token == "" {
		t.Fatal("GenerateJWT() returned empty token")
	}

	// Parse and verify
	userID, err := ParseJWT(token, secret)
	if err != nil {
		t.Fatalf("ParseJWT() error: %v", err)
	}
	if userID != 42 {
		t.Errorf("ParseJWT() userID = %d, want 42", userID)
	}
}

func TestParseJWT_WrongSecret(t *testing.T) {
	token, _ := GenerateJWT(1, "correct-secret")
	_, err := ParseJWT(token, "wrong-secret")
	if err == nil {
		t.Error("ParseJWT() should fail with wrong secret")
	}
}

func TestParseJWT_MalformedToken(t *testing.T) {
	tests := []string{
		"",
		"notavalidtoken",
		"only.twoparts",
		"extra.extra.extra.parts",
	}
	for _, tok := range tests {
		t.Run(tok, func(t *testing.T) {
			_, err := ParseJWT(tok, "secret")
			if err == nil {
				t.Errorf("ParseJWT(%q) should return error", tok)
			}
		})
	}
}

func TestParseJWT_TamperedPayload(t *testing.T) {
	token, _ := GenerateJWT(1, "secret")
	parts := strings.Split(token, ".")
	// Replace payload with a tampered one
	parts[1] = "dGFtcGVyZWQ" // base64url of "tampered"
	tampered := strings.Join(parts, ".")
	_, err := ParseJWT(tampered, "secret")
	if err == nil {
		t.Error("ParseJWT() should fail with tampered payload")
	}
}

// ── Validation ────────────────────────────────────────────────────────────────

func TestValidateRegister_Valid(t *testing.T) {
	errs := ValidateRegister("user@example.com", "Emmanuel", "password123")
	if errs != nil {
		t.Errorf("ValidateRegister() unexpected errors: %v", errs)
	}
}

func TestValidateRegister_MissingEmail(t *testing.T) {
	errs := ValidateRegister("", "Emmanuel", "password123")
	if errs == nil || errs["email"] == "" {
		t.Error("expected email error")
	}
}

func TestValidateRegister_InvalidEmail(t *testing.T) {
	errs := ValidateRegister("notanemail", "Emmanuel", "password123")
	if errs == nil || errs["email"] == "" {
		t.Error("expected email validation error")
	}
}

func TestValidateRegister_PasswordTooShort(t *testing.T) {
	errs := ValidateRegister("user@example.com", "Emmanuel", "short")
	if errs == nil || errs["password"] == "" {
		t.Error("expected password length error")
	}
}

func TestValidateRegister_MissingName(t *testing.T) {
	errs := ValidateRegister("user@example.com", "", "password123")
	if errs == nil || errs["name"] == "" {
		t.Error("expected name error")
	}
}

func TestValidateRegister_MultipleErrors(t *testing.T) {
	errs := ValidateRegister("", "", "x")
	if errs == nil {
		t.Fatal("expected multiple validation errors")
	}
	if errs["email"] == "" {
		t.Error("expected email error")
	}
	if errs["name"] == "" {
		t.Error("expected name error")
	}
	if errs["password"] == "" {
		t.Error("expected password error")
	}
}

// ── Context helpers ───────────────────────────────────────────────────────────

func TestUserIDContext(t *testing.T) {
	ctx := withUserID(testBackgroundCtx(), 99)
	if id := userIDFromContext(ctx); id != 99 {
		t.Errorf("userIDFromContext() = %d, want 99", id)
	}
}

func TestUserIDContext_NotSet(t *testing.T) {
	if id := userIDFromContext(testBackgroundCtx()); id != 0 {
		t.Errorf("userIDFromContext() without value = %d, want 0", id)
	}
}
