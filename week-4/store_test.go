package main

import (
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// HELPER — newSeededStore
// Gives every test a fresh, consistent starting state with 3 known tasks.
// ─────────────────────────────────────────────────────────────────────────────
func newSeededStore() *MemoryStore {
	s := NewMemoryStore()
	s.Add("Buy groceries", "Rice and beans", PriorityHigh)
	s.Add("Pay electricity", "", PriorityMedium)
	s.Add("Read Go docs", "Templates focus", PriorityLow)
	return s
}

// ─── TestAdd ──────────────────────────────────────────────────────────────────

func TestAdd(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		priority    Priority
		wantID      TaskID
	}{
		{"first task", "Task A", "Desc A", PriorityHigh, 1},
		{"second task", "Task B", "", PriorityMedium, 2},
		{"third task", "Task C", "Desc C", PriorityLow, 3},
	}

	store := NewMemoryStore()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := store.Add(tt.title, tt.description, tt.priority)

			if task.ID != tt.wantID {
				t.Errorf("Add() ID = %d, want %d", task.ID, tt.wantID)
			}
			if task.Title != tt.title {
				t.Errorf("Add() Title = %q, want %q", task.Title, tt.title)
			}
			if task.Completed {
				t.Error("Add() new task should not be completed")
			}
			if task.Priority != tt.priority {
				t.Errorf("Add() Priority = %q, want %q", task.Priority, tt.priority)
			}
			if task.CreatedAt.IsZero() {
				t.Error("Add() CreatedAt should be set")
			}
		})
	}
}

// ─── TestList ─────────────────────────────────────────────────────────────────

func TestList(t *testing.T) {
	t.Run("empty store returns empty slice", func(t *testing.T) {
		s := NewMemoryStore()
		if tasks := s.List(); len(tasks) != 0 {
			t.Errorf("List() len = %d, want 0", len(tasks))
		}
	})

	t.Run("returns all added tasks", func(t *testing.T) {
		s := newSeededStore()
		if tasks := s.List(); len(tasks) != 3 {
			t.Errorf("List() len = %d, want 3", len(tasks))
		}
	})

	t.Run("returned slice is a safe copy", func(t *testing.T) {
		s := newSeededStore()
		tasks := s.List()
		tasks[0].Title = "MUTATED"
		if s.List()[0].Title == "MUTATED" {
			t.Error("List() should return a copy — mutating it must not affect the store")
		}
	})
}

// ─── TestListByFilter ─────────────────────────────────────────────────────────

func TestListByFilter(t *testing.T) {
	s := newSeededStore()
	s.Complete(1) // task 1 is now done; tasks 2 & 3 are pending

	tests := []struct {
		filter    string
		wantCount int
	}{
		{"all", 3},
		{"pending", 2},
		{"done", 1},
		{"", 3},        // empty string defaults to all
		{"unknown", 3}, // unknown string defaults to all
	}

	for _, tt := range tests {
		t.Run("filter="+tt.filter, func(t *testing.T) {
			tasks := s.ListByFilter(tt.filter)
			if len(tasks) != tt.wantCount {
				t.Errorf("ListByFilter(%q) = %d tasks, want %d", tt.filter, len(tasks), tt.wantCount)
			}
		})
	}
}

// ─── TestComplete ─────────────────────────────────────────────────────────────

func TestComplete(t *testing.T) {
	t.Run("marks an existing task as completed", func(t *testing.T) {
		s := newSeededStore()
		if err := s.Complete(1); err != nil {
			t.Fatalf("Complete(1) unexpected error: %v", err)
		}
		task, _ := s.GetByID(1)
		if !task.Completed {
			t.Error("Complete(1) task.Completed should be true")
		}
		if task.UpdatedAt.IsZero() {
			t.Error("Complete() should refresh UpdatedAt")
		}
	})

	t.Run("returns error for missing ID", func(t *testing.T) {
		s := newSeededStore()
		if err := s.Complete(999); err == nil {
			t.Error("Complete(999) expected an error, got nil")
		}
	})
}

// ─── TestDelete ───────────────────────────────────────────────────────────────

