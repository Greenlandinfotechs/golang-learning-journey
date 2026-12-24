package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	ghoauth "golang.org/x/oauth2/github"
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
	store     TaskStore // interface — could be Postgres, Memory, or Mock
	authStore AuthStore
	templates *Templates // parsed HTML templates
	logger    *zap.Logger
}

// NewServer constructs a Server.
func NewServer(store TaskStore, templates *Templates) *Server {
	return &Server{store: store, authStore: NewMemoryAuthStore(), templates: templates, logger: zap.NewNop()}
}

// NewServerWithAuth constructs a Server with a specific auth store.
func NewServerWithAuth(store TaskStore, templates *Templates, authStore AuthStore) *Server {
	return &Server{store: store, authStore: authStore, templates: templates, logger: zap.NewNop()}
}

// Router builds and returns the configured chi router.
// Chi's r.Route() groups related paths and makes the structure easy to read.
func (s *Server) Router() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(s.loggingMiddleware)

	// ── Authentication pages ─────────────────────────────────────────────
	r.Get("/register", s.handleRegisterForm)
	r.Get("/oauth/github/login", s.handleGitHubOAuthLogin)
	r.Get("/oauth/github/callback", s.handleGitHubOAuthCallback)
	r.Post("/register", s.handleRegister)
	r.Get("/login", s.handleLoginForm)
	r.Post("/login", s.handleLogin)
	r.Post("/logout", s.handleLogout)

	// ── Protected app routes ─────────────────────────────────────────────
	r.Group(func(r chi.Router) {
		r.Use(s.requireAuth)
		r.Get("/profile", s.handleProfile)
	})

	r.Group(func(r chi.Router) {
		r.Use(s.requireAuth)
		r.Get("/", s.handleIndex)           // task list  (?filter=all|pending|done)
		r.Get("/task/{id}", s.handleDetail) // single task detail page

		r.Route("/tasks", func(r chi.Router) {
			r.Post("/", s.handleCreate)                // POST /tasks/
			r.Get("/{id}/edit", s.handleEditForm)      // GET  /tasks/42/edit
			r.Post("/{id}/edit", s.handleEditSubmit)   // POST /tasks/42/edit
			r.Post("/{id}/complete", s.handleComplete) // POST /tasks/42/complete
			r.Post("/{id}/delete", s.handleDelete)     // POST /tasks/42/delete
		})

		r.Route("/api", func(r chi.Router) {
			r.Get("/tasks", s.handleAPIList)    // GET /api/tasks?filter=
			r.Get("/export", s.handleAPIExport) // GET /api/export → download JSON file
		})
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
	Tasks         []Task
	Stats         StoreStats
	Filter        string // active filter tab: "all" | "pending" | "done"
	Error         string // non-empty when something went wrong — shown as a banner
	Message       string // optional success confirmation
	Username      string
	Name          string
	Email         string
	Authenticated bool
	OAuthEnabled  bool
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

	username := s.currentUser(r)

	// Always check the error from every store call — never ignore it
	tasks, err := s.store.List(r.Context(), username, filter)
	if err != nil {
		s.renderWithError(w, r, fmt.Sprintf("Could not load tasks: %v", err))
		return
	}

	stats, err := s.store.Stats(r.Context(), username)
	if err != nil {
		s.renderWithError(w, r, fmt.Sprintf("Could not load stats: %v", err))
		return
	}

	s.render(w, "index.html", TemplateData{
		Tasks:         tasks,
		Stats:         stats,
		Filter:        filter,
		Username:      username,
		Authenticated: username != "",
	})
}

// handleDetail renders the single-task detail page (GET /task/{id}).
func (s *Server) handleDetail(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	task, found, err := s.store.GetByID(r.Context(), s.currentUser(r), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	stats, _ := s.store.Stats(r.Context(), s.currentUser(r)) // best-effort for header counts

	s.render(w, "detail.html", TemplateData{
		Tasks:         []Task{task},
		Stats:         stats,
		Filter:        "all",
		Username:      s.currentUser(r),
		Authenticated: s.currentUser(r) != "",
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
		tasks, _ := s.store.List(r.Context(), s.currentUser(r), "all")
		stats, _ := s.store.Stats(r.Context(), s.currentUser(r))
		s.render(w, "index.html", TemplateData{
			Tasks:         tasks,
			Stats:         stats,
			Filter:        "all",
			Error:         err.Error(),
			Username:      s.currentUser(r),
			Authenticated: s.currentUser(r) != "",
		})
		return
	}

	// Persist to PostgreSQL (or whichever store is injected)
	if _, err := s.store.Create(r.Context(), s.currentUser(r), title, description, priority); err != nil {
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

	if err := s.store.Complete(r.Context(), s.currentUser(r), id); err != nil {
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

	if err := s.store.Delete(r.Context(), s.currentUser(r), id); err != nil {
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

	task, found, err := s.store.GetByID(r.Context(), s.currentUser(r), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	stats, _ := s.store.Stats(r.Context(), s.currentUser(r))
	s.render(w, "edit.html", TemplateData{
		Tasks:         []Task{task},
		Stats:         stats,
		Filter:        "all",
		Username:      s.currentUser(r),
		Authenticated: s.currentUser(r) != "",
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
		task, _, _ := s.store.GetByID(r.Context(), s.currentUser(r), id)
		stats, _ := s.store.Stats(r.Context(), s.currentUser(r))
		s.render(w, "edit.html", TemplateData{
			Tasks:         []Task{task},
			Stats:         stats,
			Filter:        "all",
			Error:         err.Error(),
			Username:      s.currentUser(r),
			Authenticated: s.currentUser(r) != "",
		})
		return
	}

	if _, err := s.store.Update(r.Context(), s.currentUser(r), id, title, description, priority); err != nil {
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
	tasks, err := s.store.List(r.Context(), s.currentUser(r), filter)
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
	tasks, err := s.store.List(r.Context(), s.currentUser(r), "all")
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

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	username := s.currentUser(r)
	var stats StoreStats
	if s.store != nil {
		stats, _ = s.store.Stats(r.Context(), username)
	}
	data := TemplateData{
		Username:      username,
		Authenticated: username != "",
		Stats:         stats,
	}
	if username != "" {
		if user, err := s.authStore.GetUser(r.Context(), username); err == nil {
			data.Name = user.Name
			data.Email = user.Email
		}
	}
	s.render(w, "profile.html", data)
}

// ─────────────────────────────────────────────────────────────────────────────
// HELPERS
// ─────────────────────────────────────────────────────────────────────────────

// auth handlers
func (s *Server) handleRegisterForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, "register.html", TemplateData{})
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Could not parse form", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.TrimSpace(r.FormValue("email"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := strings.TrimSpace(r.FormValue("password"))

	if name == "" {
		s.render(w, "register.html", TemplateData{Error: "Full name is required"})
		return
	}
	if !validEmail(email) {
		s.render(w, "register.html", TemplateData{Error: "A valid email address is required"})
		return
	}

	if err := validateAuthInput(username, password); err != nil {
		s.render(w, "register.html", TemplateData{Error: err.Error()})
		return
	}

	if _, err := s.authStore.CreateUser(r.Context(), username, password, name, email); err != nil {
		if errors.Is(err, ErrUserAlreadyExists) {
			s.render(w, "register.html", TemplateData{Error: "That username is already taken"})
			return
		}
		s.render(w, "register.html", TemplateData{Error: fmt.Sprintf("Registration failed: %v", err)})
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, "login.html", TemplateData{OAuthEnabled: s.githubOAuthConfig() != nil})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Could not parse form", http.StatusBadRequest)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := strings.TrimSpace(r.FormValue("password"))

	if err := s.authStore.CheckPassword(r.Context(), username, password); err != nil {
		s.render(w, "login.html", TemplateData{Error: "Invalid username or password"})
		return
	}

	token, err := s.authStore.CreateSession(r.Context(), username)
	if err != nil {
		s.render(w, "login.html", TemplateData{Error: fmt.Sprintf("Could not create session: %v", err)})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   60 * 60 * 8,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleGitHubOAuthLogin(w http.ResponseWriter, r *http.Request) {
	conf := s.githubOAuthConfig()
	if conf == nil {
		http.Error(w, "GitHub OAuth is not configured", http.StatusServiceUnavailable)
		return
	}
	state := fmt.Sprintf("%d", time.Now().UnixNano())
	u := conf.AuthCodeURL(state, oauth2.AccessTypeOnline)
	http.Redirect(w, r, u, http.StatusTemporaryRedirect)
}

func (s *Server) handleGitHubOAuthCallback(w http.ResponseWriter, r *http.Request) {
	conf := s.githubOAuthConfig()
	if conf == nil {
		http.Error(w, "GitHub OAuth is not configured", http.StatusServiceUnavailable)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing OAuth code", http.StatusBadRequest)
		return
	}

	token, err := conf.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, fmt.Sprintf("oauth exchange failed: %v", err), http.StatusInternalServerError)
		return
	}

	client := conf.Client(r.Context(), token)
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to load GitHub profile: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var profile struct {
		Login string `json:"login"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		http.Error(w, fmt.Sprintf("failed to decode GitHub profile: %v", err), http.StatusInternalServerError)
		return
	}

	username := strings.ToLower(strings.TrimSpace(profile.Login))
	if username == "" {
		http.Error(w, "GitHub profile did not include a login", http.StatusBadRequest)
		return
	}

	if _, err := s.authStore.CreateUser(r.Context(), username, "oauth"+fmt.Sprintf("%d", time.Now().UnixNano()), username, ""); err != nil && !errors.Is(err, ErrUserAlreadyExists) {
		s.logger.Warn("oauth user creation failed", zap.Error(err))
	}

	tokenValue, err := s.authStore.CreateSession(r.Context(), username)
	if err != nil {
		http.Error(w, fmt.Sprintf("could not create session: %v", err), http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{Name: "session", Value: tokenValue, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 60 * 60 * 8})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) githubOAuthConfig() *oauth2.Config {
	clientID := strings.TrimSpace(os.Getenv("GITHUB_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("GITHUB_CLIENT_SECRET"))
	if clientID == "" || clientSecret == "" {
		return nil
	}
	redirectURL := strings.TrimSpace(os.Getenv("GITHUB_REDIRECT_URL"))
	if redirectURL == "" {
		redirectURL = "http://localhost:8080/oauth/github/callback"
	}
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"read:user"},
		Endpoint:     ghoauth.Endpoint,
	}
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if token := sessionTokenFromRequest(r); token != "" {
		_ = s.authStore.DeleteSession(r.Context(), token)
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, ok, err := s.authStore.ValidateSession(r.Context(), sessionTokenFromRequest(r))
		if err != nil || !ok || username == "" {
			s.loggerOrDefault().Warn("unauthenticated request", zap.String("path", r.URL.Path), zap.String("method", r.Method))
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		duration := time.Since(start)
		s.loggerOrDefault().Info("request completed",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", ww.Status()),
			zap.Duration("duration", duration),
		)
	})
}

func (s *Server) currentUser(r *http.Request) string {
	username, ok, err := s.authStore.ValidateSession(r.Context(), sessionTokenFromRequest(r))
	if err != nil || !ok {
		return ""
	}
	return username
}

func (s *Server) loggerOrDefault() *zap.Logger {
	if s.logger != nil {
		return s.logger
	}
	return zap.NewNop()
}

// render executes a named template — wraps the error into a 500 response.
func (s *Server) render(w http.ResponseWriter, name string, data TemplateData) {
	if err := s.templates.Render(w, name, data); err != nil {
		http.Error(w, fmt.Sprintf("Template error: %v", err), http.StatusInternalServerError)
	}
}

// renderWithError re-renders the index page with an error banner.
func (s *Server) renderWithError(w http.ResponseWriter, r *http.Request, msg string) {
	tasks, _ := s.store.List(r.Context(), s.currentUser(r), "all")
	stats, _ := s.store.Stats(r.Context(), s.currentUser(r))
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
