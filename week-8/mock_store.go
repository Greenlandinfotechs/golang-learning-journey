package main

import (
	"context"
	"fmt"
	"sync"
)

// ─────────────────────────────────────────────────────────────────────────────
// MOCK STORE — for unit testing
//
// MockStore is a hand-written test double that implements TaskStore.
// It never touches PostgreSQL — all data lives in memory.
//
// Two things it does that neither PostgresStore nor MemoryStore do:
//   1. Records every call (CreateCalls, CompleteCalls, etc.) so tests can
//      assert "was this method called with the right arguments?"
//   2. Lets you pre-program errors (CreateErr, ListErr, etc.) so tests can
//      verify "does the handler respond correctly when the DB fails?"
//
// This is the mocking requirement of the task — proving that the interface
// design allows tests to run with zero database infrastructure.
// ─────────────────────────────────────────────────────────────────────────────

// MockStore is a controllable fake that satisfies TaskStore.
type MockStore struct {
	mu sync.Mutex

	// Pre-seeded data — set these before calling the store method under test
	Tasks     []Task
	StatsData StoreStats

	// Pre-programmed errors — set to simulate database failures
	CreateErr   error
	ListErr     error
	UpdateErr   error
	CompleteErr error
	DeleteErr   error
	PingErr     error

	// Call records — inspect after calling a handler to verify behaviour
	CreateCalls   []CreateCall
	UpdateCalls   []UpdateCall
	CompleteCalls []int
	DeleteCalls   []int
	ListFilters   []string
	ListUsernames []string
}

// CreateCall records the arguments passed to a single Create call.
type CreateCall struct {
	Username    string
	Title       string
	Description string
	Priority    Priority
}

// UpdateCall records the arguments passed to a single Update call.
type UpdateCall struct {
	ID          int
	Title       string
	Description string
	Priority    Priority
}

// ── TaskStore interface methods ───────────────────────────────────────────────

// Create records the call and returns CreateErr if set.
func (m *MockStore) Create(_ context.Context, username, title, description string, priority Priority) (Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.CreateCalls = append(m.CreateCalls, CreateCall{
		Username: username, Title: title, Description: description, Priority: priority,
	})

	if m.CreateErr != nil {
		return Task{}, m.CreateErr
	}

	task := Task{
		ID:          len(m.Tasks) + 1,
		Title:       title,
		Description: description,
		Priority:    priority,
	}
	m.Tasks = append(m.Tasks, task)
	return task, nil
}

// List records the filter used and returns m.Tasks (or ListErr if set).
func (m *MockStore) List(_ context.Context, username, filter string) ([]Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.ListFilters = append(m.ListFilters, filter)
	m.ListUsernames = append(m.ListUsernames, username)
	if m.ListErr != nil {
		return nil, m.ListErr
	}

	var result []Task
	for _, t := range m.Tasks {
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

// GetByID searches m.Tasks by ID.
func (m *MockStore) GetByID(_ context.Context, username string, id int) (Task, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, t := range m.Tasks {
		if t.ID == id {
			return t, true, nil
		}
	}
	return Task{}, false, nil
}

// Update records the call and modifies the task (or returns UpdateErr).
func (m *MockStore) Update(_ context.Context, username string, id int, title, description string, priority Priority) (Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.UpdateCalls = append(m.UpdateCalls, UpdateCall{ID: id, Title: title, Description: description, Priority: priority})
	if m.UpdateErr != nil {
		return Task{}, m.UpdateErr
	}
	for i, t := range m.Tasks {
		if t.ID == id {
			m.Tasks[i].Title = title
			m.Tasks[i].Description = description
			m.Tasks[i].Priority = priority
			return m.Tasks[i], nil
		}
	}
	return Task{}, fmt.Errorf("task %d not found", id)
}

// Complete records the call ID and marks the task done (or returns CompleteErr).
func (m *MockStore) Complete(_ context.Context, username string, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.CompleteCalls = append(m.CompleteCalls, id)
	if m.CompleteErr != nil {
		return m.CompleteErr
	}
	for i, t := range m.Tasks {
		if t.ID == id {
			m.Tasks[i].Completed = true
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

// Delete records the call ID and removes the task (or returns DeleteErr).
func (m *MockStore) Delete(_ context.Context, username string, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.DeleteCalls = append(m.DeleteCalls, id)
	if m.DeleteErr != nil {
		return m.DeleteErr
	}
	for i, t := range m.Tasks {
		if t.ID == id {
			m.Tasks = append(m.Tasks[:i], m.Tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

// Stats returns computed stats from m.Tasks (ignores StoreStats field).
func (m *MockStore) Stats(_ context.Context, username string) (StoreStats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	stats := StoreStats{Total: len(m.Tasks)}
	for _, t := range m.Tasks {
		if t.Completed {
			stats.Done++
		} else {
			stats.Pending++
		}
	}
	return stats, nil
}

// Ping returns PingErr (nil by default = healthy).
func (m *MockStore) Ping(_ context.Context) error { return m.PingErr }

// Close is a no-op for the mock.
func (m *MockStore) Close() error { return nil }
