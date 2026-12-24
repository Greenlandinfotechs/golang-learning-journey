package main

import (
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// HELPER — newSeededStore
// Creates a fresh MemoryStore with predictable tasks so every test starts
// from a known, consistent state.
// ─────────────────────────────────────────────────────────────────────────────
func newSeededStore() *MemoryStore {
	s := NewMemoryStore()
	s.Add("Buy groceries", "Rice and beans", PriorityHigh)
	s.Add("Pay electricity", "", PriorityMedium)
	s.Add("Read docs", "Go interfaces", PriorityLow)
	return s
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — Add
// ─────────────────────────────────────────────────────────────────────────────
func TestAdd(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		priority    Priority
		wantID      TaskID
	}{
		{"first task", "Buy rice", "Long grain", PriorityHigh, 1},
		{"second task", "Pay bill", "", PriorityMedium, 2},
		{"third task", "Read book", "Chapter 1", PriorityLow, 3},
	}

	store := NewMemoryStore()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := store.Add(tt.title, tt.description, tt.priority)

			// ID should auto-increment correctly
			if task.ID != tt.wantID {
				t.Errorf("Add() ID = %d, want %d", task.ID, tt.wantID)
			}
			// Title should be stored as-is
			if task.Title != tt.title {
				t.Errorf("Add() Title = %q, want %q", task.Title, tt.title)
			}
			// New tasks must start as incomplete
			if task.Completed {
				t.Error("Add() new task should not be completed")
			}
			// Priority should be stored correctly
			if task.Priority != tt.priority {
				t.Errorf("Add() Priority = %q, want %q", task.Priority, tt.priority)
			}
			// Timestamps should be populated
			if task.CreatedAt.IsZero() {
				t.Error("Add() CreatedAt should not be zero")
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — List
// ─────────────────────────────────────────────────────────────────────────────
func TestList(t *testing.T) {
	t.Run("empty store returns empty slice", func(t *testing.T) {
		store := NewMemoryStore()
		tasks := store.List()
		if len(tasks) != 0 {
			t.Errorf("List() len = %d, want 0", len(tasks))
		}
	})

	t.Run("returns all added tasks", func(t *testing.T) {
		store := newSeededStore() // 3 seeded tasks
		tasks := store.List()
		if len(tasks) != 3 {
			t.Errorf("List() len = %d, want 3", len(tasks))
		}
	})

	t.Run("returned slice is a copy — mutations do not affect store", func(t *testing.T) {
		store := newSeededStore()
		tasks := store.List()
		tasks[0].Title = "MUTATED" // change the copy
		// The store's internal data must be unchanged
		original := store.List()
		if original[0].Title == "MUTATED" {
			t.Error("List() should return a copy, not a reference to internal data")
		}
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — Complete
// ─────────────────────────────────────────────────────────────────────────────
func TestComplete(t *testing.T) {
	t.Run("marks an existing task as completed", func(t *testing.T) {
		store := newSeededStore()
		if err := store.Complete(1); err != nil {
			t.Fatalf("Complete(1) unexpected error: %v", err)
		}
		task, _ := store.GetByID(1)
		if !task.Completed {
			t.Error("Complete(1) task should be marked completed")
		}
		// UpdatedAt should be refreshed
		if task.UpdatedAt.IsZero() {
			t.Error("Complete() should update UpdatedAt timestamp")
		}
	})

	t.Run("returns error for non-existent ID", func(t *testing.T) {
		store := newSeededStore()
		err := store.Complete(999)
		if err == nil {
			t.Error("Complete(999) expected an error, got nil")
		}
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — Delete
// ─────────────────────────────────────────────────────────────────────────────
func TestDelete(t *testing.T) {
	t.Run("removes a task from the store", func(t *testing.T) {
		store := newSeededStore() // 3 tasks
		if err := store.Delete(2); err != nil {
			t.Fatalf("Delete(2) unexpected error: %v", err)
		}
		tasks := store.List()
		if len(tasks) != 2 {
			t.Errorf("Delete() store len = %d, want 2", len(tasks))
		}
		// Confirm the deleted task is truly gone
		_, found := store.GetByID(2)
		if found {
			t.Error("Delete(2) task should not be findable after deletion")
		}
	})

	t.Run("returns error for non-existent ID", func(t *testing.T) {
		store := newSeededStore()
		err := store.Delete(999)
		if err == nil {
			t.Error("Delete(999) expected an error, got nil")
		}
	})

	t.Run("remaining tasks are intact after delete", func(t *testing.T) {
		store := newSeededStore()
		store.Delete(2)
		// IDs 1 and 3 should still be there
		_, found1 := store.GetByID(1)
		_, found3 := store.GetByID(3)
		if !found1 || !found3 {
			t.Error("Delete() should only remove the specified task")
		}
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — Edit (optional requirement)
// ─────────────────────────────────────────────────────────────────────────────
func TestEdit(t *testing.T) {
	t.Run("updates title, description, and priority", func(t *testing.T) {
		store := newSeededStore()
		err := store.Edit(1, "Buy fresh groceries", "Add tomatoes", PriorityMedium)
		if err != nil {
			t.Fatalf("Edit(1) unexpected error: %v", err)
		}
		task, _ := store.GetByID(1)
		if task.Title != "Buy fresh groceries" {
			t.Errorf("Edit() Title = %q, want %q", task.Title, "Buy fresh groceries")
		}
		if task.Description != "Add tomatoes" {
			t.Errorf("Edit() Description = %q, want %q", task.Description, "Add tomatoes")
		}
		if task.Priority != PriorityMedium {
			t.Errorf("Edit() Priority = %q, want %q", task.Priority, PriorityMedium)
		}
	})

	t.Run("returns error for non-existent ID", func(t *testing.T) {
		store := newSeededStore()
		err := store.Edit(999, "Ghost task", "", PriorityLow)
		if err == nil {
			t.Error("Edit(999) expected an error, got nil")
		}
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — GetByID
// ─────────────────────────────────────────────────────────────────────────────
func TestGetByID(t *testing.T) {
	tests := []struct {
		name      string
		id        TaskID
		wantFound bool
	}{
		{"existing ID 1", 1, true},
		{"existing ID 3", 3, true},
		{"missing ID 999", 999, false},
		{"missing ID 0", 0, false},
	}

	store := newSeededStore()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, found := store.GetByID(tt.id)
			if found != tt.wantFound {
				t.Errorf("GetByID(%d) found = %v, want %v", tt.id, found, tt.wantFound)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — StatusLabel (method on Task)
// ─────────────────────────────────────────────────────────────────────────────
func TestStatusLabel(t *testing.T) {
	tests := []struct {
		name      string
		completed bool
		want      string
	}{
		{"pending task", false, "⬜ Pending"},
		{"completed task", true, "✅ Done"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := Task{Completed: tt.completed}
			if got := task.StatusLabel(); got != tt.want {
				t.Errorf("StatusLabel() = %q, want %q", got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — interface compliance
// This test verifies at compile time that *MemoryStore satisfies TaskStore.
// If MemoryStore is ever missing a method the build will fail here with a
// clear message — not buried in some unrelated part of the program.
// ─────────────────────────────────────────────────────────────────────────────
func TestMemoryStoreImplementsInterface(t *testing.T) {
	// Assign *MemoryStore to the interface type.
	// This line will not compile if MemoryStore is missing any interface method.
	var _ TaskStore = NewMemoryStore()
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — full workflow (integration-style)
// Simulates a real user session end-to-end.
// ─────────────────────────────────────────────────────────────────────────────
func TestFullWorkflow(t *testing.T) {
	store := NewMemoryStore()

	// Add tasks
	t1 := store.Add("Task One", "", PriorityHigh)
	t2 := store.Add("Task Two", "With description", PriorityLow)

	if len(store.List()) != 2 {
		t.Fatalf("expected 2 tasks after adding, got %d", len(store.List()))
	}

	// Complete the first task
	store.Complete(t1.ID)
	task1, _ := store.GetByID(t1.ID)
	if !task1.Completed {
		t.Error("workflow: t1 should be completed")
	}

	// Edit the second task
	store.Edit(t2.ID, "Task Two Edited", "Updated", PriorityMedium)
	task2, _ := store.GetByID(t2.ID)
	if task2.Title != "Task Two Edited" {
		t.Errorf("workflow: edit failed, got title %q", task2.Title)
	}

	// Delete the first task
	store.Delete(t1.ID)
	if len(store.List()) != 1 {
		t.Fatalf("expected 1 task after delete, got %d", len(store.List()))
	}

	// Verify only t2 remains
	_, found := store.GetByID(t1.ID)
	if found {
		t.Error("workflow: deleted task should not be found")
	}
}
