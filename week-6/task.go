package main

import (
	"fmt"
	"strings"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// CUSTOM TYPES
// Using named types prevents accidental misuse — you can't pass a plain string
// where a Priority is expected, and the compiler will tell you immediately.
// ─────────────────────────────────────────────────────────────────────────────

// Priority represents how urgent a task is.
type Priority string

const (
	PriorityLow    Priority = "Low"
	PriorityMedium Priority = "Medium"
	PriorityHigh   Priority = "High"
)

// ─────────────────────────────────────────────────────────────────────────────
// STRUCT — Task
// This is the core data model. Every field maps directly to a MongoDB document
// field. The `bson` tags tell the MongoDB driver what to call each field in
// the database. The `json` tags control the JSON API output.
// ─────────────────────────────────────────────────────────────────────────────

// Task represents a single to-do item stored in MongoDB.
type Task struct {
	// MongoDB stores _id as an ObjectID. We use string here and convert in
	// the MongoDB layer so the rest of the app stays database-agnostic.
	ID          string    `bson:"_id,omitempty"  json:"id"`
	Title       string    `bson:"title"          json:"title"`
	Description string    `bson:"description"    json:"description,omitempty"`
	Completed   bool      `bson:"completed"      json:"completed"`
	Priority    Priority  `bson:"priority"       json:"priority"`
	CreatedAt   time.Time `bson:"created_at"     json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at"     json:"updated_at"`
}

// ─────────────────────────────────────────────────────────────────────────────
// METHODS ON Task
// These methods add behaviour directly to the Task type.
// They are called inside HTML templates and test assertions.
// ─────────────────────────────────────────────────────────────────────────────

// StatusLabel returns a human-readable badge for use in HTML templates.
func (t Task) StatusLabel() string {
	if t.Completed {
		return "✅ Done"
	}
	return "⬜ Pending"
}

// FormattedDate returns CreatedAt in a readable format for the template.
func (t Task) FormattedDate() string {
	return t.CreatedAt.Format("02 Jan 2006, 15:04")
}

// ─────────────────────────────────────────────────────────────────────────────
// VALIDATION
// Pure functions with no side effects — easy to unit test without any database
// or HTTP infrastructure. This is the core logic the task requires tests for.
// ─────────────────────────────────────────────────────────────────────────────

// ValidationError holds a map of field → error message pairs.
// This lets the template display per-field errors to the user.
type ValidationError struct {
	Fields map[string]string
}

func (ve ValidationError) Error() string {
	msgs := []string{}
	for field, msg := range ve.Fields {
		msgs = append(msgs, fmt.Sprintf("%s: %s", field, msg))
	}
	return strings.Join(msgs, "; ")
}

// ValidateTask checks that a Task has the required fields and valid values.
// It returns a ValidationError (which satisfies the error interface) when
// anything is wrong, or nil when the task is valid.
//
// This is a pure function — no database, no HTTP. Just logic.
func ValidateTask(title, description string, priority Priority) error {
	errs := map[string]string{}

	// Title is required
	if strings.TrimSpace(title) == "" {
		errs["title"] = "Title is required"
	} else if len(strings.TrimSpace(title)) > 200 {
		errs["title"] = "Title must be 200 characters or fewer"
	}

	// Description has a soft limit
	if len(description) > 1000 {
		errs["description"] = "Description must be 1000 characters or fewer"
	}

	// Priority must be one of the three valid values
	if priority != PriorityLow && priority != PriorityMedium && priority != PriorityHigh {
		errs["priority"] = fmt.Sprintf("Priority must be Low, Medium, or High — got %q", priority)
	}

	if len(errs) > 0 {
		return ValidationError{Fields: errs}
	}
	return nil
}

// NormalisePriority converts a raw string to a Priority, defaulting to Medium
// for any unrecognised value. Used when reading form submissions.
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

// StoreStats holds summary counts rendered in the page header.
type StoreStats struct {
	Total   int
	Pending int
	Done    int
}
