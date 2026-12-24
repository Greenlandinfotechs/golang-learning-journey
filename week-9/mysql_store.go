package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// MYSQL STORE
// One struct, three interfaces implemented.
// All three share the same *sql.DB connection pool.
// ─────────────────────────────────────────────────────────────────────────────

// MySQLStore implements UserStore, ArticleStore, and FavoriteStore.
type MySQLStore struct {
	db *sql.DB
}

// NewMySQLStore wraps an open *sql.DB.
func NewMySQLStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}

// ── UserStore ────────────────────────────────────────────────────────────────

func (s *MySQLStore) CreateUser(ctx context.Context, email, name, passwordHash string) (User, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (email, name, password_hash) VALUES (?, ?, ?)`,
		email, name, passwordHash,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") {
			return User{}, fmt.Errorf("email %q is already registered", email)
		}
		return User{}, fmt.Errorf("creating user: %w", err)
	}
	id, _ := res.LastInsertId()
	return s.scanUser(ctx, int(id))
}

func (s *MySQLStore) GetUserByEmail(ctx context.Context, email string) (User, bool, error) {
	u, err := s.scanUserWhere(ctx, "WHERE email = ?", email)
	if err == sql.ErrNoRows {
		return User{}, false, nil
	}
	if err != nil {
		return User{}, false, err
	}
	return u, true, nil
}

func (s *MySQLStore) GetUserByID(ctx context.Context, id int) (User, bool, error) {
	u, err := s.scanUserWhere(ctx, "WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return User{}, false, nil
	}
	if err != nil {
		return User{}, false, err
	}
	return u, true, nil
}

func (s *MySQLStore) scanUser(ctx context.Context, id int) (User, error) {
	return s.scanUserWhere(ctx, "WHERE id = ?", id)
}

func (s *MySQLStore) scanUserWhere(ctx context.Context, where string, args ...interface{}) (User, error) {
	q := `SELECT id, email, name, password_hash, created_at FROM users ` + where
	var u User
	err := s.db.QueryRowContext(ctx, q, args...).
		Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.CreatedAt)
	return u, err
}

// ── ArticleStore ─────────────────────────────────────────────────────────────

// UpsertArticles inserts articles, ignoring rows whose URL already exists.
// MySQL's INSERT IGNORE skips the row without an error on duplicate key.
func (s *MySQLStore) UpsertArticles(ctx context.Context, articles []Article) error {
	if len(articles) == 0 {
		return nil
	}
	const q = `
		INSERT IGNORE INTO articles
			(source_name, author, title, description, url, image_url, published_at, content, language, keywords)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	for _, a := range articles {
		if _, err := s.db.ExecContext(ctx, q,
			a.SourceName, a.Author, a.Title, a.Description,
			a.URL, a.ImageURL, a.PublishedAt, a.Content,
			a.Language, a.Keywords,
		); err != nil {
			return fmt.Errorf("upserting article %q: %w", a.URL, err)
		}
	}
	return nil
}

