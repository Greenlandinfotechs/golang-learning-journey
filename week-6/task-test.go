package main

import (
	"strings"
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// UNIT TESTS — Pure Logic
//
// These tests have NO dependencies: no database, no HTTP, no network.
// They test ValidateTask, NormalisePriority, StatusLabel, and FormattedDate
// in complete isolation — which is what unit testing means.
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
		{"medium priority no description", "Pay bill", "", PriorityMedium},
		{"low priority", "Read book", "Chapter 1", PriorityLow},
		{"title with spaces trimmed", "  Valid  ", "", PriorityMedium},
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
		t.Error("ValidateTask() expected error for empty title, got nil")
	}
	if !strings.Contains(err.Error(), "title") {
		t.Errorf("error should mention 'title', got: %q", err.Error())
	}
}

func TestValidateTask_WhitespaceOnlyTitle(t *testing.T) {
	err := ValidateTask("   ", "", PriorityMedium)
	if err == nil {
		t.Error("ValidateTask() whitespace-only title should be rejected")
	}
}

func TestValidateTask_TitleTooLong(t *testing.T) {
	longTitle := strings.Repeat("a", 201)
	err := ValidateTask(longTitle, "", PriorityMedium)
	if err == nil {
		t.Error("ValidateTask() expected error for title > 200 chars")
	}
}

func TestValidateTask_DescriptionTooLong(t *testing.T) {
	longDesc := strings.Repeat("x", 1001)
	err := ValidateTask("Valid Title", longDesc, PriorityMedium)
	if err == nil {
		t.Error("ValidateTask() expected error for description > 1000 chars")
	}
}

func TestValidateTask_InvalidPriority(t *testing.T) {
	tests := []struct {
		priority Priority
	}{
		{""},
		{"urgent"},
		{"CRITICAL"},
		{"low"}, // lowercase — must match exactly
	}

	for _, tt := range tests {
		t.Run(string(tt.priority), func(t *testing.T) {
			err := ValidateTask("Valid Title", "", tt.priority)
			if err == nil {
				t.Errorf("ValidateTask() expected error for priority %q", tt.priority)
			}
		})
	}
}

func TestValidateTask_MultipleErrors(t *testing.T) {
	// Both title empty AND invalid priority should both be reported
	err := ValidateTask("", "", "InvalidPriority")
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	// Cast to ValidationError to inspect the field map
	ve, ok := err.(ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError type, got %T", err)
	}
	if _, hasTitle := ve.Fields["title"]; !hasTitle {
		t.Error("ValidationError should have a 'title' field")
	}
	if _, hasPriority := ve.Fields["priority"]; !hasPriority {
		t.Error("ValidationError should have a 'priority' field")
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
		{"", PriorityMedium},         // blank → default Medium
		{"invalid", PriorityMedium},  // unknown → default Medium
		{"CRITICAL", PriorityMedium}, // not in the set → default Medium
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

func TestFormattedDate(t *testing.T) {
	// FormattedDate should return a non-empty string — exact format is
	// an implementation detail we don't want to hard-code in the test
	s := newSeededStore()
	ctx := testCtx()
	s.Create(ctx, "Test Task", "", PriorityLow)

	tasks, _ := s.List(ctx, "all")
	if len(tasks) == 0 {
		t.Fatal("expected at least one task")
	}
	if date := tasks[0].FormattedDate(); date == "" {
		t.Error("FormattedDate() should not return empty string")
	}
}

// ── ValidationError ───────────────────────────────────────────────────────────

func TestValidationError_Error(t *testing.T) {
	ve := ValidationError{Fields: map[string]string{
		"title": "Title is required",
	}}

	msg := ve.Error()
	if !strings.Contains(msg, "title") {
		t.Errorf("ValidationError.Error() should mention 'title', got: %q", msg)
	}
	if !strings.Contains(msg, "Title is required") {
		t.Errorf("ValidationError.Error() should include the message, got: %q", msg)
	}
}
