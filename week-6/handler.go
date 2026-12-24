package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strings"

    "github.com/go-chi/chi/v5"
)

// ─────────────────────────────────────────────────────────────────────────────
// SERVER
// Groups all HTTP handler methods and their shared dependencies.
// Injecting the store as an interface means tests can pass a mock store
// without changing a single line of handler code.
// ─────────────────────────────────────────────────────────────────────────────

// Server holds the shared dependencies injected into every HTTP handler.
type Server struct {
    store     TaskStore  // interface — could be MongoStore, MemoryStore, or MockStore
    templates *Templates // parsed HTML templates
}

// NewServer constructs a Server with the given store and templates.
func NewServer(store TaskStore, templates *Templates) *Server {
    return &Server{store: store, templates: templates}
}

// Router builds and returns the chi router with all routes registered.
// Chi's Route groups keep related paths together and make adding middleware easy.
func (s *Server) Router() *chi.Mux {
    r := chi.NewRouter()

    // ── HTML page routes ──────────────────────────────────────────────────
    r.Get("/", s.handleIndex)              // task list (supports ?filter=)
    r.Get("/task/{id}", s.handleDetail)   // single task detail page
    r.Get("/task/{id}/edit", s.handleEditGet) // edit form

    // ── Form action routes ─────────────────────────────────────────────────
    // Grouped under /tasks to keep CRUD routes organised
    r.Route("/tasks", func(r chi.Router) {
        r.Post("/",              s.handleCreate)   // add new task
        r.Post("/{id}/complete", s.handleComplete) // mark done
        r.Post("/{id}/delete",   s.handleDelete)   // remove task
        r.Post("/{id}/edit",     s.handleEditPost) // save edits
    })

    // ── JSON API routes (optional requirement) ────────────────────────────
    r.Route("/api", func(r chi.Router) {
        r.Get("/tasks",  s.handleAPIList)   // GET  /api/tasks?filter=
        r.Get("/export", s.handleAPIExport) // GET  /api/export → download JSON
    })

    // ── Static assets ─────────────────────────────────────────────────────
    r.Get("/static/style.css", s.handleCSS)

    return r
}

// ─────────────────────────────────────────────────────────────────────────────
// TEMPLATE DATA
// TemplateData is the bag of data passed to every HTML template execution.
// Exported fields are required so html/template can access them.
// ─────────────────────────────────────────────────────────────────────────────

// TemplateData carries all values a template might need.
type TemplateData struct {
    Tasks   []Task
    Stats   StoreStats
    Filter  string // current active filter tab
    Error   string // non-empty when something went wrong
    Message string // optional success confirmation
}

// ─────────────────────────────────────────────────────────────────────────────
// HTML HANDLERS
// ─────────────────────────────────────────────────────────────────────────────

// handleIndex renders the main task list page (GET /).
// Supports ?filter=all|pending|done query parameter.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
    filter := r.URL.Query().Get("filter")
    if filter == "" {
        filter = "all"
    }

    tasks, err := s.store.List(r.Context(), filter)
    if err != nil {
        s.renderError(w, r, fmt.Sprintf("Could not load tasks: %v", err))
        return
    }

    stats, err := s.store.Stats(r.Context())
    if err != nil {
        s.renderError(w, r, fmt.Sprintf("Could not load stats: %v", err))
        return
    }

    s.render(w, "index.html", TemplateData{
        Tasks:  tasks,
        Stats:  stats,
        Filter: filter,
    })
}

// handleDetail renders the single-task detail page (GET /task/{id}).
// This is the "second template" satisfying the optional requirement.
func (s *Server) handleDetail(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    task, found, err := s.store.GetByID(r.Context(), id)
    if err != nil {
        http.Error(w, fmt.Sprintf("Error fetching task: %v", err), http.StatusInternalServerError)
        return
    }
    if !found {
        http.Error(w, "Task not found", http.StatusNotFound)
        return
    }

    stats, _ := s.store.Stats(r.Context())

    s.render(w, "detail.html", TemplateData{
        Tasks:  []Task{task},
        Stats:  stats,
        Filter: "all",
    })
}

// handleEditGet renders the edit form pre-filled with the task's current values (GET /task/{id}/edit).
func (s *Server) handleEditGet(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    task, found, err := s.store.GetByID(r.Context(), id)
    if err != nil {
        http.Error(w, fmt.Sprintf("Error fetching task: %v", err), http.StatusInternalServerError)
        return
    }
    if !found {
        http.Error(w, "Task not found", http.StatusNotFound)
        return
    }

    stats, _ := s.store.Stats(r.Context())
    s.render(w, "edit.html", TemplateData{
        Tasks: []Task{task},
        Stats: stats,
    })
}

