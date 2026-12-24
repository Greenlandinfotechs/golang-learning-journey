package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// The blank import registers the PostgreSQL driver with database/sql.
	// We never call anything from lib/pq directly — database/sql calls it
	// behind the scenes whenever we use the "postgres" driver name.
	_ "github.com/lib/pq"
)

// ─────────────────────────────────────────────────────────────────────────────
// SCHEMA
// The SQL that creates the tasks table. We run this at startup so the table
// is always present — IF NOT EXISTS means it's safe to run every time.
//
// PostgreSQL-specific choices:
//   SERIAL          → auto-incrementing integer (PostgreSQL shorthand)
//   TEXT            → unlimited-length string (simpler than VARCHAR(n))
//   TIMESTAMPTZ     → timestamp with timezone (always store timezone!)
//   DEFAULT now()   → PostgreSQL fills this in automatically
// ─────────────────────────────────────────────────────────────────────────────

const createTableSQL = `
CREATE TABLE IF NOT EXISTS tasks (
    id          SERIAL          PRIMARY KEY,
    title       TEXT            NOT NULL,
    description TEXT            NOT NULL DEFAULT '',
    completed   BOOLEAN         NOT NULL DEFAULT false,
    priority    TEXT            NOT NULL DEFAULT 'Medium',
    username    TEXT            NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ     NOT NULL DEFAULT now()
);
`

// ─────────────────────────────────────────────────────────────────────────────
// POSTGRES STORE
// PostgresStore wraps an *sql.DB connection pool and implements TaskStore.
// *sql.DB is already safe for concurrent use — database/sql manages the pool.
// ─────────────────────────────────────────────────────────────────────────────

// PostgresStore implements TaskStore using a real PostgreSQL database.
type PostgresStore struct {
	db *sql.DB // connection pool — safe for concurrent goroutines
}

// NewPostgresStore connects to PostgreSQL at the given DSN, creates the tasks
// table if it doesn't exist, and returns a ready-to-use PostgresStore.
//
// DSN format: "host=localhost port=5432 user=postgres password=secret dbname=tododb sslmode=disable"
// Or as URL:  "postgres://postgres:secret@localhost:5432/tododb?sslmode=disable"
func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	// sql.Open validates the DSN format but does NOT connect yet.
	// The driver string "postgres" is registered by the _ "github.com/lib/pq" import.
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening postgres connection: %w", err)
	}

	// Configure the connection pool — important for a web server with concurrent requests
	db.SetMaxOpenConns(25)                 // max simultaneous DB connections
	db.SetMaxIdleConns(5)                  // connections to keep warm between requests
	db.SetConnMaxLifetime(5 * time.Minute) // recycle connections to prevent stale ones

	// PingContext actually opens a connection and tests it.
	// If PostgreSQL isn't running, we fail here with a clear message.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		return nil, fmt.Errorf("pinging postgres: %w", err)
	}

	store := &PostgresStore{db: db}

	// Create the table if it doesn't exist yet — safe to run on every startup
	if err := store.migrate(ctx); err != nil {
		return nil, fmt.Errorf("running migrations: %w", err)
	}

	return store, nil
}

// migrate creates the tasks table. Uses IF NOT EXISTS so it's idempotent —
// safe to call every time the application starts.
func (s *PostgresStore) migrate(ctx context.Context) error {
	// ExecContext runs a SQL statement and discards the result.
	// It's the right choice for DDL (CREATE, ALTER, DROP) statements.
	_, err := s.db.ExecContext(ctx, createTableSQL)
	if err != nil {
		return fmt.Errorf("creating tasks table: %w", err)
	}

	// Existing databases created before the user-scoping change may not have
	// the username column yet. Add it in a backward-compatible way.
	_, err = s.db.ExecContext(ctx, `
		ALTER TABLE tasks
		ADD COLUMN IF NOT EXISTS username TEXT NOT NULL DEFAULT '';
	`)
	if err != nil {
		return fmt.Errorf("adding username column: %w", err)
	}
	return nil
}

// ── TaskStore interface methods ───────────────────────────────────────────────

// Create inserts a new task row into PostgreSQL.
// RETURNING id, created_at, updated_at lets PostgreSQL fill those fields
// and send them back in one round-trip — no second SELECT needed.
func (s *PostgresStore) Create(ctx context.Context, username, title, description string, priority Priority) (Task, error) {
	// $1, $2, $3, $4 are PostgreSQL's parameterised query placeholders.
	// lib/pq uses $N notation (MySQL uses ?).
	// Parameterised queries prevent SQL injection — never concatenate user input.
	const q = `
		INSERT INTO tasks (title, description, completed, priority, username)
		VALUES ($1, $2, false, $3, $4)
		RETURNING id, title, description, completed, priority, username, created_at, updated_at
	`

	var t Task
	// QueryRowContext returns exactly one row — right for INSERT ... RETURNING
	err := s.db.QueryRowContext(ctx, q, title, description, string(priority), username).
		Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.Priority, &t.Username, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return Task{}, fmt.Errorf("inserting task: %w", err)
	}
	return t, nil
}

