package main

import (
	"strings"
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// UNIT TESTS — Pure Logic (no database, no HTTP)
//
// These tests run in milliseconds because they test plain Go functions
// that have no external dependencies. This is what "unit testing" means:
// one function, controlled inputs, predictable outputs.
// ─────────────────────────────────────────────────────────────────────────────

// ── ValidateTask ──────────────────────────────────────────────────────────────

func TestValidateTask_ValidInputs(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		priority    Priority
	}{
		{"high priority with description", "Buy groceries", "Rice and beans", PriorityHigh},
		{"medium no description", "Pay bill", "", PriorityMedium},
		{"low priority", "Read book", "Chapter 1", PriorityLow},
		{"title with leading spaces", "  Valid  ", "", PriorityMedium},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateTask(tt.title, tt.description, tt.priority); err != nil {
				t.Errorf("ValidateTask() unexpected error: %v", err)
			}
		})
	}
}

func TestValidateTask_EmptyTitle(t *testing.T) {
	err := ValidateTask("", "", PriorityMedium)
	if err == nil {
		t.Error("expected error for empty title, got nil")
	}
	if !strings.Contains(err.Error(), "title") {
		t.Errorf("error should mention 'title', got: %q", err.Error())
	}
}

func TestValidateTask_WhitespaceOnlyTitle(t *testing.T) {
	if err := ValidateTask("   ", "", PriorityMedium); err == nil {
		t.Error("whitespace-only title should be rejected")
	}
}

func TestValidateTask_TitleTooLong(t *testing.T) {
	if err := ValidateTask(strings.Repeat("a", 201), "", PriorityMedium); err == nil {
		t.Error("title > 200 chars should be rejected")
	}
}

func TestValidateTask_DescriptionTooLong(t *testing.T) {
	if err := ValidateTask("Valid", strings.Repeat("x", 1001), PriorityMedium); err == nil {
		t.Error("description > 1000 chars should be rejected")
	}
}

func TestValidateTask_InvalidPriority(t *testing.T) {
	tests := []Priority{"", "urgent", "CRITICAL", "low"}
	for _, p := range tests {
		t.Run(string(p), func(t *testing.T) {
			if err := ValidateTask("Valid Title", "", p); err == nil {
				t.Errorf("priority %q should be rejected", p)
			}
		})
	}
}

func TestValidateTask_MultipleErrors(t *testing.T) {
	// Both empty title AND invalid priority → both should appear in error
	err := ValidateTask("", "", "InvalidPriority")
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	ve, ok := err.(ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if _, hasTitle := ve.Fields["title"]; !hasTitle {
		t.Error("ValidationError should have 'title' field")
	}
	if _, hasPriority := ve.Fields["priority"]; !hasPriority {
		t.Error("ValidationError should have 'priority' field")
	}
}

// ── NormalisePriority ─────────────────────────────────────────────────────────

func TestNormalisePriority(t *testing.T) {
	tests := []struct {
		input string
		want  Priority
	}{
		{"High", PriorityHigh},
		{"Low", PriorityLow},
		{"Medium", PriorityMedium},
		{"", PriorityMedium},         // blank → default
		{"invalid", PriorityMedium},  // unknown → default
		{"CRITICAL", PriorityMedium}, // not in set → default
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := NormalisePriority(tt.input); got != tt.want {
				t.Errorf("NormalisePriority(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// ── Task methods ──────────────────────────────────────────────────────────────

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

func TestFormattedDate_NotEmpty(t *testing.T) {
	s := newSeededStore()
	tasks, _ := s.List(testCtx(), "tester", "all")
	if len(tasks) == 0 {
		t.Fatal("expected at least one task")
	}
	if date := tasks[0].FormattedDate(); date == "" {
		t.Error("FormattedDate() should not return empty string")
	}
}

// ── ValidationError ───────────────────────────────────────────────────────────

func TestValidationError_Error(t *testing.T) {
	ve := ValidationError{Fields: map[string]string{"title": "Title is required"}}
	msg := ve.Error()
	if !strings.Contains(msg, "title") || !strings.Contains(msg, "Title is required") {
		t.Errorf("ValidationError.Error() = %q — missing expected content", msg)
	}
}

// ── toJSONTask ────────────────────────────────────────────────────────────────

func TestToJSONTask(t *testing.T) {
	s := newSeededStore()
	tasks, _ := s.List(testCtx(), "tester", "all")
	if len(tasks) == 0 {
		t.Fatal("no seeded tasks")
	}
	jt := toJSONTask(tasks[0])
	if jt.ID == 0 || jt.Title == "" || jt.CreatedAt == "" || jt.Status == "" {
		t.Errorf("toJSONTask has empty fields: %+v", jt)
	}
}
