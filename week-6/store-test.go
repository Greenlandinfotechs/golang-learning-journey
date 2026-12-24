package main

import (
	"context"
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// HELPERS shared across test files
// ─────────────────────────────────────────────────────────────────────────────

// testCtx returns a background context for use in tests.
// Using a helper keeps tests clean and makes it easy to add timeouts later.
func testCtx() context.Context {
	return context.Background()
}

// newSeededStore creates a MemoryStore and seeds it with three known tasks.
// Every test that needs an initial state calls this rather than repeating setup.
func newSeededStore() *MemoryStore {
	s := NewMemoryStore()
	s.Create(testCtx(), "Buy groceries", "Rice and beans", PriorityHigh)
	s.Create(testCtx(), "Pay bill", "", PriorityMedium)
	s.Create(testCtx(), "Read Go docs", "Interfaces", PriorityLow)
	return s
}

// firstID returns the ID of the first task in the store (or "" if empty).
func firstID(s *MemoryStore) string {
	tasks, _ := s.List(testCtx(), "all")
	if len(tasks) == 0 {
		return ""
	}
	return tasks[0].ID
}

// ─────────────────────────────────────────────────────────────────────────────
// MEMORY STORE TESTS
// ─────────────────────────────────────────────────────────────────────────────

func TestMemoryStore_Create(t *testing.T) {
	s := NewMemoryStore()

	task, err := s.Create(testCtx(), "Test task", "desc", PriorityHigh)
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if task.ID == "" {
		t.Error("Create() task ID should not be empty")
	}
	if task.Completed {
		t.Error("Create() new task should not be completed")
	}
	if task.CreatedAt.IsZero() {
		t.Error("Create() CreatedAt should be set")
	}
	if task.Priority != PriorityHigh {
		t.Errorf("Create() Priority = %q, want High", task.Priority)
	}
}

func TestMemoryStore_List(t *testing.T) {
	t.Run("empty store returns empty slice", func(t *testing.T) {
		s := NewMemoryStore()
		tasks, err := s.List(testCtx(), "all")
		if err != nil {
			t.Fatalf("List() unexpected error: %v", err)
		}
		if len(tasks) != 0 {
			t.Errorf("List() len = %d, want 0", len(tasks))
		}
	})

	t.Run("returns all seeded tasks", func(t *testing.T) {
		s := newSeededStore()
		tasks, _ := s.List(testCtx(), "all")
		if len(tasks) != 3 {
			t.Errorf("List(all) = %d tasks, want 3", len(tasks))
		}
	})

	t.Run("filter pending", func(t *testing.T) {
		s := newSeededStore()
		s.Complete(testCtx(), firstID(s))
		tasks, _ := s.List(testCtx(), "pending")
		if len(tasks) != 2 {
			t.Errorf("List(pending) = %d, want 2", len(tasks))
		}
	})

	t.Run("filter done", func(t *testing.T) {
		s := newSeededStore()
		s.Complete(testCtx(), firstID(s))
		tasks, _ := s.List(testCtx(), "done")
		if len(tasks) != 1 {
			t.Errorf("List(done) = %d, want 1", len(tasks))
		}
	})
}

func TestMemoryStore_GetByID(t *testing.T) {
	s := newSeededStore()
	id := firstID(s)

	task, found, err := s.GetByID(testCtx(), id)
	if err != nil {
		t.Fatalf("GetByID() unexpected error: %v", err)
	}
	if !found {
		t.Fatalf("GetByID() should find seeded task with ID %q", id)
	}
	if task.ID != id {
		t.Errorf("GetByID() ID = %q, want %q", task.ID, id)
	}
}

func TestMemoryStore_GetByID_NotFound(t *testing.T) {
	s := NewMemoryStore()
	_, found, err := s.GetByID(testCtx(), "does-not-exist")
	if err != nil {
		t.Fatalf("GetByID() unexpected error: %v", err)
	}
	if found {
		t.Error("GetByID() should return found=false for unknown ID")
	}
}

func TestMemoryStore_Complete(t *testing.T) {
	s := newSeededStore()
	id := firstID(s)

	if err := s.Complete(testCtx(), id); err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}

	task, _, _ := s.GetByID(testCtx(), id)
	if !task.Completed {
		t.Error("Complete() task should be marked as completed")
	}
}

