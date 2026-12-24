package main

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"sort"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// embed the migrations directory into the binary so the app is self-contained
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// ─────────────────────────────────────────────────────────────────────────────
// DB CONNECTION
// ─────────────────────────────────────────────────────────────────────────────

// OpenMySQL opens and configures a MySQL connection pool.
// parseTime=true in the DSN makes MySQL driver parse DATETIME into time.Time.
func OpenMySQL(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening mysql: %w", err)
	}

	// Connection pool configuration
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Verify the connection is alive
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("pinging mysql: %w", err)
	}
	return db, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// MIGRATIONS RUNNER
// A lightweight custom migration runner that reads SQL files from the
// embedded migrations/ directory and applies each one exactly once.
// Tracks applied migrations in the schema_migrations table.
// ─────────────────────────────────────────────────────────────────────────────

// RunMigrations applies any SQL files in migrations/ that haven't been applied yet.
// Files are sorted alphabetically so they run in the correct order (001, 002, ...).
func RunMigrations(db *sql.DB) error {
	// Ensure the tracking table exists first (bootstraps itself)
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename   VARCHAR(255) NOT NULL PRIMARY KEY,
			applied_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("creating schema_migrations table: %w", err)
	}

	// Read all .sql files from the embedded filesystem
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("reading migrations dir: %w", err)
	}

	// Sort by filename so they apply in order
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		filename := entry.Name()

		// Check if already applied
		var count int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM schema_migrations WHERE filename = ?", filename,
		).Scan(&count)
		if err != nil {
			return fmt.Errorf("checking migration %s: %w", filename, err)
		}
		if count > 0 {
			log.Printf("  migration %s — already applied, skipping", filename)
			continue
		}

		// Read the SQL file content
		content, err := migrationsFS.ReadFile("migrations/" + filename)
		if err != nil {
			return fmt.Errorf("reading migration %s: %w", filename, err)
		}

		// Execute the migration
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("applying migration %s: %w", filename, err)
		}

		// Record that this migration was applied
		if _, err := db.Exec(
			"INSERT INTO schema_migrations (filename) VALUES (?)", filename,
		); err != nil {
			return fmt.Errorf("recording migration %s: %w", filename, err)
		}

		log.Printf("  migration %s — applied ✓", filename)
	}
	return nil
}
