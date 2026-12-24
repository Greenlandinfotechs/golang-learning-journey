package main

import "fmt"

// ─────────────────────────────────────────────────────────────────────────────
// DISPLAY HELPERS
// Keeping all formatting logic here means main.go stays focused on control
// flow and these functions can be reused or updated in one place.
// ─────────────────────────────────────────────────────────────────────────────

// printTask prints one task in a consistent single-line format.
func printTask(t Task) {
	fmt.Printf("  [%d] %-25s | %s | Priority: %-6s | Created: %s\n",
		t.ID,
		t.Title,
		t.StatusLabel(), // method call on Task — returns "✅ Done" or "⬜ Pending"
		t.Priority,
		t.CreatedAt.Format("02 Jan 2006 15:04"),
	)
	// Only print description if one was provided
	if t.Description != "" {
		fmt.Printf("       📝 %s\n", t.Description)
	}
}

// printAllTasks lists every task with a heading, or a friendly empty message.
func printAllTasks(tasks []Task) {
	fmt.Println("\n─────────────────────────────────────────────")
	fmt.Println(" YOUR TASKS")
	fmt.Println("─────────────────────────────────────────────")

	if len(tasks) == 0 {
		fmt.Println("  No tasks yet. Add one with: add")
		fmt.Println("─────────────────────────────────────────────")
		return
	}

	// Count pending and done for the summary line
	pending, done := 0, 0
	for _, t := range tasks {
		if t.Completed {
			done++
		} else {
			pending++
		}
	}

	// Loop through the slice — composite type iteration with range
	for _, t := range tasks {
		printTask(t)
	}

	fmt.Println("─────────────────────────────────────────────")
	fmt.Printf("  Total: %d | ⬜ Pending: %d | ✅ Done: %d\n\n",
		len(tasks), pending, done)
}

// printHelp shows all available CLI commands.
func printHelp() {
	fmt.Println(`
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  📋  TODO App — Available Commands
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  add        Add a new task (guided prompts)
  list       List all tasks
  complete   Mark a task as completed
  delete     Delete a task
  edit       Edit an existing task
  help       Show this help message
  quit       Exit the app
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━`)
	fmt.Println()
}
