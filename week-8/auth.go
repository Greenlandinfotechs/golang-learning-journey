package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func validEmail(email string) bool {
	return emailRegex.MatchString(email)
}

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrUserAlreadyExists  = errors.New("username already exists")
	ErrUserNotFound       = errors.New("user not found")
)

type AuthStore interface {
	CreateUser(ctx context.Context, username, password, name, email string) (User, error)
	GetUser(ctx context.Context, username string) (User, error)
	CheckPassword(ctx context.Context, username, password string) error
	CreateSession(ctx context.Context, username string) (string, error)
	ValidateSession(ctx context.Context, token string) (string, bool, error)
	DeleteSession(ctx context.Context, token string) error
}

type User struct {
	ID           int
	Username     string
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

type MemoryAuthStore struct {
	mu       sync.RWMutex
	users    map[string]User
	sessions map[string]string
	nextID   int
}

func NewMemoryAuthStore() *MemoryAuthStore {
	return &MemoryAuthStore{
		users:    make(map[string]User),
		sessions: make(map[string]string),
	}
}

func (s *MemoryAuthStore) CreateUser(ctx context.Context, username, password, name, email string) (User, error) {
	if err := validateAuthInput(username, password); err != nil {
		return User{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[strings.ToLower(username)]; exists {
		return User{}, ErrUserAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	user := User{
		ID:           s.nextID + 1,
		Username:     strings.ToLower(username),
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now().UTC(),
	}
	s.nextID++
	s.users[user.Username] = user
	return user, nil
}

func (s *MemoryAuthStore) GetUser(ctx context.Context, username string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[strings.ToLower(username)]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return user, nil
}

func (s *MemoryAuthStore) CheckPassword(ctx context.Context, username, password string) error {
	s.mu.RLock()
	user, ok := s.users[strings.ToLower(username)]
	s.mu.RUnlock()
	if !ok {
		return ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return ErrInvalidCredentials
	}
	return nil
}

func (s *MemoryAuthStore) CreateSession(ctx context.Context, username string) (string, error) {
	token, err := randomSessionToken()
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[token] = strings.ToLower(username)
	return token, nil
}

func (s *MemoryAuthStore) ValidateSession(ctx context.Context, token string) (string, bool, error) {
	if strings.TrimSpace(token) == "" {
		return "", false, nil
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	username, ok := s.sessions[token]
	return username, ok, nil
}

func (s *MemoryAuthStore) DeleteSession(ctx context.Context, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
	return nil
}

func validateAuthInput(username, password string) error {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)

	if len(username) < 3 {
		return fmt.Errorf("username must be at least 3 characters")
	}
	if err := validatePassword(password); err != nil {
		return err
	}
	return nil
}

// validatePassword enforces: minimum 8 characters, with at least one letter,
// one digit, and one special character (anything that is not a letter or digit).
func validatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	var hasLetter, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case unicode.IsLetter(c):
			hasLetter = true
		case unicode.IsDigit(c):
			hasDigit = true
		default:
			hasSpecial = true
		}
	}
	if !hasLetter || !hasDigit || !hasSpecial {
		return fmt.Errorf("password must contain at least one letter, one number, and one special character")
	}
	return nil
}

func randomSessionToken() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func sessionTokenFromRequest(r *http.Request) string {
	cookie, err := r.Cookie("session")
	if err != nil {
		return ""
	}
	return cookie.Value
}
