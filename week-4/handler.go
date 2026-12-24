package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// HANDLER STRUCT
// Grouping all handlers on a single struct lets them share the store and
// template engine without using package-level globals.
// ─────────────────────────────────────────────────────────────────────────────

// Server holds the shared dependencies for every HTTP handler.
type Server struct {
	store     TaskStore  // interface — handlers never see MemoryStore directly
	templates *Templates // parsed HTML templates loaded from disk
}

// NewServer constructs a Server and wires up all HTTP routes.
func NewServer(store TaskStore, templates *Templates) *Server {
	return &Server{store: store, templates: templates}
}

// RegisterRoutes attaches all URL paths to handler methods on the default mux.
func (s *Server) RegisterRoutes() {
	// HTML page routes
	http.HandleFunc("/", s.handleIndex)       // main task list (GET)
	http.HandleFunc("/task/", s.handleDetail) // single task detail page (GET)

	// Form action routes — browser forms POST to these
	http.HandleFunc("/add", s.handleAdd)           // add new task
	http.HandleFunc("/complete", s.handleComplete) // mark task done
	http.HandleFunc("/delete", s.handleDelete)     // delete task

	// JSON API routes — satisfies the JSON interaction requirement
	http.HandleFunc("/api/tasks", s.handleAPITasks)   // GET  → all tasks as JSON
	http.HandleFunc("/api/export", s.handleAPIExport) // GET  → download JSON file

	// Embedded CSS route
	http.HandleFunc("/static/style.css", s.handleCSS)
}

// ─────────────────────────────────────────────────────────────────────────────
// HTML HANDLERS
// ─────────────────────────────────────────────────────────────────────────────

// TemplateData is the data object passed into every HTML template execution.
// All fields are exported so html/template can access them.
type TemplateData struct {
	Tasks   []Task     // slice of tasks to render
	Stats   StoreStats // summary counts for the header
	Filter  string     // current filter: "all" | "pending" | "done"
	Message string     // optional success/error flash message
	Error   string     // non-empty when something went wrong
}

// handleIndex renders the main task list page (GET /).
// It reads an optional "filter" query parameter to show all/pending/done tasks.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	// Only allow GET on this route
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read optional filter from URL query string, e.g. /?filter=pending
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "all" // default: show everything
	}

	// Build the data bag passed into the template
	data := TemplateData{
		Tasks:  s.store.ListByFilter(filter),
		Stats:  s.store.Stats(),
		Filter: filter,
	}

	// Execute the template — error handling: if rendering fails, return 500
	if err := s.templates.Render(w, "index.html", data); err != nil {
		http.Error(w, fmt.Sprintf("template error: %v", err), http.StatusInternalServerError)
	}
}

