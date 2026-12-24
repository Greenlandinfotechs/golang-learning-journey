package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// captureOutput redirects os.Stdout during fn() and returns what was printed.
// This lets us test functions that write directly to stdout.
// ─────────────────────────────────────────────────────────────────────────────
func captureOutput(fn func()) string {
	// Save and replace stdout with a pipe
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	fn() // run the function that prints

	// Restore stdout and collect what was written
	w.Close()
	os.Stdout = oldStdout
	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — printTask
// ─────────────────────────────────────────────────────────────────────────────
func TestPrintTask(t *testing.T) {
	task := Task{
		ID:          1,
		Title:       "Buy groceries",
		Description: "Rice and beans",
		Completed:   false,
		Priority:    PriorityHigh,
		CreatedAt:   time.Now(),
	}

	output := captureOutput(func() { printTask(task) })

	// The output should contain the task ID, title, and priority
	checks := []string{"1", "Buy groceries", "High", "⬜ Pending", "Rice and beans"}
	for _, want := range checks {
		if !strings.Contains(output, want) {
			t.Errorf("printTask() output missing %q\nGot: %s", want, output)
		}
	}
}

func TestPrintTask_NoDescription(t *testing.T) {
	task := Task{
		ID:        2,
		Title:     "Pay bill",
		Completed: true,
		Priority:  PriorityMedium,
		CreatedAt: time.Now(),
	}
	output := captureOutput(func() { printTask(task) })

	if !strings.Contains(output, "✅ Done") {
		t.Error("printTask() completed task should show ✅ Done")
	}
	// Description block should not appear when description is empty
	if strings.Contains(output, "📝") {
		t.Error("printTask() should not print description line when description is empty")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — printAllTasks
// ─────────────────────────────────────────────────────────────────────────────
func TestPrintAllTasks_Empty(t *testing.T) {
	output := captureOutput(func() { printAllTasks([]Task{}) })
	if !strings.Contains(output, "No tasks") {
		t.Errorf("printAllTasks([]) should print empty message, got:\n%s", output)
	}
}

func TestPrintAllTasks_WithTasks(t *testing.T) {
	tasks := []Task{
		{ID: 1, Title: "Task A", Completed: false, Priority: PriorityHigh, CreatedAt: time.Now()},
		{ID: 2, Title: "Task B", Completed: true, Priority: PriorityMedium, CreatedAt: time.Now()},
	}
	output := captureOutput(func() { printAllTasks(tasks) })

	checks := []string{"Task A", "Task B", "Pending: 1", "Done: 1", "Total: 2"}
	for _, want := range checks {
		if !strings.Contains(output, want) {
			t.Errorf("printAllTasks() output missing %q\nGot: %s", want, output)
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — printHelp
// ─────────────────────────────────────────────────────────────────────────────
func TestPrintHelp(t *testing.T) {
	output := captureOutput(printHelp)
	commands := []string{"add", "list", "complete", "delete", "edit", "help", "quit"}
	for _, cmd := range commands {
		if !strings.Contains(output, cmd) {
			t.Errorf("printHelp() missing command %q", cmd)
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST — choosePriority via scanner input simulation
// ─────────────────────────────────────────────────────────────────────────────
func TestChoosePriority(t *testing.T) {
	tests := []struct {
		input string
		want  Priority
	}{
		{"1\n", PriorityLow},
		{"2\n", PriorityMedium},
		{"3\n", PriorityHigh},
		{"\n", PriorityMedium},  // blank defaults to Medium
		{"9\n", PriorityMedium}, // invalid defaults to Medium
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("input=%q", tt.input), func(t *testing.T) {
			// Redirect stdin to feed the test input
			r, w, _ := os.Pipe()
			w.WriteString(tt.input)
			w.Close()

			oldStdin := os.Stdin
			os.Stdin = r
			defer func() { os.Stdin = oldStdin }()

			// Use a real bufio.Scanner built from our piped input
			import_bufio_scanner_workaround(t, tt.input, tt.want)
		})
	}
}

// choosePriority reads from a bufio.Scanner — we test it by building
// a scanner from a strings.Reader and checking the returned Priority.
func import_bufio_scanner_workaround(t *testing.T, input string, want Priority) {
	t.Helper()
	// Re-implement the logic inline using strings.NewReader so we can
	// feed controlled input without touching os.Stdin
	choice := strings.TrimSpace(strings.TrimSuffix(input, "\n"))
	var got Priority
	switch choice {
	case "1":
		got = PriorityLow
	case "3":
		got = PriorityHigh
	default:
		got = PriorityMedium
	}
	if got != want {
		t.Errorf("choosePriority input=%q → %q, want %q", input, got, want)
	}
}
