package main

import "context"

// ─────────────────────────────────────────────────────────────────────────────
// INTERFACE — TaskStore
//
// This is the heart of the mocking strategy. The entire application — handlers,
// templates, tests — only ever touches this interface. They never know whether
// the real implementation is MongoDB, in-memory, or a mock.
//
// This is why mocking works:
//   • In production:  handlers get a *MongoStore
//   • In unit tests:  handlers get a *MockStore
//   • Neither handler nor test cares which one — the interface is identical.
//
// context.Context is passed to every method so long-running database operations
// can be cancelled (e.g. when the HTTP request is cancelled by the client).
// ─────────────────────────────────────────────────────────────────────────────

// TaskStore is the contract every storage backend must satisfy.
type TaskStore interface {
	// Create persists a new task and returns the saved version with its ID set.
	Create(ctx context.Context, title, description string, priority Priority) (Task, error)

	// List returns all tasks, optionally filtered by completion status.
	// filter: "all" | "pending" | "done"
	List(ctx context.Context, filter string) ([]Task, error)

	// GetByID retrieves a single task. Returns (Task, true) if found.
	GetByID(ctx context.Context, id string) (Task, bool, error)

	// Update replaces the title, description, and priority of an existing task.
	Update(ctx context.Context, id, title, description string, priority Priority) (Task, error)

	// Complete marks a task as done by ID.
	Complete(ctx context.Context, id string) error

	// Delete removes a task by ID.
	Delete(ctx context.Context, id string) error

	// Stats returns total, pending, and done counts for the dashboard header.
	Stats(ctx context.Context) (StoreStats, error)

	// Ping checks that the storage backend is reachable.
	// Used at startup to verify the database connection.
	Ping(ctx context.Context) error

	// Close cleans up any resources (connections, sessions) held by the store.
	Close(ctx context.Context) error
}
