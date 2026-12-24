package main

import (
	"fmt"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// INTERFACE — TaskStore
// Defines the contract every storage backend must satisfy.
// The HTTP handlers and tests only depend on this interface — never on
// MemoryStore directly — making it easy to swap storage implementations.
// ─────────────────────────────────────────────────────────────────────────────

// TaskStore is the set of operations the TODO system supports.
type TaskStore interface {
	Add(title, description string, priority Priority) Task
	List() []Task
	ListByFilter(filter string) []Task // optional: filter "all" | "pending" | "done"
	Complete(id TaskID) error
	Delete(id TaskID) error
	GetByID(id TaskID) (Task, bool)
	Stats() StoreStats // returns summary counts for the dashboard header
}

// StoreStats holds the counts shown in the page header.
type StoreStats struct {
	Total   int
	Pending int
	Done    int
}

// ─────────────────────────────────────────────────────────────────────────────
// STRUCT — MemoryStore
// The in-memory implementation of TaskStore.
// tasks  — a slice (composite type) that holds all Task values.
// nextID — auto-increments so every Add call assigns a unique ID.
// ─────────────────────────────────────────────────────────────────────────────

// MemoryStore holds all tasks in a plain Go slice. No database, no files.
type MemoryStore struct {
	tasks  []Task // composite type: slice of struct
	nextID TaskID
}

// NewMemoryStore creates an empty, ready-to-use MemoryStore.
// It returns a pointer so all method calls share the same underlying data.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks:  []Task{},
		nextID: 1,
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// INTERFACE METHODS
// Every method below uses a pointer receiver (*MemoryStore) so changes
// persist on the original struct rather than a temporary copy.
// ─────────────────────────────────────────────────────────────────────────────

// Add creates a new Task, appends it to the slice, and returns the saved value.
func (s *MemoryStore) Add(title, description string, priority Priority) Task {
	task := Task{
		ID:          s.nextID,
		Title:       title,
		Description: description,
		Completed:   false, // every new task starts as pending
		Priority:    priority,
		CreatedAt:   time.Now(), // record creation timestamp
		UpdatedAt:   time.Now(),
	}
	s.tasks = append(s.tasks, task) // append grows the slice automatically
	s.nextID++                      // guarantee uniqueness for the next Add
	return task
}

// List returns a copy of all tasks to prevent callers from mutating store data.
func (s *MemoryStore) List() []Task {
	result := make([]Task, len(s.tasks))
	copy(result, s.tasks) // shallow copy — safe because Task fields are value types
	return result
}

// ListByFilter returns tasks filtered by their completion status.
// filter accepts: "all" (default), "pending", or "done".
func (s *MemoryStore) ListByFilter(filter string) []Task {
	all := s.List()
	if filter == "pending" {
		filtered := []Task{}
		for _, t := range all {
			if !t.Completed {
				filtered = append(filtered, t)
			}
		}
		return filtered
	}
	if filter == "done" {
		filtered := []Task{}
		for _, t := range all {
			if t.Completed {
				filtered = append(filtered, t)
			}
		}
		return filtered
	}
	return all // "all" or any unrecognised value returns everything
}

// Complete marks the task with the given ID as done.
// Returns a descriptive error if the ID is not found.
func (s *MemoryStore) Complete(id TaskID) error {
	for i, task := range s.tasks {
		if task.ID == id {
			s.tasks[i].Completed = true
			s.tasks[i].UpdatedAt = time.Now()
			return nil // nil error = success in idiomatic Go
		}
	}
	// Error returned — caller is responsible for checking and handling it
	return fmt.Errorf("task %d not found", id)
}

// Delete removes the task with the given ID from the slice.
// It re-stitches the slice around the deleted element.
func (s *MemoryStore) Delete(id TaskID) error {
	for i, task := range s.tasks {
		if task.ID == id {
			// Combine everything before index i with everything after:
			// tasks[:i] = [0 .. i-1]    tasks[i+1:] = [i+1 .. end]
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

// GetByID retrieves a single task by its ID.
// Returns (task, true) when found, (zero Task, false) when not found.
// The two-value return is the idiomatic Go pattern for lookup operations.
func (s *MemoryStore) GetByID(id TaskID) (Task, bool) {
	for _, task := range s.tasks {
		if task.ID == id {
			return task, true
		}
	}
	return Task{}, false // zero value — empty struct
}

// Stats computes pending/done counts for the UI summary header.
func (s *MemoryStore) Stats() StoreStats {
	stats := StoreStats{Total: len(s.tasks)}
	for _, t := range s.tasks {
		if t.Completed {
			stats.Done++
		} else {
			stats.Pending++
		}
	}
	return stats
}