// List retrieves tasks from PostgreSQL with an optional completion filter.
// Results are sorted newest-first using ORDER BY created_at DESC.
func (s *PostgresStore) List(ctx context.Context, username, filter string) ([]Task, error) {
	// Build the WHERE clause based on the filter.
	// We embed the clause directly (not as a parameter) because it's a
	// fixed string we control — not user input — so it's safe.
	var where string
	switch filter {
	case "pending":
		where = "AND completed = false"
	case "done":
		where = "AND completed = true"
	default: // "all" or empty — no filter
		where = ""
	}

	q := fmt.Sprintf(`
		SELECT id, title, description, completed, priority, username, created_at, updated_at
		FROM tasks
		WHERE username = $1
		%s
		ORDER BY created_at DESC
	`, where)

	// QueryContext returns *sql.Rows — an iterator over the result set.
	rows, err := s.db.QueryContext(ctx, q, username)
	if err != nil {
		return nil, fmt.Errorf("listing tasks: %w", err)
	}
	defer rows.Close() // always close the cursor when done to free the connection

	var tasks []Task
	for rows.Next() {
		var t Task
		// Scan reads one row's columns into Go variables.
		// Column order MUST match the SELECT list above exactly.
		err := rows.Scan(
			&t.ID, &t.Title, &t.Description,
			&t.Completed, &t.Priority, &t.Username,
			&t.CreatedAt, &t.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning task row: %w", err)
		}
		tasks = append(tasks, t)
	}

	// rows.Err() catches any error that occurred during iteration —
	// always check this after the loop, not just after QueryContext.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating task rows: %w", err)
	}

	return tasks, nil
}

// GetByID retrieves a single task by its integer primary key.
// Returns (task, true, nil) if found, (zero, false, nil) if not found.
func (s *PostgresStore) GetByID(ctx context.Context, username string, id int) (Task, bool, error) {
	const q = `
		SELECT id, title, description, completed, priority, username, created_at, updated_at
		FROM tasks
		WHERE id = $1 AND username = $2
	`

	var t Task
	err := s.db.QueryRowContext(ctx, q, id, username).
		Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.Priority, &t.Username, &t.CreatedAt, &t.UpdatedAt)

	if err == sql.ErrNoRows {
		// sql.ErrNoRows means the WHERE clause matched nothing — not a real error
		return Task{}, false, nil
	}
	if err != nil {
		return Task{}, false, fmt.Errorf("getting task %d: %w", id, err)
	}
	return t, true, nil
}

// Update changes the title, description, and priority of an existing task.
func (s *PostgresStore) Update(ctx context.Context, username string, id int, title, description string, priority Priority) (Task, error) {
	const q = `
		UPDATE tasks
		SET title = $1, description = $2, priority = $3, updated_at = now()
		WHERE id = $4 AND username = $5
		RETURNING id, title, description, completed, priority, username, created_at, updated_at
	`
	var t Task
	err := s.db.QueryRowContext(ctx, q, title, description, string(priority), id, username).
		Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.Priority, &t.Username, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return Task{}, fmt.Errorf("task %d not found", id)
	}
	if err != nil {
		return Task{}, fmt.Errorf("updating task %d: %w", id, err)
	}
	return t, nil
}

// Complete sets completed=true and refreshes updated_at for the given task ID.
// Uses RowsAffected to detect when the ID doesn't exist.
func (s *PostgresStore) Complete(ctx context.Context, username string, id int) error {
	const q = `
		UPDATE tasks
		SET completed = true, updated_at = now()
		WHERE id = $1 AND username = $2
	`

	result, err := s.db.ExecContext(ctx, q, id, username)
	if err != nil {
		return fmt.Errorf("completing task %d: %w", id, err)
	}

	// RowsAffected tells us how many rows matched the WHERE clause.
	// If zero, the ID didn't exist.
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("task %d not found", id)
	}
	return nil
}

// Delete removes a task row by primary key.
func (s *PostgresStore) Delete(ctx context.Context, username string, id int) error {
	const q = `DELETE FROM tasks WHERE id = $1 AND username = $2`

	result, err := s.db.ExecContext(ctx, q, id, username)
	if err != nil {
		return fmt.Errorf("deleting task %d: %w", id, err)
	}

	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("task %d not found", id)
	}
	return nil
}

// Stats runs a single SQL query that counts all three buckets at once.
// Using FILTER(WHERE ...) avoids three separate round-trips to the database.
func (s *PostgresStore) Stats(ctx context.Context, username string) (StoreStats, error) {
	const q = `
		SELECT
			COUNT(*)                              AS total,
			COUNT(*) FILTER (WHERE completed = false) AS pending,
			COUNT(*) FILTER (WHERE completed = true)  AS done
		FROM tasks
		WHERE username = $1
	`

	var stats StoreStats
	err := s.db.QueryRowContext(ctx, q, username).
		Scan(&stats.Total, &stats.Pending, &stats.Done)
	if err != nil {
		return StoreStats{}, fmt.Errorf("computing stats: %w", err)
	}
	return stats, nil
}

// Ping checks the PostgreSQL connection is alive. Called at startup.
func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Close closes all connections in the pool. Call this on application shutdown.
func (s *PostgresStore) Close() error {
	return s.db.Close()
}
