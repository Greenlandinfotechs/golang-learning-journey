package main

import "time"

// ─────────────────────────────────────────────────────────────────────────────
// CUSTOM TYPES
// Using named types makes the code self-documenting and prevents accidental
// misuse — you cannot pass a plain int where a TaskID is expected.
// ─────────────────────────────────────────────────────────────────────────────

// TaskID is a unique identifier for every task.
type TaskID int

// Priority represents how urgent a task is.
type Priority string

// Priority constants — the only valid values for the Priority type.
const (
	PriorityLow    Priority = "Low"
	PriorityMedium Priority = "Medium"
	PriorityHigh   Priority = "High"
)

// ─────────────────────────────────────────────────────────────────────────────
// STRUCT — Task
// A struct groups related fields into one named type.
// This is the core data model of the entire application.
// ─────────────────────────────────────────────────────────────────────────────

// Task represents a single to-do item with all its metadata.
type Task struct {
	ID          TaskID    // unique identifier (auto-incremented by MemoryStore)
	Title       string    // short description of the task
	Description string    // optional longer detail
	Completed   bool      // false = pending, true = done
	Priority    Priority  // Low / Medium / High
	CreatedAt   time.Time // timestamp when the task was first created
	UpdatedAt   time.Time // timestamp of the most recent edit or status change
}

// ─────────────────────────────────────────────────────────────────────────────
// METHOD — StatusLabel
// Attaches behaviour directly to the Task type.
// Returns a human-readable badge used in both the HTML template and JSON output.
// ─────────────────────────────────────────────────────────────────────────────

// StatusLabel returns "✅ Done" when the task is complete, "⬜ Pending" otherwise.
func (t Task) StatusLabel() string {
	if t.Completed {
		return "✅ Done"
	}
	return "⬜ Pending"
}

// FormattedDate returns CreatedAt in a clean, human-readable format
// suitable for rendering directly inside HTML templates.
func (t Task) FormattedDate() string {
	return t.CreatedAt.Format("02 Jan 2006, 15:04")
}