// handleEditPost saves the updated task fields (POST /tasks/{id}/edit).
func (s *Server) handleEditPost(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    if err := r.ParseForm(); err != nil {
        http.Error(w, "Could not parse form", http.StatusBadRequest)
        return
    }

    title       := strings.TrimSpace(r.FormValue("title"))
    description := strings.TrimSpace(r.FormValue("description"))
    priority    := NormalisePriority(r.FormValue("priority"))

    if err := ValidateTask(title, description, priority); err != nil {
        task, _, _ := s.store.GetByID(r.Context(), id)
        task.Title = title
        task.Description = description
        task.Priority = priority
        stats, _ := s.store.Stats(r.Context())
        s.render(w, "edit.html", TemplateData{
            Tasks: []Task{task},
            Stats: stats,
            Error: err.Error(),
        })
        return
    }

    if _, err := s.store.Update(r.Context(), id, title, description, priority); err != nil {
        http.Error(w, fmt.Sprintf("Could not update task: %v", err), http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, "/task/"+id, http.StatusSeeOther)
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

    title       := strings.TrimSpace(r.FormValue("title"))
    description := strings.TrimSpace(r.FormValue("description"))
    priority    := NormalisePriority(r.FormValue("priority"))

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

    if _, err := s.store.Create(r.Context(), title, description, priority); err != nil {
        s.renderError(w, r, fmt.Sprintf("Could not save task: %v", err))
        return
    }

    http.Redirect(w, r, "/?filter=all", http.StatusSeeOther)
}

// handleComplete marks a task as done (POST /tasks/{id}/complete).
func (s *Server) handleComplete(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    if err := s.store.Complete(r.Context(), id); err != nil {
        http.Error(w, fmt.Sprintf("Could not complete task: %v", err), http.StatusInternalServerError)
        return
    }

    redirectBack(w, r)
}

// handleDelete removes a task (POST /tasks/{id}/delete).
func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    if err := s.store.Delete(r.Context(), id); err != nil {
        http.Error(w, fmt.Sprintf("Could not delete task: %v", err), http.StatusInternalServerError)
        return
    }

    redirectBack(w, r)
}

// ─────────────────────────────────────────────────────────────────────────────
// JSON API HANDLERS
// ─────────────────────────────────────────────────────────────────────────────

// JSONTask is the JSON-safe shape of a task exposed through the API.
// Separate from Task so we control exactly what gets serialised.
type JSONTask struct {
    ID          string `json:"id"`
    Title       string `json:"title"`
    Description string `json:"description,omitempty"`
    Completed   bool   `json:"completed"`
    Priority    string `json:"priority"`
    Status      string `json:"status"`
    CreatedAt   string `json:"created_at"`
}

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

// handleAPIList returns tasks as JSON (GET /api/tasks).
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
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }

    jsonTasks := make([]JSONTask, len(tasks))
    for i, t := range tasks {
        jsonTasks[i] = toJSONTask(t)
    }

    data, err := json.MarshalIndent(jsonTasks, "", "  ")
    if err != nil {
        http.Error(w, "Export failed", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Content-Disposition", `attachment; filename="tasks.json"`)
    w.Write(data)
}

// handleCSS serves the embedded stylesheet.
func (s *Server) handleCSS(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/css")
    w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
    w.Write([]byte(embeddedCSS))
}

// ─────────────────────────────────────────────────────────────────────────────
// HELPERS
// ─────────────────────────────────────────────────────────────────────────────

// render executes a named template, handling errors gracefully.
func (s *Server) render(w http.ResponseWriter, name string, data TemplateData) {
    if err := s.templates.Render(w, name, data); err != nil {
        http.Error(w, fmt.Sprintf("Template error: %v", err), http.StatusInternalServerError)
    }
}

// renderError re-renders the index page with an error banner.
func (s *Server) renderError(w http.ResponseWriter, r *http.Request, msg string) {
    tasks, _ := s.store.List(r.Context(), "all")
    stats, _ := s.store.Stats(r.Context())
    s.render(w, "index.html", TemplateData{
        Tasks:  tasks,
        Stats:  stats,
        Filter: "all",
        Error:  msg,
    })
}

// writeJSON encodes v as JSON and writes it to w with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(v)
}

// redirectBack sends a 303 redirect to the Referer header, falling back to /.
func redirectBack(w http.ResponseWriter, r *http.Request) {
    ref := r.Header.Get("Referer")
    if ref == "" {
        ref = "/"
    }
    http.Redirect(w, r, ref, http.StatusSeeOther)
}
