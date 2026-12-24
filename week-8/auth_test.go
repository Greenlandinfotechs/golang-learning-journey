package main

import (
	"context"
	"testing"
)

func TestRegisterAndLoginUser(t *testing.T) {
	store := NewMemoryAuthStore()

	user, err := store.CreateUser(context.Background(), "alice", "s3cr3tP@ss", "Alice Example", "alice@example.com")
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if user.Username != "alice" {
		t.Fatalf("expected username alice, got %q", user.Username)
	}
	if user.PasswordHash == "" {
		t.Fatal("expected password hash to be stored")
	}

	if err := store.CheckPassword(context.Background(), "alice", "s3cr3tP@ss"); err != nil {
		t.Fatalf("CheckPassword() unexpected error = %v", err)
	}

	if err := store.CheckPassword(context.Background(), "alice", "wrong-password"); err == nil {
		t.Fatal("CheckPassword() should reject a wrong password")
	}
}

func TestValidateAuthInput(t *testing.T) {
	if err := validateAuthInput("", "secret123"); err == nil {
		t.Fatal("expected username validation error")
	}
	if err := validateAuthInput("alice", ""); err == nil {
		t.Fatal("expected password validation error")
	}
	if err := validateAuthInput("alice", "secret123!"); err != nil {
		t.Fatalf("expected valid credentials, got %v", err)
	}
}
