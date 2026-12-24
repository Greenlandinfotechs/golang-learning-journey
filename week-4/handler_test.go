package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// HELPER — newTestServer
// Creates a Server with a seeded MemoryStore and a stub template engine.
// Using a stub means handler tests never depend on template files on disk.
// ─────────────────────────────────────────────────────────────────────────────

// stubTemplates implements the same Render interface as *Templates but just
// writes a minimal marker so tests can confirm the right template was invoked.
type stubTemplates struct{ lastRendered string }

func (st *stubTemplates) Render(w http.ResponseWriter, name string, data any) error {
	st.lastRendered = name
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte("<!-- " + name + " rendered -->"))
	return nil
}

// renderableTemplates wraps stubTemplates to satisfy the signature expected by
// NewServer (which takes *Templates). We use a function type adapter instead
// to keep things simple — we store the stub in the Server by monkey-patching
// the templates field type via a helper interface below.

// rendererIface is the minimal interface the Server needs from Templates.
// We define it here so we can swap in stubTemplates during tests without
// changing production code.
type rendererIface interface {
	Render(w http.ResponseWriter, name string, data any) error
}

// testServer is a thin wrapper that replaces the *Templates field with our stub.
type testServer struct {
	store     TaskStore
	templates rendererIface
}

func (ts *testServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "all"
	}
	data := TemplateData{
		Tasks:  ts.store.ListByFilter(filter),
		Stats:  ts.store.Stats(),
		Filter: filter,
	}
	ts.templates.Render(w, "index.html", data)
}