// handleDetail renders the single-task detail page (GET /task/{id}).
// This satisfies the optional "second template" requirement.
func (s *Server) handleDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the ID from the URL path: /task/3 → "3"
	idStr := strings.TrimPrefix(r.URL.Path, "/task/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	task, found := s.store.GetByID(TaskID(id))
	if !found {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	// Wrap the single task in a slice so the template can range over it
	data := TemplateData{
		Tasks: []Task{task},
		Stats: s.store.Stats(),
	}

	if err := s.templates.Render(w, "detail.html", data); err != nil {
		http.Error(w, fmt.Sprintf("template error: %v", err), http.StatusInternalServerError)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// FORM ACTION HANDLERS
// ─────────────────────────────────────────────────────────────────────────────

// handleAdd processes the "Add Task" HTML form (POST /add).
func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// ParseForm populates r.FormValue — error handling is idiomatic Go
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	description := strings.TrimSpace(r.FormValue("description"))
	priority := Priority(r.FormValue("priority"))

	// Validate — return a user-friendly error via the index template
	if title == "" {
		data := TemplateData{
			Tasks:  s.store.List(),
			Stats:  s.store.Stats(),
			Filter: "all",
			Error:  "Title is required — please enter a task name.",
		}
		s.templates.Render(w, "index.html", data) //nolint — best-effort render
		return
	}

	// Validate priority — default to Medium if the value is unrecognised
	if priority != PriorityLow && priority != PriorityMedium && priority != PriorityHigh {
		priority = PriorityMedium
	}

	s.store.Add(title, description, priority)

	// Post-Redirect-Get pattern: redirect after a POST to prevent
	// the browser from re-submitting the form on refresh.
	http.Redirect(w, r, "/?filter=all", http.StatusSeeOther)
}

// handleComplete processes the "Mark Complete" form button (POST /complete).
func (s *Server) handleComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := parseIDFromForm(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Call the store — check and handle the error
	if err := s.store.Complete(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// Redirect back to wherever the user came from (or index as fallback)
	redirectBack(w, r)
}

// handleDelete processes the "Delete" form button (POST /delete).
func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := parseIDFromForm(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := s.store.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	redirectBack(w, r)
}

// ─────────────────────────────────────────────────────────────────────────────
// JSON API HANDLERS — satisfies the JSON interaction requirement
// ─────────────────────────────────────────────────────────────────────────────

// JSONTask is a JSON-friendly representation of a Task.
// We use a separate struct (rather than Task directly) so we can control
// the exact JSON field names and omit fields we don't want to expose.
type JSONTask struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Completed   bool   `json:"completed"`
	Priority    string `json:"priority"`
	CreatedAt   string `json:"created_at"`
}

// toJSONTask converts an internal Task to its JSON-safe representation.
func toJSONTask(t Task) JSONTask {
	return JSONTask{
		ID:          int(t.ID),
		Title:       t.Title,
		Description: t.Description,
		Completed:   t.Completed,
		Priority:    string(t.Priority),
		CreatedAt:   t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// handleAPITasks returns all tasks as JSON (GET /api/tasks).
// Supports the same filter query parameter as the HTML index.
func (s *Server) handleAPITasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	filter := r.URL.Query().Get("filter")
	tasks := s.store.ListByFilter(filter)

	// Convert to JSON-safe slice
	jsonTasks := make([]JSONTask, len(tasks))
	for i, t := range tasks {
		jsonTasks[i] = toJSONTask(t)
	}

	// Set correct Content-Type before writing the body
	w.Header().Set("Content-Type", "application/json")

	// json.NewEncoder writes directly to the ResponseWriter — no intermediate buffer
	if err := json.NewEncoder(w).Encode(jsonTasks); err != nil {
		// Log the error but the header is already sent — best we can do
		fmt.Printf("JSON encode error: %v\n", err)
	}
}

// handleCSS serves the embedded stylesheet.
func (s *Server) handleCSS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	_, _ = w.Write([]byte(embeddedCSS))
}

// handleAPIExport returns all tasks as a downloadable JSON file (GET /api/export).
// The Content-Disposition header tells the browser to save it as a file.
func (s *Server) handleAPIExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tasks := s.store.List()
	jsonTasks := make([]JSONTask, len(tasks))
	for i, t := range tasks {
		jsonTasks[i] = toJSONTask(t)
	}

	// json.MarshalIndent produces pretty-printed JSON — easier to read as a file
	data, err := json.MarshalIndent(jsonTasks, "", "  ")
	if err != nil {
		http.Error(w, "Failed to export tasks", http.StatusInternalServerError)
		return
	}

	// Force a file download in the browser
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="tasks.json"`)
	w.Write(data)
}

// ─────────────────────────────────────────────────────────────────────────────
// SHARED HELPERS
// ─────────────────────────────────────────────────────────────────────────────

// parseIDFromForm reads a form field, converts it to TaskID, and returns an
// error if the value is missing or not a valid positive integer.
func parseIDFromForm(r *http.Request, field string) (TaskID, error) {
	if err := r.ParseForm(); err != nil {
		return 0, fmt.Errorf("could not parse form: %w", err)
	}
	raw := r.FormValue(field)
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("invalid task ID %q", raw)
	}
	return TaskID(n), nil
}

// redirectBack sends a 303 redirect to the Referer header URL, falling back
// to the index page. This keeps the user on the same filtered view after
// completing or deleting a task.
func redirectBack(w http.ResponseWriter, r *http.Request) {
	ref := r.Header.Get("Referer")
	if ref == "" {
		ref = "/"
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}
