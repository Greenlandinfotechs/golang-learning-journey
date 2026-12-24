package main

import "time"

// ─────────────────────────────────────────────────────────────────────────────
// MODELS
// These structs map directly to MySQL table rows and JSON API responses.
// json tags control serialisation; db tags are used by manual Scan() calls.
// ─────────────────────────────────────────────────────────────────────────────

// User represents one registered account.
type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"` // never included in JSON responses
	CreatedAt    time.Time `json:"created_at"`
}

// Article represents one news article fetched from NewsAPI and stored in MySQL.
type Article struct {
	ID          int       `json:"id"`
	SourceName  string    `json:"source_name"`
	Author      string    `json:"author"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	ImageURL    string    `json:"image_url"`
	PublishedAt time.Time `json:"published_at"`
	Content     string    `json:"content"`
	Language    string    `json:"language"`
	Keywords    string    `json:"keywords"` // comma-separated keywords from query
	FetchedAt   time.Time `json:"fetched_at"`
}

// Favorite represents a user's saved article.
type Favorite struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	ArticleID int       `json:"article_id"`
	SavedAt   time.Time `json:"saved_at"`
	Article   *Article  `json:"article,omitempty"` // populated on list/get
}

// ─────────────────────────────────────────────────────────────────────────────
// REQUEST / RESPONSE TYPES
// ─────────────────────────────────────────────────────────────────────────────

// RegisterRequest is the JSON body for POST /auth/register.
type RegisterRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

// LoginRequest is the JSON body for POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse is returned after successful register or login.
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// NewsFilter holds the query parameters for GET /news.
type NewsFilter struct {
	Keyword  string    // q= free-text search
	Language string    // language= e.g. "en", "fr"
	From     time.Time // from= ISO 8601 date
	To       time.Time // to= ISO 8601 date
	Page     int       // page= default 1
	PageSize int       // page_size= default 20, max 100
}

// PaginatedResponse wraps any list response with pagination metadata.
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalCount int         `json:"total_count"`
	TotalPages int         `json:"total_pages"`
}

// ErrorResponse is the standard error body returned on all failures.
type ErrorResponse struct {
	Error   string            `json:"error"`
	Details map[string]string `json:"details,omitempty"` // per-field validation errors
}
