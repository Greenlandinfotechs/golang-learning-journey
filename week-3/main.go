package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// MAIN — entry point
// Creates the in-memory store, seeds a few demo tasks, then runs the
// interactive command loop until the user types "quit".
// ─────────────────────────────────────────────────────────────────────────────
func main() {
	// Create the store — the concrete type that satisfies the TaskStore interface.
	// We assign it to the interface type so the rest of main only knows about
	// the interface, not the implementation detail (MemoryStore).
	var store TaskStore = NewMemoryStore()

	// Seed a couple of tasks so the app is not empty on first run
	store.Add("Buy groceries", "Rice, beans, tomatoes, bread", PriorityHigh)
	store.Add("Pay electricity bill", "", PriorityMedium)
	store.Add("Read Go documentation", "Focus on interfaces", PriorityLow)

	fmt.Println("\n🗒️  Welcome to TODO App!")
	printHelp()

	// bufio.Scanner reads one line at a time from standard input
	scanner := bufio.NewScanner(os.Stdin)

	// ── INFINITE LOOP — keeps the app alive until the user quits ──────────────
	for {
		fmt.Print("todo> ") // prompt
		scanner.Scan()
		command := strings.TrimSpace(strings.ToLower(scanner.Text()))

		// ── SWITCH on the command string ──────────────────────────────────────
		switch command {

		// ── ADD ───────────────────────────────────────────────────────────────
		case "add":
			title := prompt(scanner, "Title: ")
			if title == "" {
				fmt.Println("  ✗ Title cannot be empty.")
				continue
			}
			desc := prompt(scanner, "Description (optional, press Enter to skip): ")
			priority := choosePriority(scanner)

			task := store.Add(title, desc, priority)
			fmt.Printf("  ✅ Task #%d added: %q\n", task.ID, task.Title)

		// ── LIST ──────────────────────────────────────────────────────────────
		case "list":
			printAllTasks(store.List())

		// ── COMPLETE ──────────────────────────────────────────────────────────
		case "complete":
			id, ok := promptID(scanner, "Task ID to mark complete: ")
			if !ok {
				continue
			}
			if err := store.Complete(id); err != nil {
				fmt.Println("  ✗", err)
			} else {
				fmt.Printf("  ✅ Task #%d marked as completed.\n", id)
			}

		// ── DELETE ────────────────────────────────────────────────────────────
		case "delete":
			id, ok := promptID(scanner, "Task ID to delete: ")
			if !ok {
				continue
			}
			if err := store.Delete(id); err != nil {
				fmt.Println("  ✗", err)
			} else {
				fmt.Printf("  🗑️  Task #%d deleted.\n", id)
			}

		// ── EDIT (optional requirement) ───────────────────────────────────────
		case "edit":
			id, ok := promptID(scanner, "Task ID to edit: ")
			if !ok {
				continue
			}
			// Show the current values so the user knows what they are changing
			if current, found := store.GetByID(id); found {
				fmt.Printf("  Current title: %s\n", current.Title)
			}
			title := prompt(scanner, "New title: ")
			if title == "" {
				fmt.Println("  ✗ Title cannot be empty.")
				continue
			}
			desc := prompt(scanner, "New description (optional): ")
			priority := choosePriority(scanner)

			if err := store.Edit(id, title, desc, priority); err != nil {
				fmt.Println("  ✗", err)
			} else {
				fmt.Printf("  ✏️  Task #%d updated.\n", id)
			}

		// ── HELP ──────────────────────────────────────────────────────────────
		case "help":
			printHelp()

		// ── QUIT ──────────────────────────────────────────────────────────────
		case "quit", "exit", "q":
			fmt.Println("\nGoodbye! 👋")
			os.Exit(0)

		// ── UNKNOWN COMMAND ───────────────────────────────────────────────────
		default:
			if command != "" {
				fmt.Printf("  Unknown command %q. Type 'help' for options.\n", command)
			}
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// HELPER FUNCTIONS — small utilities that keep the switch cases readable
// ─────────────────────────────────────────────────────────────────────────────

// prompt prints a label and reads a trimmed line from the scanner.
func prompt(scanner *bufio.Scanner, label string) string {
	fmt.Print("  " + label)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

// promptID prompts for a task ID and parses it, returning false on bad input.
func promptID(scanner *bufio.Scanner, label string) (TaskID, bool) {
	raw := prompt(scanner, label)
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		fmt.Println("  ✗ Please enter a valid task ID (a positive number).")
		return 0, false
	}
	return TaskID(n), true
}

// choosePriority presents a mini-menu and returns the selected Priority.
// Defaults to Medium if the user presses Enter without selecting.
func choosePriority(scanner *bufio.Scanner) Priority {
	fmt.Println("  Priority: [1] Low  [2] Medium  [3] High  (default: Medium)")
	fmt.Print("  Choice: ")
	scanner.Scan()
	switch strings.TrimSpace(scanner.Text()) {
	case "1":
		return PriorityLow
	case "3":
		return PriorityHigh
	default:
		return PriorityMedium // covers "2" and any blank/invalid input
	}
}
