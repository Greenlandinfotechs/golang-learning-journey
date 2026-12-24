package main

import (
	"context"
	"fmt"
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// SHARED TEST HELPERS
// ─────────────────────────────────────────────────────────────────────────────

// testCtx returns a background context for test use.
func testCtx() context.Context { return context.Background() }

// newSeededStore creates a MemoryStore pre-loaded with three known tasks.
func newSeededStore() *MemoryStore {
	s := NewMemoryStore()
	s.Create(testCtx(), "tester", "Buy groceries", "Rice and beans", PriorityHigh)
	s.Create(testCtx(), "tester", "Pay bill", "", PriorityMedium)
	s.Create(testCtx(), "tester", "Read Go docs", "Interfaces", PriorityLow)
	return s
}

// firstID returns the ID of the first task in the store.
func firstID(s *MemoryStore) int {
	tasks, _ := s.List(testCtx(), "tester", "all")
	if len(tasks) == 0 {
		panic("firstID: store is empty")
	}
	return tasks[0].ID
}

// ─────────────────────────────────────────────────────────────────────────────
// MEMORY STORE TESTS
// ─────────────────────────────────────────────────────────────────────────────

func TestMemoryStore_Create(t *testing.T) {
	s := NewMemoryStore()
	task, err := s.Create(testCtx(), "tester", "Test task", "desc", PriorityHigh)
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if task.ID == 0 {
		t.Error("Create() task ID should not be 0")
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

func TestMemoryStore_List_All(t *testing.T) {
	s := newSeededStore()
	tasks, err := s.List(testCtx(), "tester", "all")
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(tasks) != 3 {
		t.Errorf("List(all) = %d tasks, want 3", len(tasks))
	}
}

func TestMemoryStore_List_Empty(t *testing.T) {
	s := NewMemoryStore()
	tasks, _ := s.List(testCtx(), "tester", "all")
	if len(tasks) != 0 {
		t.Errorf("empty store List() = %d, want 0", len(tasks))
	}
}

func TestMemoryStore_List_Filter(t *testing.T) {
	s := newSeededStore()
	s.Complete(testCtx(), "tester", firstID(s)) // complete task 1

	tests := []struct {
		filter string
		want   int
	}{
		{"all", 3},
		{"pending", 2},
		{"done", 1},
		{"", 3}, // blank → all
	}
	for _, tt := range tests {
		t.Run("filter="+tt.filter, func(t *testing.T) {
			tasks, _ := s.List(testCtx(), "tester", tt.filter)
			if len(tasks) != tt.want {
				t.Errorf("List(%q) = %d, want %d", tt.filter, len(tasks), tt.want)
			}
		})
	}
}

func TestMemoryStore_GetByID_Found(t *testing.T) {
	s := newSeededStore()
	id := firstID(s)
	task, found, err := s.GetByID(testCtx(), "tester", id)
	if err != nil || !found {
		t.Fatalf("GetByID(%d) found=%v err=%v", id, found, err)
	}
	if task.ID != id {
		t.Errorf("GetByID returned wrong task: %d", task.ID)
	}
}

func TestMemoryStore_GetByID_NotFound(t *testing.T) {
	s := NewMemoryStore()
	_, found, err := s.GetByID(testCtx(), "tester", 999)
	if err != nil {
		t.Fatalf("GetByID(999) unexpected error: %v", err)
	}
	if found {
		t.Error("GetByID(999) should return found=false")
	}
}

func TestMemoryStore_Complete(t *testing.T) {
	s := newSeededStore()
	id := firstID(s)
	if err := s.Complete(testCtx(), "tester", id); err != nil {
		t.Fatalf("Complete(%d) error: %v", id, err)
	}
	task, _, _ := s.GetByID(testCtx(), "tester", id)
	if !task.Completed {
		t.Error("Complete() task.Completed should be true")
	}
}

func TestMemoryStore_Complete_NotFound(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Complete(testCtx(), "tester", 999); err == nil {
		t.Error("Complete(999) should return error")
	}
}

func TestMemoryStore_Delete(t *testing.T) {
	s := newSeededStore()
	id := firstID(s)
	if err := s.Delete(testCtx(), "tester", id); err != nil {
		t.Fatalf("Delete(%d) error: %v", id, err)
	}
	tasks, _ := s.List(testCtx(), "tester", "all")
	if len(tasks) != 2 {
		t.Errorf("after Delete len = %d, want 2", len(tasks))
	}
	_, found, _ := s.GetByID(testCtx(), "tester", id)
	if found {
		t.Error("deleted task should not be findable")
	}
}

func TestMemoryStore_Delete_NotFound(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Delete(testCtx(), "tester", 999); err == nil {
		t.Error("Delete(999) should return error")
	}
}

func TestMemoryStore_Stats(t *testing.T) {
	s := newSeededStore()
	s.Complete(testCtx(), "tester", firstID(s))
	stats, err := s.Stats(testCtx(), "tester")
	if err != nil {
		t.Fatalf("Stats() error: %v", err)
	}
	if stats.Total != 3 || stats.Done != 1 || stats.Pending != 2 {
		t.Errorf("Stats = %+v, want Total=3 Done=1 Pending=2", stats)
	}
}

func TestMemoryStore_InterfaceCompliance(t *testing.T) {
	// Compile-time assertion: *MemoryStore must satisfy TaskStore.
	// If any method is missing the build fails here with a clear message.
	var _ TaskStore = NewMemoryStore()
}

// ─────────────────────────────────────────────────────────────────────────────
// MOCK STORE TESTS
// Verifies that the mock records calls correctly — important because
// if the mock is broken, handler tests that rely on it will also be wrong.
// ─────────────────────────────────────────────────────────────────────────────

func TestMockStore_RecordsCreateCalls(t *testing.T) {
	m := &MockStore{}
	m.Create(testCtx(), "tester", "Task A", "desc", PriorityHigh)
	m.Create(testCtx(), "tester", "Task B", "", PriorityLow)

	if len(m.CreateCalls) != 2 {
		t.Errorf("expected 2 CreateCalls, got %d", len(m.CreateCalls))
	}
	if m.CreateCalls[0].Title != "Task A" {
		t.Errorf("first call title = %q, want Task A", m.CreateCalls[0].Title)
	}
}

func TestMockStore_ReturnsCreateError(t *testing.T) {
	m := &MockStore{CreateErr: fmt.Errorf("DB connection lost")}
	_, err := m.Create(testCtx(), "tester", "Task", "", PriorityMedium)
	if err == nil {
		t.Error("expected CreateErr to be surfaced, got nil")
	}
}

func TestMockStore_RecordsCompleteCalls(t *testing.T) {
	m := &MockStore{Tasks: []Task{{ID: 1, Title: "Test"}}}
	m.Complete(testCtx(), "tester", 1)
	if len(m.CompleteCalls) != 1 || m.CompleteCalls[0] != 1 {
		t.Errorf("CompleteCalls = %v, want [1]", m.CompleteCalls)
	}
}

func TestMockStore_FiltersPendingTasks(t *testing.T) {
	m := &MockStore{Tasks: []Task{
		{ID: 1, Completed: false},
		{ID: 2, Completed: true},
	}}
	tasks, _ := m.List(testCtx(), "tester", "pending")
	if len(tasks) != 1 || tasks[0].ID != 1 {
		t.Errorf("List(pending) with mock = %v, want [task 1]", tasks)
	}
}

func TestMockStore_InterfaceCompliance(t *testing.T) {
	var _ TaskStore = &MockStore{}
}
