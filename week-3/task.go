package main

import "time"

// ─────────────────────────────────────────────────────────────────────────────
// CUSTOM TYPES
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
// This is the core data model of the entire application.
// Task represents a single to-do item with all its metadata.

type Task struct {
	ID          TaskID
	Title       string
	Description string
	Completed   bool
	Priority    Priority
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ─────────────────────────────────────────────────────────────────────────────
// METHOD ON Task — StatusLabel
// StatusLabel returns "✅ Done" or "⬜ Pending" based on the Completed flag.
func (t Task) StatusLabel() string {
	if t.Completed {
		return "✅ Done"
	}
	return "⬜ Pending"
}
