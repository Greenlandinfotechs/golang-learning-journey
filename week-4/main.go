package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// main is the entry point of the application.
// It follows a clear boot sequence:
//  1. Load HTML templates from disk (uses os package — file requirement)
//  2. Create the in-memory task store and seed demo data
//  3. Wire up all HTTP routes
//  4. Start the HTTP server
func main() {
	// ── Step 1: Load HTML templates from the templates/ directory ─────────
	// LoadTemplates uses os.ReadDir and os.ReadFile (file/directory usage).
	// If any template file is missing or has a syntax error we fail fast
	// with a clear message — idiomatic Go error handling at startup.
	templates, err := LoadTemplates("templates")
	if err != nil {
		// log.Fatalf prints the error and calls os.Exit(1)
		log.Fatalf("Failed to load templates: %v", err)
	}

	// ── Step 2: Create the in-memory store ────────────────────────────────
	// We assign *MemoryStore to the TaskStore interface so the rest of the
	// program only interacts with the interface, never the concrete type.
	var store TaskStore = NewMemoryStore()

	// Seed a few demo tasks so the UI is not empty on first launch.
	// In a real app these would come from a database or file.
	store.Add("Buy groceries", "Rice, beans, tomatoes, bread", PriorityHigh)
	store.Add("Pay electricity bill", "", PriorityMedium)
	store.Add("Read Go documentation", "Focus on html/template package", PriorityLow)
	store.Add("Submit Week 4 task", "Push to GitHub repo", PriorityHigh)
	// Mark one task as complete so both states are visible immediately
	store.Complete(TaskID(2))

	// ── Step 3: Create the server and register all HTTP routes ────────────
	server := NewServer(store, templates)
	server.RegisterRoutes()

	// ── Step 4: Determine the port ────────────────────────────────────────
	// Read from the PORT environment variable so it works on any host.
	// os.Getenv is another example of os package usage.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // default for local development
	}

	addr := fmt.Sprintf(":%s", port)
	fmt.Printf("🚀  TODO App running at http://localhost%s\n", addr)
	fmt.Printf("📋  Task list   → http://localhost%s/\n", addr)
	fmt.Printf("📦  JSON API    → http://localhost%s/api/tasks\n", addr)
	fmt.Printf("⬇️   Export JSON → http://localhost%s/api/export\n", addr)

	// ── Step 5: Start the HTTP server ─────────────────────────────────────
	// http.ListenAndServe blocks forever; it only returns on a fatal error.
	// We check and log that error — never ignore errors in Go.
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
