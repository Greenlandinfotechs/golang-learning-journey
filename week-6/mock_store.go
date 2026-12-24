package main

import (
	"context"
	"fmt"
	"sync"
)

// ─────────────────────────────────────────────────────────────────────────────
// MOCK STORE
//
// MockStore is a hand-written mock that implements TaskStore.
// It is used exclusively in tests — never in production.
//
// WHY MOCKING MATTERS:
//   Without a mock, tests need a real MongoDB connection. That means:
//     - Tests fail if MongoDB isn't running
//     - Tests are slow (network round-trips)
//     - Tests leave data in the database
//
//   With a mock, tests:
//     - Run instantly (no network)
//     - Work anywhere — CI, laptops, no database needed
//     - Are fully deterministic — you control the data exactly
//
// HOW IT WORKS:
//   MockStore records every call and lets you pre-program responses.
//   Tests can then assert on *what was called* and *with what arguments*.
// ─────────────────────────────────────────────────────────────────────────────

// MockStore is a controllable fake implementation of TaskStore.
type MockStore struct {
	mu sync.Mutex

	// Pre-programmed responses — set these in your test to control behaviour
	Tasks       []Task     // returned by List and GetByID
	StatsData   StoreStats // returned by Stats
	CreateErr   error      // if non-nil, Create returns this error
	ListErr     error      // if non-nil, List returns this error
	CompleteErr error      // if non-nil, Complete returns this error
	DeleteErr   error      // if non-nil, Delete returns this error
	PingErr     error      // if non-nil, Ping returns this error

	// Call recording — inspect these in your tests to verify behaviour
	CreateCalls   []CreateCall // every Create invocation
	UpdateCalls   []UpdateCall // every Update invocation
	CompleteCalls []string     // every id passed to Complete
	DeleteCalls   []string     // every id passed to Delete
	ListFilters   []string     // every filter passed to List
}

// UpdateCall records the arguments passed to a single Update invocation.
type UpdateCall struct {
	ID          string
	Title       string
	Description string
	Priority    Priority
}

// CreateCall records the arguments passed to a single Create invocation.
type CreateCall struct {
	Title       string
	Description string
	Priority    Priority
}

// ── TaskStore interface implementation ────────────────────────────────────────

// Create records the call and returns an error if CreateErr is set.
// Otherwise it appends a fake task to Tasks and returns it.
func (m *MockStore) Create(_ context.Context, title, description string, priority Priority) (Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Record the call so tests can assert on it
	m.CreateCalls = append(m.CreateCalls, CreateCall{
		Title:       title,
		Description: description,
		Priority:    priority,
	})

	if m.CreateErr != nil {
		return Task{}, m.CreateErr
	}

	// Build a fake task with a predictable ID
	task := Task{
		ID:          fmt.Sprintf("mock-%d", len(m.Tasks)+1),
		Title:       title,
		Description: description,
		Priority:    priority,
		Completed:   false,
	}
	m.Tasks = append(m.Tasks, task)
	return task, nil
}

// List records the filter and returns m.Tasks (or ListErr if set).
func (m *MockStore) List(_ context.Context, filter string) ([]Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.ListFilters = append(m.ListFilters, filter)

	if m.ListErr != nil {
		return nil, m.ListErr
	}

	// Apply the same filter logic the real stores use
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
func (m *MockStore) GetByID(_ context.Context, id string) (Task, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, t := range m.Tasks {
		if t.ID == id {
			return t, true, nil
		}
	}
	return Task{}, false, nil
}

// Update records the call and replaces the editable fields in m.Tasks.
func (m *MockStore) Update(_ context.Context, id, title, description string, priority Priority) (Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.UpdateCalls = append(m.UpdateCalls, UpdateCall{ID: id, Title: title, Description: description, Priority: priority})

	for i, t := range m.Tasks {
		if t.ID == id {
			m.Tasks[i].Title = title
			m.Tasks[i].Description = description
			m.Tasks[i].Priority = priority
			return m.Tasks[i], nil
		}
	}
	return Task{}, fmt.Errorf("task %q not found", id)
}

// Complete records the call and marks the task as done in m.Tasks.
func (m *MockStore) Complete(_ context.Context, id string) error {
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
	return fmt.Errorf("task %q not found", id)
}

// Delete records the call and removes the task from m.Tasks.
func (m *MockStore) Delete(_ context.Context, id string) error {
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
	return fmt.Errorf("task %q not found", id)
}

// Stats returns StoreStats computed from m.Tasks (ignores StoreStats field).
func (m *MockStore) Stats(_ context.Context) (StoreStats, error) {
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
func (m *MockStore) Close(_ context.Context) error { return nil }
