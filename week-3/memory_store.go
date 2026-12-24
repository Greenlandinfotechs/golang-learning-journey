package main

import (
	"fmt"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// COMPOSITE TYPE — MemoryStore
// MemoryStore is an in-memory implementation of the TaskStore interface.
// tasks  — a slice of Task structs (composite type: slice of struct)
// nextID — a counter that increments with every Add call to ensure unique TaskIDs.
type MemoryStore struct {
	tasks  []Task
	nextID TaskID
}

// NewMemoryStore constructs and returns a ready-to-use MemoryStore.
// Returning a pointer (*MemoryStore) means all method calls share the same underlying data.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks:  []Task{},
		nextID: 1, // Start IDs at 1 for better UX
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// INTERFACE METHODS — MemoryStore satisfies TaskStore
// Add creates a new Task, appends it to the in-memory slice, and returns it.
func (s *MemoryStore) Add(title, description string, priority Priority) Task {
	task := Task{
		ID:          s.nextID,
		Title:       title,
		Description: description,
		Completed:   false,
		Priority:    priority,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	s.tasks = append(s.tasks, task)
	s.nextID++
	return task
}

// List returns a copy of all tasks.
func (s *MemoryStore) List() []Task {
	// Create a new slice of the same length and copy tasks into it
	result := make([]Task, len(s.tasks))
	copy(result, s.tasks)
	return result
}

// Complete finds a task by ID and marks it as done.
// Returns an error if no task with that ID exists.
func (s *MemoryStore) Complete(id TaskID) error {
	for i, task := range s.tasks {
		if task.ID == id {
			s.tasks[i].Completed = true       // modify the slice element directly
			s.tasks[i].UpdatedAt = time.Now() // optional: record update time
			return nil
		}
	}
	// If we reach here the ID was never found
	return fmt.Errorf("task %d not found", id)
}

// Delete removes a task from the slice by ID.
// It uses slice re-slicing to skip the target element.
func (s *MemoryStore) Delete(id TaskID) error {
	for i, task := range s.tasks {
		if task.ID == id {
			// Stitch the slice back together without the deleted element:
			// everything before index i + everything after index i
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

// Edit updates the title, description, and priority of an existing task.
// This satisfies the optional "edit a task" requirement.
func (s *MemoryStore) Edit(id TaskID, title, description string, priority Priority) error {
	for i, task := range s.tasks {
		if task.ID == id {
			s.tasks[i].Title = title
			s.tasks[i].Description = description
			s.tasks[i].Priority = priority
			s.tasks[i].UpdatedAt = time.Now() // optional: record edit time
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

// GetByID retrieves a single task by its ID.
// Returns (task, true) if found, or (zero Task, false) if not.
// The boolean return is the idiomatic Go pattern for "lookup" operations.
func (s *MemoryStore) GetByID(id TaskID) (Task, bool) {
	for _, task := range s.tasks {
		if task.ID == id {
			return task, true
		}
	}
	return Task{}, false // zero value of Task — empty struct
}