func TestMemoryStore_Complete_NotFound(t *testing.T) {
	s := NewMemoryStore()
	err := s.Complete(testCtx(), "ghost-id")
	if err == nil {
		t.Error("Complete() should return error for unknown ID")
	}
}

func TestMemoryStore_Delete(t *testing.T) {
	s := newSeededStore()
	id := firstID(s)

	if err := s.Delete(testCtx(), id); err != nil {
		t.Fatalf("Delete() unexpected error: %v", err)
	}

	tasks, _ := s.List(testCtx(), "all")
	if len(tasks) != 2 {
		t.Errorf("after Delete() len = %d, want 2", len(tasks))
	}
	_, found, _ := s.GetByID(testCtx(), id)
	if found {
		t.Error("Delete() task should not be findable afterwards")
	}
}

func TestMemoryStore_Delete_NotFound(t *testing.T) {
	s := NewMemoryStore()
	err := s.Delete(testCtx(), "ghost-id")
	if err == nil {
		t.Error("Delete() should return error for unknown ID")
	}
}

func TestMemoryStore_Stats(t *testing.T) {
	s := newSeededStore()
	id := firstID(s)
	s.Complete(testCtx(), id)

	stats, err := s.Stats(testCtx())
	if err != nil {
		t.Fatalf("Stats() unexpected error: %v", err)
	}
	if stats.Total != 3 {
		t.Errorf("Stats.Total = %d, want 3", stats.Total)
	}
	if stats.Done != 1 {
		t.Errorf("Stats.Done = %d, want 1", stats.Done)
	}
	if stats.Pending != 2 {
		t.Errorf("Stats.Pending = %d, want 2", stats.Pending)
	}
}

func TestMemoryStore_Ping(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Ping(testCtx()); err != nil {
		t.Errorf("Ping() unexpected error: %v", err)
	}
}

func TestMemoryStore_InterfaceCompliance(t *testing.T) {
	// Compile-time check: *MemoryStore must satisfy TaskStore.
	// If any method is missing the build fails here with a clear message.
	var _ TaskStore = NewMemoryStore()
}

// ─────────────────────────────────────────────────────────────────────────────
// MOCK STORE TESTS
// ─────────────────────────────────────────────────────────────────────────────

func TestMockStore_Create(t *testing.T) {
	m := &MockStore{}

	task, err := m.Create(testCtx(), "Task A", "desc", PriorityHigh)
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if len(m.CreateCalls) != 1 {
		t.Errorf("Create() should record call, got %d calls", len(m.CreateCalls))
	}
	if m.CreateCalls[0].Title != "Task A" {
		t.Errorf("Create() recorded title = %q, want Task A", m.CreateCalls[0].Title)
	}
	if task.ID == "" {
		t.Error("Create() returned task ID should not be empty")
	}
}

func TestMockStore_RecordsCallsAndReturnsErrors(t *testing.T) {
	m := &MockStore{CreateErr: testErr()}

	_, err := m.Create(testCtx(), "Task", "", PriorityMedium)
	if err != testErr() {
		t.Errorf("Create() should return CreateErr, got %v", err)
	}
	if len(m.CreateCalls) == 0 {
		t.Error("Create() should record call even when returning error")
	}
}

func TestMockStore_ListFiltering(t *testing.T) {
	m := &MockStore{
		Tasks: []Task{
			{ID: "1", Completed: false},
			{ID: "2", Completed: true},
		},
	}

	m.List(testCtx(), "pending")
	if len(m.ListFilters) != 1 || m.ListFilters[0] != "pending" {
		t.Error("List() should record filter argument")
	}
}

func TestMockStore_CompleteAndDelete(t *testing.T) {
	m := &MockStore{
		Tasks: []Task{{ID: "abc", Completed: false}},
	}

	m.Complete(testCtx(), "abc")
	if len(m.CompleteCalls) != 1 || m.CompleteCalls[0] != "abc" {
		t.Error("Complete() should record calls")
	}

	m.Delete(testCtx(), "abc")
	if len(m.DeleteCalls) != 1 || m.DeleteCalls[0] != "abc" {
		t.Error("Delete() should record calls")
	}
}

func testErr() error {
	return &testError{}
}

type testError struct{}

func (e *testError) Error() string {
	return "test error"
}
