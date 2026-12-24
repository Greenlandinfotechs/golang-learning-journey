package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// ─────────────────────────────────────────────────────────────────────────────
// SERVER
// Groups all HTTP handlers with their shared dependencies.
// The store field is a TaskStore interface — handlers never reference
// PostgresStore, MemoryStore, or MockStore directly. This is what enables
// mocking: swap the implementation, nothing else changes.
// ─────────────────────────────────────────────────────────────────────────────

// Server holds the dependencies shared by all HTTP handlers.
type Server struct {
	store     TaskStore  // interface — could be Postgres, Memory
	templates *Templates // parsed HTML templates
}

// NewServer constructs a Server.
func NewServer(store TaskStore, templates *Templates) *Server {
	return &Server{store: store, templates: templates}
}

// Router builds and returns the configured chi router.
// Chi's r.Route() groups related paths and makes the structure easy to read.
func (s *Server) Router() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// ── HTML pages ────────────────────────────────────────────────────────
	r.Get("/", s.handleIndex)           // task list  (?filter=all|pending|done)
	r.Get("/task/{id}", s.handleDetail) // single task detail page

	// ── Form action routes ────────────────────────────────────────────────
	// Grouped under /tasks — maps cleanly onto CRUD operations
	r.Route("/tasks", func(r chi.Router) {
		r.Post("/", s.handleCreate)                // POST /tasks/
		r.Get("/{id}/edit", s.handleEditForm)      // GET  /tasks/42/edit
		r.Post("/{id}/edit", s.handleEditSubmit)   // POST /tasks/42/edit
		r.Post("/{id}/complete", s.handleComplete) // POST /tasks/42/complete
		r.Post("/{id}/delete", s.handleDelete)     // POST /tasks/42/delete
	})

	// ── JSON API routes (optional requirement) ────────────────────────────
	r.Route("/api", func(r chi.Router) {
		r.Get("/tasks", s.handleAPIList)    // GET /api/tasks?filter=
		r.Get("/export", s.handleAPIExport) // GET /api/export → download JSON file
	})

	// ── Static assets ─────────────────────────────────────────────────────
	r.Get("/static/style.css", s.handleCSS)

	return r
}

// ─────────────────────────────────────────────────────────────────────────────
// TEMPLATE DATA
// TemplateData is the bag passed into every html/template execution.
// All fields are exported so the template engine can access them.
// ─────────────────────────────────────────────────────────────────────────────

// TemplateData carries all values a template may need.
type TemplateData struct {
	Tasks   []Task
	Stats   StoreStats
	Filter  string // active filter tab: "all" | "pending" | "done"
	Error   string // non-empty when something went wrong — shown as a banner
	Message string // optional success confirmation
}

// ─────────────────────────────────────────────────────────────────────────────
// HTML HANDLERS
// ─────────────────────────────────────────────────────────────────────────────

// handleIndex renders the main task list (GET /).
// The ?filter= query parameter controls which tasks are shown.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "all"
	}

	// Always check the error from every store call — never ignore it
	tasks, err := s.store.List(r.Context(), filter)
	if err != nil {
		s.renderWithError(w, r, fmt.Sprintf("Could not load tasks: %v", err))
		return
	}

	stats, err := s.store.Stats(r.Context())
	if err != nil {
		s.renderWithError(w, r, fmt.Sprintf("Could not load stats: %v", err))
		return
	}

	s.render(w, "index.html", TemplateData{
		Tasks:  tasks,
		Stats:  stats,
		Filter: filter,
	})
}

// handleDetail renders the single-task detail page (GET /task/{id}).
func (s *Server) handleDetail(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	task, found, err := s.store.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	stats, _ := s.store.Stats(r.Context()) // best-effort for header counts

	s.render(w, "detail.html", TemplateData{
		Tasks:  []Task{task},
		Stats:  stats,
		Filter: "all",
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// FORM ACTION HANDLERS
// ─────────────────────────────────────────────────────────────────────────────

// handleCreate processes the Add Task form (POST /tasks/).
func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Could not parse form", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	description := strings.TrimSpace(r.FormValue("description"))
	priority := NormalisePriority(r.FormValue("priority"))

	// Run pure validation before touching the database
	if err := ValidateTask(title, description, priority); err != nil {
		tasks, _ := s.store.List(r.Context(), "all")
		stats, _ := s.store.Stats(r.Context())
		s.render(w, "index.html", TemplateData{
			Tasks:  tasks,
			Stats:  stats,
			Filter: "all",
			Error:  err.Error(),
		})
		return
	}

	// Persist to PostgreSQL (or whichever store is injected)
	if _, err := s.store.Create(r.Context(), title, description, priority); err != nil {
		s.renderWithError(w, r, fmt.Sprintf("Could not save task: %v", err))
		return
	}

	// Post-Redirect-Get: redirect after POST prevents double-submit on refresh
	http.Redirect(w, r, "/?filter=all", http.StatusSeeOther)
}

// handleComplete marks a task done (POST /tasks/{id}/complete).
func (s *Server) handleComplete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	if err := s.store.Complete(r.Context(), id); err != nil {
		http.Error(w, fmt.Sprintf("Could not complete task: %v", err), http.StatusInternalServerError)
		return
	}

	redirectBack(w, r)
}

// handleDelete removes a task (POST /tasks/{id}/delete).
func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	if err := s.store.Delete(r.Context(), id); err != nil {
		http.Error(w, fmt.Sprintf("Could not delete task: %v", err), http.StatusInternalServerError)
		return
	}

	redirectBack(w, r)
}