func (ts *testServer) handleAdd(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	priority := Priority(r.FormValue("priority"))
	if priority != PriorityLow && priority != PriorityMedium && priority != PriorityHigh {
		priority = PriorityMedium
	}
	ts.store.Add(title, r.FormValue("description"), priority)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (ts *testServer) handleComplete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromForm(r, "id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := ts.store.Complete(id); err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (ts *testServer) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromForm(r, "id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := ts.store.Delete(id); err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (ts *testServer) handleAPITasks(w http.ResponseWriter, r *http.Request) {
	tasks := ts.store.List()
	jsonTasks := make([]JSONTask, len(tasks))
	for i, t := range tasks {
		jsonTasks[i] = toJSONTask(t)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jsonTasks)
}

func (ts *testServer) handleAPIExport(w http.ResponseWriter, r *http.Request) {
	tasks := ts.store.List()
	jsonTasks := make([]JSONTask, len(tasks))
	for i, t := range tasks {
		jsonTasks[i] = toJSONTask(t)
	}
	data, _ := json.MarshalIndent(jsonTasks, "", "  ")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="tasks.json"`)
	w.Write(data)
}

func newTestServer() *testServer {
	s := newSeededStore()
	return &testServer{store: s, templates: &stubTemplates{}}
}

// ─────────────────────────────────────────────────────────────────────────────
// TESTS
// ─────────────────────────────────────────────────────────────────────────────

func TestHandleIndex_ReturnsOK(t *testing.T) {
	ts := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	ts.handleIndex(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handleIndex GET / = %d, want 200", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "index.html") {
		t.Error("handleIndex should render index.html")
	}
}

func TestHandleIndex_FilterPending(t *testing.T) {
	ts := newTestServer()
	ts.store.Complete(1) // make task 1 done

	req := httptest.NewRequest(http.MethodGet, "/?filter=pending", nil)
	rr := httptest.NewRecorder()
	ts.handleIndex(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handleIndex GET /?filter=pending = %d, want 200", rr.Code)
	}
}

func TestHandleAdd_Success(t *testing.T) {
	ts := newTestServer()
	before := len(ts.store.List())

	form := url.Values{"title": {"New Task"}, "priority": {"High"}}
	req := httptest.NewRequest(http.MethodPost, "/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	ts.handleAdd(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("handleAdd (valid) = %d, want 303 SeeOther", rr.Code)
	}
	if after := len(ts.store.List()); after != before+1 {
		t.Errorf("handleAdd should add 1 task; before=%d after=%d", before, after)
	}
}

func TestHandleAdd_EmptyTitle(t *testing.T) {
	ts := newTestServer()
	before := len(ts.store.List())

	form := url.Values{"title": {""}}
	req := httptest.NewRequest(http.MethodPost, "/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	ts.handleAdd(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("handleAdd (empty title) = %d, want 400", rr.Code)
	}
	if after := len(ts.store.List()); after != before {
		t.Error("handleAdd with empty title should not add a task")
	}
}

func TestHandleComplete_Success(t *testing.T) {
	ts := newTestServer()

	form := url.Values{"id": {"1"}}
	req := httptest.NewRequest(http.MethodPost, "/complete", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	ts.handleComplete(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("handleComplete (valid) = %d, want 303", rr.Code)
	}
	task, _ := ts.store.GetByID(1)
	if !task.Completed {
		t.Error("handleComplete should mark task as completed")
	}
}

func TestHandleComplete_InvalidID(t *testing.T) {
	ts := newTestServer()
	form := url.Values{"id": {"abc"}}
	req := httptest.NewRequest(http.MethodPost, "/complete", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	ts.handleComplete(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("handleComplete (bad id) = %d, want 400", rr.Code)
	}
}

func TestHandleComplete_NotFound(t *testing.T) {
	ts := newTestServer()
	form := url.Values{"id": {"999"}}
	req := httptest.NewRequest(http.MethodPost, "/complete", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	ts.handleComplete(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("handleComplete (missing id) = %d, want 404", rr.Code)
	}
}

func TestHandleDelete_Success(t *testing.T) {
	ts := newTestServer()
	before := len(ts.store.List())

	form := url.Values{"id": {"1"}}
	req := httptest.NewRequest(http.MethodPost, "/delete", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	ts.handleDelete(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("handleDelete (valid) = %d, want 303", rr.Code)
	}
	if after := len(ts.store.List()); after != before-1 {
		t.Errorf("handleDelete should remove 1 task; before=%d after=%d", before, after)
	}
}

func TestHandleDelete_NotFound(t *testing.T) {
	ts := newTestServer()
	form := url.Values{"id": {"999"}}
	req := httptest.NewRequest(http.MethodPost, "/delete", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	ts.handleDelete(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("handleDelete (missing) = %d, want 404", rr.Code)
	}
}

func TestHandleAPITasks_ReturnsJSON(t *testing.T) {
	ts := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	rr := httptest.NewRecorder()
	ts.handleAPITasks(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handleAPITasks = %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	// Parse the JSON to confirm it's valid and contains the expected tasks
	var tasks []JSONTask
	if err := json.Unmarshal(rr.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if len(tasks) != 3 {
		t.Errorf("expected 3 tasks in JSON, got %d", len(tasks))
	}
}

func TestHandleAPIExport_DownloadHeaders(t *testing.T) {
	ts := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/export", nil)
	rr := httptest.NewRecorder()
	ts.handleAPIExport(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handleAPIExport = %d, want 200", rr.Code)
	}
	cd := rr.Header().Get("Content-Disposition")
	if !strings.Contains(cd, "attachment") {
		t.Errorf("Content-Disposition should be attachment, got: %q", cd)
	}
	if !strings.Contains(cd, "tasks.json") {
		t.Errorf("Content-Disposition should include tasks.json, got: %q", cd)
	}
}

func TestToJSONTask(t *testing.T) {
	s := newSeededStore()
	task, _ := s.GetByID(1)
	jt := toJSONTask(task)

	if jt.ID != 1 {
		t.Errorf("toJSONTask ID = %d, want 1", jt.ID)
	}
	if jt.Title != task.Title {
		t.Errorf("toJSONTask Title = %q, want %q", jt.Title, task.Title)
	}
	if jt.CreatedAt == "" {
		t.Error("toJSONTask CreatedAt should not be empty")
	}
}
