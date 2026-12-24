package main

import (
	"fmt"
	"strings"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// CUSTOM TYPES
// A named type prevents accidental misuse — you cannot pass a plain string
// where a Priority is expected. The compiler enforces this at build time.
// ─────────────────────────────────────────────────────────────────────────────

// Priority represents how urgent a task is.
type Priority string

const (
	PriorityLow    Priority = "Low"
	PriorityMedium Priority = "Medium"
	PriorityHigh   Priority = "High"
)

// ─────────────────────────────────────────────────────────────────────────────
// TASK STRUCT
// Maps directly to one row in the PostgreSQL "tasks" table.
// Each field aligns with a column — making db.Scan() straightforward.
// ─────────────────────────────────────────────────────────────────────────────

// Task represents a single to-do item stored in PostgreSQL.
type Task struct {
	ID          int       // SERIAL PRIMARY KEY in PostgreSQL (auto-incremented integer)
	Title       string    // TEXT NOT NULL
	Description string    // TEXT (nullable — empty string maps cleanly)
	Username    string    // owner of the task for user isolation
	Completed   bool      // BOOLEAN NOT NULL DEFAULT false
	Priority    Priority  // TEXT NOT NULL
	CreatedAt   time.Time // TIMESTAMPTZ NOT NULL DEFAULT now()
	UpdatedAt   time.Time // TIMESTAMPTZ NOT NULL DEFAULT now()
}

// ─────────────────────────────────────────────────────────────────────────────
// METHODS ON Task
// Methods add behaviour to the type — called inside templates and test assertions.
// ─────────────────────────────────────────────────────────────────────────────

// StatusLabel returns a human-readable badge for use in HTML templates.
func (t Task) StatusLabel() string {
	if t.Completed {
		return "✅ Done"
	}
	return "⬜ Pending"
}

// FormattedDate returns CreatedAt in a clean, template-friendly format.
func (t Task) FormattedDate() string {
	return t.CreatedAt.Format("02 Jan 2006, 15:04")
}

// ─────────────────────────────────────────────────────────────────────────────
// VALIDATION — pure functions, no side effects, easy to unit test
// ValidateTask is the core logic tested directly in task_test.go.
// It has no database, no HTTP, no external dependencies — just logic.
// ─────────────────────────────────────────────────────────────────────────────

// ValidationError holds per-field error messages surfaced in the HTML template.
type ValidationError struct {
	Fields map[string]string
}

// Error satisfies the error interface so ValidationError can be returned
// anywhere a plain error is expected.
func (ve ValidationError) Error() string {
	parts := []string{}
	for field, msg := range ve.Fields {
		parts = append(parts, fmt.Sprintf("%s: %s", field, msg))
	}
	return strings.Join(parts, "; ")
}

// ValidateTask checks that inputs are acceptable before hitting the database.
// Returns nil on success, a ValidationError describing every problem on failure.
func ValidateTask(title, description string, priority Priority) error {
	errs := map[string]string{}

	title = strings.TrimSpace(title)
	if title == "" {
		errs["title"] = "Title is required"
	} else if len(title) > 200 {
		errs["title"] = "Title must be 200 characters or fewer"
	}

	if len(description) > 1000 {
		errs["description"] = "Description must be 1000 characters or fewer"
	}

	switch priority {
	case PriorityLow, PriorityMedium, PriorityHigh:
		// valid — no error
	default:
		errs["priority"] = fmt.Sprintf("Priority must be Low, Medium, or High — got %q", priority)
	}

	if len(errs) > 0 {
		return ValidationError{Fields: errs}
	}
	return nil
}

// NormalisePriority converts a raw form string to a Priority value.
// Unknown values default to Medium so form submissions never hard-fail on priority.
func NormalisePriority(raw string) Priority {
	switch Priority(raw) {
	case PriorityLow:
		return PriorityLow
	case PriorityHigh:
		return PriorityHigh
	default:
		return PriorityMedium
	}
}

// StoreStats holds the counts shown in the dashboard header.
type StoreStats struct {
	Total   int
	Pending int
	Done    int
}