// handleEditForm shows the pre-filled edit form (GET /tasks/{id}/edit).
func (s *Server) handleEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	task, found, err := s.store.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	stats, _ := s.store.Stats(r.Context())
	s.render(w, "edit.html", TemplateData{
		Tasks:  []Task{task},
		Stats:  stats,
		Filter: "all",
	})
}

// handleEditSubmit saves edited task fields (POST /tasks/{id}/edit).
func (s *Server) handleEditSubmit(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Could not parse form", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	description := strings.TrimSpace(r.FormValue("description"))
	priority := NormalisePriority(r.FormValue("priority"))

	if err := ValidateTask(title, description, priority); err != nil {
		task, _, _ := s.store.GetByID(r.Context(), id)
		stats, _ := s.store.Stats(r.Context())
		s.render(w, "edit.html", TemplateData{
			Tasks:  []Task{task},
			Stats:  stats,
			Filter: "all",
			Error:  err.Error(),
		})
		return
	}

	if _, err := s.store.Update(r.Context(), id, title, description, priority); err != nil {
		s.renderWithError(w, r, fmt.Sprintf("Could not update task: %v", err))
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/task/%d", id), http.StatusSeeOther)
}

// ─────────────────────────────────────────────────────────────────────────────
// JSON API HANDLERS (optional requirement)
// ─────────────────────────────────────────────────────────────────────────────

// JSONTask is the JSON-safe representation of a task for the API.
// Kept separate from Task so we can control field names and omit sensitive data.
type JSONTask struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Completed   bool   `json:"completed"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

// toJSONTask converts an internal Task to its JSON API representation.
func toJSONTask(t Task) JSONTask {
	return JSONTask{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Completed:   t.Completed,
		Priority:    string(t.Priority),
		Status:      t.StatusLabel(),
		CreatedAt:   t.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

// handleAPIList returns tasks as JSON (GET /api/tasks?filter=).
func (s *Server) handleAPIList(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("filter")
	tasks, err := s.store.List(r.Context(), filter)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonTasks := make([]JSONTask, len(tasks))
	for i, t := range tasks {
		jsonTasks[i] = toJSONTask(t)
	}
	writeJSON(w, http.StatusOK, jsonTasks)
}

// handleAPIExport returns all tasks as a downloadable JSON file (GET /api/export).
func (s *Server) handleAPIExport(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.store.List(r.Context(), "all")
	if err != nil {
		http.Error(w, "Export failed", http.StatusInternalServerError)
		return
	}

	jsonTasks := make([]JSONTask, len(tasks))
	for i, t := range tasks {
		jsonTasks[i] = toJSONTask(t)
	}

	data, err := json.MarshalIndent(jsonTasks, "", "  ")
	if err != nil {
		http.Error(w, "Serialisation failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="tasks.json"`)
	w.Write(data)
}

// handleCSS serves the embedded stylesheet.
func (s *Server) handleCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	w.Write([]byte(embeddedCSS))
}

// ─────────────────────────────────────────────────────────────────────────────
// HELPERS
// ─────────────────────────────────────────────────────────────────────────────

// render executes a named template — wraps the error into a 500 response.
func (s *Server) render(w http.ResponseWriter, name string, data TemplateData) {
	if err := s.templates.Render(w, name, data); err != nil {
		http.Error(w, fmt.Sprintf("Template error: %v", err), http.StatusInternalServerError)
	}
}

// renderWithError re-renders the index page with an error banner.
func (s *Server) renderWithError(w http.ResponseWriter, r *http.Request, msg string) {
	tasks, _ := s.store.List(r.Context(), "all")
	stats, _ := s.store.Stats(r.Context())
	s.render(w, "index.html", TemplateData{
		Tasks: tasks, Stats: stats, Filter: "all", Error: msg,
	})
}

// parseIDParam reads a chi URL parameter and converts it to an int.
func parseIDParam(r *http.Request, param string) (int, error) {
	raw := chi.URLParam(r, param)
	id, err := strconv.Atoi(raw)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("invalid ID %q", raw)
	}
	return id, nil
}

// writeJSON encodes v as JSON and writes it with the given HTTP status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// redirectBack sends a 303 to the Referer, falling back to /.
func redirectBack(w http.ResponseWriter, r *http.Request) {
	ref := r.Header.Get("Referer")
	if ref == "" {
		ref = "/"
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}
