package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// PostgresAuthStore persists users and session tokens in PostgreSQL.
type PostgresAuthStore struct {
	db *sql.DB
}

func NewPostgresAuthStore(ctx context.Context, db *sql.DB) (*PostgresAuthStore, error) {
	if db == nil {
		return nil, fmt.Errorf("postgres auth store requires a valid database connection")
	}

	store := &PostgresAuthStore{db: db}
	if err := store.migrate(ctx); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *PostgresAuthStore) migrate(ctx context.Context) error {
	const createUsersSQL = `
	CREATE TABLE IF NOT EXISTS users (
		id           SERIAL PRIMARY KEY,
		username     TEXT NOT NULL UNIQUE,
		name         TEXT NOT NULL DEFAULT '',
		email        TEXT NOT NULL DEFAULT '',
		password_hash TEXT NOT NULL,
		created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
	);
	`

	const createSessionsSQL = `
	CREATE TABLE IF NOT EXISTS sessions (
		token        TEXT PRIMARY KEY,
		username     TEXT NOT NULL,
		created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
		expires_at   TIMESTAMPTZ NOT NULL
	);
	`

	if _, err := s.db.ExecContext(ctx, createUsersSQL); err != nil {
		return fmt.Errorf("creating users table: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, createSessionsSQL); err != nil {
		return fmt.Errorf("creating sessions table: %w", err)
	}

	// Backfill the new columns for databases created before name/email existed.
	const alterUsersSQL = `
		ALTER TABLE users ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
		ALTER TABLE users ADD COLUMN IF NOT EXISTS email TEXT NOT NULL DEFAULT '';
	`
	if _, err := s.db.ExecContext(ctx, alterUsersSQL); err != nil {
		return fmt.Errorf("altering users table: %w", err)
	}
	return nil
}

func (s *PostgresAuthStore) CreateUser(ctx context.Context, username, password, name, email string) (User, error) {
	if err := validateAuthInput(username, password); err != nil {
		return User{}, err
	}

	normalized := strings.ToLower(strings.TrimSpace(username))
	var existing int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM users WHERE lower(username) = lower($1)`, normalized).Scan(&existing)
	if err == nil {
		return User{}, ErrUserAlreadyExists
	}
	if err != sql.ErrNoRows {
		return User{}, fmt.Errorf("checking existing user: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	var user User
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO users (username, name, email, password_hash, created_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, username, name, email, password_hash, created_at
	`, normalized, name, email, string(hash)).Scan(&user.ID, &user.Username, &user.Name, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return User{}, ErrUserAlreadyExists
		}
		return User{}, fmt.Errorf("inserting user: %w", err)
	}

	return user, nil
}

func (s *PostgresAuthStore) GetUser(ctx context.Context, username string) (User, error) {
	normalized := strings.ToLower(strings.TrimSpace(username))

	var user User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, name, email, password_hash, created_at
		FROM users
		WHERE lower(username) = lower($1)
	`, normalized).Scan(&user.ID, &user.Username, &user.Name, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("loading user: %w", err)
	}
	return user, nil
}

func (s *PostgresAuthStore) CheckPassword(ctx context.Context, username, password string) error {
	normalized := strings.ToLower(strings.TrimSpace(username))

	var storedHash string
	err := s.db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE lower(username) = lower($1)`, normalized).Scan(&storedHash)
	if err == sql.ErrNoRows {
		return ErrInvalidCredentials
	}
	if err != nil {
		return fmt.Errorf("loading password hash: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)); err != nil {
		return ErrInvalidCredentials
	}
	return nil
}

func (s *PostgresAuthStore) CreateSession(ctx context.Context, username string) (string, error) {
	token, err := randomSessionToken()
	if err != nil {
		return "", err
	}

	normalized := strings.ToLower(strings.TrimSpace(username))
	expiresAt := time.Now().UTC().Add(8 * time.Hour)

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO sessions (token, username, created_at, expires_at)
		VALUES ($1, $2, now(), $3)
	`, token, normalized, expiresAt)
	if err != nil {
		return "", fmt.Errorf("creating session: %w", err)
	}

	return token, nil
}

func (s *PostgresAuthStore) ValidateSession(ctx context.Context, token string) (string, bool, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false, nil
	}

	var username string
	var expiresAt time.Time
	err := s.db.QueryRowContext(ctx, `
		SELECT username, expires_at FROM sessions WHERE token = $1 AND expires_at > now()
	`, token).Scan(&username, &expiresAt)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("validating session: %w", err)
	}

	return username, true, nil
}

func (s *PostgresAuthStore) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = $1`, strings.TrimSpace(token))
	if err != nil {
		return fmt.Errorf("deleting session: %w", err)
	}
	return nil
}
