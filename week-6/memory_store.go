package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// MEMORY STORE
//
// A fully-featured in-memory implementation of TaskStore.
// It serves two purposes:
//   1. Fallback when MongoDB is not available (development / demo mode)
//   2. Fast, zero-dependency store for integration tests
//
// It satisfies the exact same TaskStore interface as MongoStore, so every
// handler works identically regardless of which store is injected.
// ─────────────────────────────────────────────────────────────────────────────

// MemoryStore holds tasks in a Go slice protected by a RWMutex so it is safe
// for concurrent access (multiple goroutines from the HTTP server).
type MemoryStore struct {
	mu     sync.RWMutex // RWMutex: many readers OR one writer at a time
	tasks  []Task
	nextID int
}

// NewMemoryStore creates an empty MemoryStore ready to use.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{nextID: 1}
}

// ── TaskStore interface methods ───────────────────────────────────────────────

// Create adds a new task to the in-memory slice.
// context is accepted but not used — keeps the signature compatible with MongoStore.
func (s *MemoryStore) Create(_ context.Context, title, description string, priority Priority) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task := Task{
		ID:          fmt.Sprintf("%d", s.nextID),
		Title:       title,
		Description: description,
		Completed:   false,
		Priority:    priority,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	s.tasks = append(s.tasks, task)
	s.nextID++
	return task, nil
}

// List returns tasks filtered by "all", "pending", or "done".
func (s *MemoryStore) List(_ context.Context, filter string) ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []Task
	for _, t := range s.tasks {
		switch filter {
		case "pending":
			if !t.Completed {
				result = append(result, t)
			}
		case "done":
			if t.Completed {
				result = append(result, t)
			}
		default: // "all" or empty
			result = append(result, t)
		}
	}
	return result, nil
}

// GetByID finds a task by its string ID.
func (s *MemoryStore) GetByID(_ context.Context, id string) (Task, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, t := range s.tasks {
		if t.ID == id {
			return t, true, nil
		}
	}
	return Task{}, false, nil
}

// Update replaces the editable fields of an existing task.
func (s *MemoryStore) Update(_ context.Context, id, title, description string, priority Priority) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks[i].Title = title
			s.tasks[i].Description = description
			s.tasks[i].Priority = priority
			s.tasks[i].UpdatedAt = time.Now()
			return s.tasks[i], nil
		}
	}
	return Task{}, fmt.Errorf("task %q not found", id)
}

// Complete marks the task with the given ID as done.
func (s *MemoryStore) Complete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks[i].Completed = true
			s.tasks[i].UpdatedAt = time.Now()
			return nil
		}
	}
	return fmt.Errorf("task %q not found", id)
}

// Delete removes the task with the given ID.
func (s *MemoryStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task %q not found", id)
}

// Stats counts total, pending, and done tasks.
func (s *MemoryStore) Stats(_ context.Context) (StoreStats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := StoreStats{Total: len(s.tasks)}
	for _, t := range s.tasks {
		if t.Completed {
			stats.Done++
		} else {
			stats.Pending++
		}
	}
	return stats, nil
}

// Ping always succeeds for in-memory storage — there's no network to check.
func (s *MemoryStore) Ping(_ context.Context) error { return nil }

// Close is a no-op for in-memory storage — nothing to disconnect.
func (s *MemoryStore) Close(_ context.Context) error { return nil }
