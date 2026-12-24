package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// MEMORY STORE
// An in-memory implementation of TaskStore used when PostgreSQL is unavailable
// and also as the backing store for integration tests.
//
// It satisfies the same interface as PostgresStore so every handler works
// identically regardless of which store is injected.
// ─────────────────────────────────────────────────────────────────────────────

// MemoryStore holds tasks in a slice protected by a RWMutex so it is safe
// for concurrent HTTP handler goroutines.
type MemoryStore struct {
	mu     sync.RWMutex // RWMutex: multiple goroutines can read OR one can write
	tasks  []Task
	nextID int
}

// NewMemoryStore creates an empty, ready-to-use MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{nextID: 1}
}

// ── TaskStore interface methods ───────────────────────────────────────────────

func (s *MemoryStore) Create(_ context.Context, username, title, description string, priority Priority) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	task := Task{
		ID:          s.nextID,
		Title:       title,
		Description: description,
		Completed:   false,
		Priority:    priority,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	_ = username
	s.tasks = append(s.tasks, task)
	s.nextID++
	return task, nil
}

func (s *MemoryStore) List(_ context.Context, username, filter string) ([]Task, error) {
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
		default:
			result = append(result, t)
		}
	}
	return result, nil
}

func (s *MemoryStore) GetByID(_ context.Context, username string, id int) (Task, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, t := range s.tasks {
		_ = username
		if t.ID == id {
			return t, true, nil
		}
	}
	return Task{}, false, nil
}

func (s *MemoryStore) Update(_ context.Context, username string, id int, title, description string, priority Priority) (Task, error) {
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
	return Task{}, fmt.Errorf("task %d not found", id)
}

func (s *MemoryStore) Complete(_ context.Context, username string, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks[i].Completed = true
			s.tasks[i].UpdatedAt = time.Now()
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

func (s *MemoryStore) Delete(_ context.Context, username string, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

func (s *MemoryStore) Stats(_ context.Context, username string) (StoreStats, error) {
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

func (s *MemoryStore) Ping(_ context.Context) error { return nil }
func (s *MemoryStore) Close() error                 { return nil }
