package main

// ─────────────────────────────────────────────────────────────────────────────
// INTERFACE — TaskStore
// An interface defines a contract: any type that implements all these methods
// automatically satisfies the interface
// This decouples the rest of the program from the concrete storage type.
// So I could swap MemoryStore for a database store and nothing else
// in the codebase would need to change.

// TaskStore describes every operation the TODO system must support.
type TaskStore interface {
	// Add creates a new task and returns it with its assigned ID.
	Add(title, description string, priority Priority) Task

	// List returns all tasks currently in the store.
	List() []Task

	// Complete marks the task with the given ID as done.
	// Returns an error if the ID does not exist.
	Complete(id TaskID) error

	// Delete removes the task with the given ID.
	// Returns an error if the ID does not exist.
	Delete(id TaskID) error

	// Edit updates the title, description, and priority of an existing task.
	// Returns an error if the ID does not exist.
	Edit(id TaskID, title, description string, priority Priority) error

	// GetByID retrieves a single task by its ID.
	// Returns the task and true if found, or a zero Task and false if not.
	GetByID(id TaskID) (Task, bool)
}