// ListArticles returns articles filtered by keyword, language, and date range.
// Pagination is applied via LIMIT and OFFSET.
func (s *MySQLStore) ListArticles(ctx context.Context, f NewsFilter) ([]Article, int, error) {
	// Build WHERE clause dynamically from the filter
	var conditions []string
	var args []interface{}

	if f.Keyword != "" {
		// LIKE search on title and description — good enough for this scope
		pattern := "%" + f.Keyword + "%"
		conditions = append(conditions, "(title LIKE ? OR description LIKE ?)")
		args = append(args, pattern, pattern)
	}
	if f.Language != "" {
		conditions = append(conditions, "language = ?")
		args = append(args, f.Language)
	}
	if !f.From.IsZero() {
		conditions = append(conditions, "published_at >= ?")
		args = append(args, f.From)
	}
	if !f.To.IsZero() {
		conditions = append(conditions, "published_at <= ?")
		args = append(args, f.To)
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total matching rows for pagination metadata
	var total int
	countQ := "SELECT COUNT(*) FROM articles " + where
	if err := s.db.QueryRowContext(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting articles: %w", err)
	}

	// Fetch the page
	page := f.Page
	pageSize := f.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	listQ := fmt.Sprintf(`
		SELECT id, source_name, author, title, description, url, image_url,
		       published_at, content, language, keywords, fetched_at
		FROM articles %s
		ORDER BY published_at DESC
		LIMIT ? OFFSET ?
	`, where)
	listArgs := append(args, pageSize, offset)

	rows, err := s.db.QueryContext(ctx, listQ, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("listing articles: %w", err)
	}
	defer rows.Close()

	var articles []Article
	for rows.Next() {
		var a Article
		if err := rows.Scan(
			&a.ID, &a.SourceName, &a.Author, &a.Title, &a.Description,
			&a.URL, &a.ImageURL, &a.PublishedAt, &a.Content,
			&a.Language, &a.Keywords, &a.FetchedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning article: %w", err)
		}
		articles = append(articles, a)
	}
	return articles, total, rows.Err()
}

// ── FavoriteStore ─────────────────────────────────────────────────────────────

func (s *MySQLStore) SaveFavorite(ctx context.Context, userID, articleID int) (Favorite, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO favorites (user_id, article_id) VALUES (?, ?)`,
		userID, articleID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") {
			return Favorite{}, fmt.Errorf("article %d is already in your favorites", articleID)
		}
		return Favorite{}, fmt.Errorf("saving favorite: %w", err)
	}
	id, _ := res.LastInsertId()
	return s.getFavoriteByID(ctx, int(id))
}

func (s *MySQLStore) GetFavorite(ctx context.Context, userID, favoriteID int) (Favorite, bool, error) {
	f, err := s.getFavoriteByID(ctx, favoriteID)
	if err == sql.ErrNoRows {
		return Favorite{}, false, nil
	}
	if err != nil {
		return Favorite{}, false, err
	}
	if f.UserID != userID {
		return Favorite{}, false, nil // belongs to a different user
	}
	return f, true, nil
}

func (s *MySQLStore) ListFavorites(ctx context.Context, userID, page, pageSize int) ([]Favorite, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var total int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM favorites WHERE user_id = ?`, userID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting favorites: %w", err)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT f.id, f.user_id, f.article_id, f.saved_at,
		       a.id, a.source_name, a.author, a.title, a.description,
		       a.url, a.image_url, a.published_at, a.content, a.language,
		       a.keywords, a.fetched_at
		FROM favorites f
		JOIN articles  a ON a.id = f.article_id
		WHERE f.user_id = ?
		ORDER BY f.saved_at DESC
		LIMIT ? OFFSET ?
	`, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("listing favorites: %w", err)
	}
	defer rows.Close()

	var favs []Favorite
	for rows.Next() {
		var fav Favorite
		var art Article
		if err := rows.Scan(
			&fav.ID, &fav.UserID, &fav.ArticleID, &fav.SavedAt,
			&art.ID, &art.SourceName, &art.Author, &art.Title, &art.Description,
			&art.URL, &art.ImageURL, &art.PublishedAt, &art.Content, &art.Language,
			&art.Keywords, &art.FetchedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning favorite: %w", err)
		}
		fav.Article = &art
		favs = append(favs, fav)
	}
	return favs, total, rows.Err()
}

func (s *MySQLStore) DeleteFavorite(ctx context.Context, userID, favoriteID int) error {
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM favorites WHERE id = ? AND user_id = ?`,
		favoriteID, userID,
	)
	if err != nil {
		return fmt.Errorf("deleting favorite: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("favorite %d not found", favoriteID)
	}
	return nil
}

// getFavoriteByID fetches one favorite and joins its article.
func (s *MySQLStore) getFavoriteByID(ctx context.Context, id int) (Favorite, error) {
	var fav Favorite
	var art Article
	err := s.db.QueryRowContext(ctx, `
		SELECT f.id, f.user_id, f.article_id, f.saved_at,
		       a.id, a.source_name, a.author, a.title, a.description,
		       a.url, a.image_url, a.published_at, a.content, a.language,
		       a.keywords, a.fetched_at
		FROM favorites f
		JOIN articles  a ON a.id = f.article_id
		WHERE f.id = ?
	`, id).Scan(
		&fav.ID, &fav.UserID, &fav.ArticleID, &fav.SavedAt,
		&art.ID, &art.SourceName, &art.Author, &art.Title, &art.Description,
		&art.URL, &art.ImageURL, &art.PublishedAt, &art.Content, &art.Language,
		&art.Keywords, &art.FetchedAt,
	)
	if err != nil {
		return Favorite{}, err
	}
	fav.Article = &art
	return fav, nil
}

// ── compile-time interface assertions ─────────────────────────────────────────
// These lines fail at BUILD TIME if MySQLStore is missing any interface method.
var _ UserStore = (*MySQLStore)(nil)
var _ ArticleStore = (*MySQLStore)(nil)
var _ FavoriteStore = (*MySQLStore)(nil)

// ─────────────────────────────────────────────────────────────────────────────
// MOCK STORE — for unit tests
// ─────────────────────────────────────────────────────────────────────────────

// MockStore implements all three interfaces with in-memory slices.
// Tests pre-load data and verify call counts without touching MySQL.
type MockStore struct {
	Users     []User
	Articles  []Article
	Favorites []Favorite
	nextID    int

	// Pre-programmed errors
	CreateUserErr   error
	UpsertErr       error
	ListArticlesErr error
	SaveFavErr      error
}

func (m *MockStore) nextAutoID() int {
	m.nextID++
	return m.nextID
}

func (m *MockStore) CreateUser(_ context.Context, email, name, hash string) (User, error) {
	if m.CreateUserErr != nil {
		return User{}, m.CreateUserErr
	}
	for _, u := range m.Users {
		if u.Email == email {
			return User{}, fmt.Errorf("duplicate email")
		}
	}
	u := User{ID: m.nextAutoID(), Email: email, Name: name, PasswordHash: hash, CreatedAt: time.Now()}
	m.Users = append(m.Users, u)
	return u, nil
}

func (m *MockStore) GetUserByEmail(_ context.Context, email string) (User, bool, error) {
	for _, u := range m.Users {
		if u.Email == email {
			return u, true, nil
		}
	}
	return User{}, false, nil
}

func (m *MockStore) GetUserByID(_ context.Context, id int) (User, bool, error) {
	for _, u := range m.Users {
		if u.ID == id {
			return u, true, nil
		}
	}
	return User{}, false, nil
}

func (m *MockStore) UpsertArticles(_ context.Context, articles []Article) error {
	if m.UpsertErr != nil {
		return m.UpsertErr
	}
	for _, a := range articles {
		exists := false
		for _, existing := range m.Articles {
			if existing.URL == a.URL {
				exists = true
				break
			}
		}
		if !exists {
			a.ID = m.nextAutoID()
			m.Articles = append(m.Articles, a)
		}
	}
	return nil
}

func (m *MockStore) ListArticles(_ context.Context, f NewsFilter) ([]Article, int, error) {
	if m.ListArticlesErr != nil {
		return nil, 0, m.ListArticlesErr
	}
	var filtered []Article
	for _, a := range m.Articles {
		if f.Keyword != "" && !strings.Contains(strings.ToLower(a.Title), strings.ToLower(f.Keyword)) {
			continue
		}
		if f.Language != "" && a.Language != f.Language {
			continue
		}
		if !f.From.IsZero() && a.PublishedAt.Before(f.From) {
			continue
		}
		if !f.To.IsZero() && a.PublishedAt.After(f.To) {
			continue
		}
		filtered = append(filtered, a)
	}
	total := len(filtered)
	page := f.Page
	if page < 1 {
		page = 1
	}
	ps := f.PageSize
	if ps < 1 {
		ps = 20
	}
	start := (page - 1) * ps
	end := start + ps
	if start > total {
		return []Article{}, total, nil
	}
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}

func (m *MockStore) SaveFavorite(_ context.Context, userID, articleID int) (Favorite, error) {
	if m.SaveFavErr != nil {
		return Favorite{}, m.SaveFavErr
	}
	for _, f := range m.Favorites {
		if f.UserID == userID && f.ArticleID == articleID {
			return Favorite{}, fmt.Errorf("already in favorites")
		}
	}
	var art *Article
	for i, a := range m.Articles {
		if a.ID == articleID {
			art = &m.Articles[i]
			break
		}
	}
	fav := Favorite{ID: m.nextAutoID(), UserID: userID, ArticleID: articleID, SavedAt: time.Now(), Article: art}
	m.Favorites = append(m.Favorites, fav)
	return fav, nil
}

func (m *MockStore) GetFavorite(_ context.Context, userID, favID int) (Favorite, bool, error) {
	for _, f := range m.Favorites {
		if f.ID == favID && f.UserID == userID {
			return f, true, nil
		}
	}
	return Favorite{}, false, nil
}

func (m *MockStore) ListFavorites(_ context.Context, userID, page, ps int) ([]Favorite, int, error) {
	var result []Favorite
	for _, f := range m.Favorites {
		if f.UserID == userID {
			result = append(result, f)
		}
	}
	total := len(result)
	if page < 1 {
		page = 1
	}
	if ps < 1 {
		ps = 20
	}
	start := (page - 1) * ps
	end := start + ps
	if start > total {
		return []Favorite{}, total, nil
	}
	if end > total {
		end = total
	}
	return result[start:end], total, nil
}

func (m *MockStore) DeleteFavorite(_ context.Context, userID, favID int) error {
	for i, f := range m.Favorites {
		if f.ID == favID && f.UserID == userID {
			m.Favorites = append(m.Favorites[:i], m.Favorites[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("favorite %d not found", favID)
}

var _ UserStore = (*MockStore)(nil)
var _ ArticleStore = (*MockStore)(nil)
var _ FavoriteStore = (*MockStore)(nil)
