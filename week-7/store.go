package main

import "context"

// ─────────────────────────────────────────────────────────────────────────────
// INTERFACE — TaskStore
//
// This is the architectural keystone of the entire application.
// Every handler, every test, every piece of code talks ONLY to this interface.
// It never knows whether the real implementation is PostgreSQL, in-memory,
// or a mock — because the interface is the only thing visible.
//
// This design means:
//   • Handlers don't need to change when you swap the database
//   • Tests don't need a real PostgreSQL server (use MockStore instead)
//   • Adding a new store (SQLite, Redis) only requires one new file
// ─────────────────────────────────────────────────────────────────────────────

// TaskStore is the set of operations any TODO storage backend must implement.
type TaskStore interface {
	// Create persists a new task and returns it with ID and timestamps filled in.
	Create(ctx context.Context, title, description string, priority Priority) (Task, error)

	// List returns tasks filtered by "all", "pending", or "done".
	List(ctx context.Context, filter string) ([]Task, error)

	// GetByID retrieves one task. Returns (task, true, nil) if found.
	// Returns (zero Task, false, nil) if the ID doesn't exist — not an error.
	GetByID(ctx context.Context, id int) (Task, bool, error)

	// Update changes the title, description, and priority of an existing task.
	Update(ctx context.Context, id int, title, description string, priority Priority) (Task, error)

	// Complete marks a task as done. Returns error if the ID doesn't exist.
	Complete(ctx context.Context, id int) error

	// Delete removes a task. Returns error if the ID doesn't exist.
	Delete(ctx context.Context, id int) error

	// Stats returns total, pending, and done counts.
	Stats(ctx context.Context) (StoreStats, error)

	// Ping checks the storage backend is reachable. Called at startup.
	Ping(ctx context.Context) error

	// Close releases any connections held by the store.
	Close() error
}
