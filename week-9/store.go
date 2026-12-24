package main

import "context"

// ─────────────────────────────────────────────────────────────────────────────
// STORE INTERFACES
// Three focused interfaces — one per domain.
// Every handler talks only to these interfaces, which means:
//   • MySQL implementation is swappable
//   • Mock implementations enable unit tests with no real database
// ─────────────────────────────────────────────────────────────────────────────

// UserStore manages user persistence.
type UserStore interface {
	CreateUser(ctx context.Context, email, name, passwordHash string) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, bool, error)
	GetUserByID(ctx context.Context, id int) (User, bool, error)
}

// ArticleStore manages article persistence and filtering.
type ArticleStore interface {
	// UpsertArticles saves articles to MySQL, ignoring duplicates (by URL).
	UpsertArticles(ctx context.Context, articles []Article) error

	// ListArticles returns a filtered, paginated list of articles.
	ListArticles(ctx context.Context, f NewsFilter) ([]Article, int, error)
	// returns: articles, totalCount, error
}

// FavoriteStore manages a user's saved articles.
type FavoriteStore interface {
	// SaveFavorite saves an article as a favorite for userID.
	// Returns error if the article is already saved.
	SaveFavorite(ctx context.Context, userID, articleID int) (Favorite, error)

	// GetFavorite returns one favorite by its ID, scoped to userID.
	GetFavorite(ctx context.Context, userID, favoriteID int) (Favorite, bool, error)

	// ListFavorites returns a paginated list of a user's favorites.
	ListFavorites(ctx context.Context, userID, page, pageSize int) ([]Favorite, int, error)

	// DeleteFavorite removes a favorite by ID, scoped to userID.
	DeleteFavorite(ctx context.Context, userID, favoriteID int) error
}