func TestDelete(t *testing.T) {
	t.Run("removes the correct task", func(t *testing.T) {
		s := newSeededStore()
		if err := s.Delete(2); err != nil {
			t.Fatalf("Delete(2) unexpected error: %v", err)
		}
		if tasks := s.List(); len(tasks) != 2 {
			t.Errorf("after Delete(2) len = %d, want 2", len(tasks))
		}
		if _, found := s.GetByID(2); found {
			t.Error("Delete(2) task should not be findable afterwards")
		}
	})

	t.Run("sibling tasks are untouched", func(t *testing.T) {
		s := newSeededStore()
		s.Delete(2)
		if _, ok := s.GetByID(1); !ok {
			t.Error("task 1 should still exist after deleting task 2")
		}
		if _, ok := s.GetByID(3); !ok {
			t.Error("task 3 should still exist after deleting task 2")
		}
	})

	t.Run("returns error for missing ID", func(t *testing.T) {
		s := newSeededStore()
		if err := s.Delete(999); err == nil {
			t.Error("Delete(999) expected an error, got nil")
		}
	})
}

// ─── TestGetByID ──────────────────────────────────────────────────────────────

func TestGetByID(t *testing.T) {
	s := newSeededStore()
	tests := []struct {
		id        TaskID
		wantFound bool
	}{
		{1, true},
		{3, true},
		{0, false},
		{999, false},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			_, found := s.GetByID(tt.id)
			if found != tt.wantFound {
				t.Errorf("GetByID(%d) found = %v, want %v", tt.id, found, tt.wantFound)
			}
		})
	}
}

// ─── TestStats ────────────────────────────────────────────────────────────────

func TestStats(t *testing.T) {
	s := newSeededStore()
	s.Complete(1)
	s.Complete(3)

	stats := s.Stats()
	if stats.Total != 3 {
		t.Errorf("Stats.Total = %d, want 3", stats.Total)
	}
	if stats.Done != 2 {
		t.Errorf("Stats.Done = %d, want 2", stats.Done)
	}
	if stats.Pending != 1 {
		t.Errorf("Stats.Pending = %d, want 1", stats.Pending)
	}
}

// ─── TestStatusLabel ──────────────────────────────────────────────────────────

func TestStatusLabel(t *testing.T) {
	tests := []struct {
		completed bool
		want      string
	}{
		{false, "⬜ Pending"},
		{true, "✅ Done"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			task := Task{Completed: tt.completed}
			if got := task.StatusLabel(); got != tt.want {
				t.Errorf("StatusLabel() = %q, want %q", got, tt.want)
			}
		})
	}
}

// ─── TestFormattedDate ────────────────────────────────────────────────────────

func TestFormattedDate(t *testing.T) {
	s := newSeededStore()
	task, _ := s.GetByID(1)
	date := task.FormattedDate()
	if date == "" {
		t.Error("FormattedDate() should not return an empty string")
	}
}

// ─── TestInterfaceCompliance ──────────────────────────────────────────────────

// This compile-time assertion confirms that *MemoryStore satisfies TaskStore.
// If any method is missing the build fails here with a clear message.
func TestInterfaceCompliance(t *testing.T) {
	var _ TaskStore = NewMemoryStore()
}

// ─── TestFullWorkflow (integration) ──────────────────────────────────────────

func TestFullWorkflow(t *testing.T) {
	s := NewMemoryStore()

	t1 := s.Add("Task One", "", PriorityHigh)
	t2 := s.Add("Task Two", "With detail", PriorityLow)
	_ = s.Add("Task Three", "", PriorityMedium)

	if len(s.List()) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(s.List()))
	}

	// Complete t1
	if err := s.Complete(t1.ID); err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	task1, _ := s.GetByID(t1.ID)
	if !task1.Completed {
		t.Error("t1 should be completed")
	}

	// Filter: 1 done, 2 pending
	if got := s.ListByFilter("done"); len(got) != 1 {
		t.Errorf("expected 1 done, got %d", len(got))
	}
	if got := s.ListByFilter("pending"); len(got) != 2 {
		t.Errorf("expected 2 pending, got %d", len(got))
	}

	// Delete t2
	if err := s.Delete(t2.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if len(s.List()) != 2 {
		t.Fatalf("expected 2 after delete, got %d", len(s.List()))
	}
	if _, found := s.GetByID(t2.ID); found {
		t.Error("deleted task should not be findable")
	}

	// Stats check
	stats := s.Stats()
	if stats.Total != 2 || stats.Done != 1 || stats.Pending != 1 {
		t.Errorf("unexpected stats: %+v", stats)
	}
}
