package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

// ─────────────────────────────────────────────────────────────────────────────
// INTEGRATION TESTS — HTTP Handlers
//
// These tests fire real HTTP requests through the full chi router using
// httptest. They use MemoryStore (same interface as MongoStore) so no real
// database is needed. This is true integration testing: routing + middleware
// + handler all work together, but the storage layer is swapped out.
// ─────────────────────────────────────────────────────────────────────────────

// newIntegrationSetup builds a full server with MemoryStore and real templates.
func newIntegrationSetup(t *testing.T) (*chi.Mux, *MemoryStore) {
	t.Helper()
	store := NewMemoryStore()

	tmpl, err := LoadTemplates("templates")
	if err != nil {
		t.Skipf("Skipping: templates not found (%v)", err)
	}

	server := &Server{store: store, templates: tmpl}
	return server.Router(), store
}

// ── GET / ─────────────────────────────────────────────────────────────────────

func TestHandleIndex_GET(t *testing.T) {
	r, _ := newIntegrationSetup(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("GET / = %d, want 200", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "TODO") {
		t.Error("GET / response should contain page title")
	}
}

func TestHandleIndex_FilterPending(t *testing.T) {
	r, store := newIntegrationSetup(t)
	store.Create(testCtx(), "Task A", "", PriorityHigh)
	store.Create(testCtx(), "Task B", "", PriorityLow)
	id := firstID(store)
	store.Complete(testCtx(), id)

	req := httptest.NewRequest(http.MethodGet, "/?filter=pending", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("GET /?filter=pending = %d, want 200", rr.Code)
	}
}

// ── POST /tasks/ ──────────────────────────────────────────────────────────────

func TestHandleCreate_Success(t *testing.T) {
	r, store := newIntegrationSetup(t)
	before := len(mustList(t, store))

	body := url.Values{
		"title":       {"Buy milk"},
		"description": {"Semi-skimmed"},
		"priority":    {"High"},
	}
	req := httptest.NewRequest(http.MethodPost, "/tasks/",
		strings.NewReader(body.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("POST /tasks/ = %d, want 303 SeeOther", rr.Code)
	}
	if after := len(mustList(t, store)); after != before+1 {
		t.Errorf("expected %d tasks after create, got %d", before+1, after)
	}
}

func TestHandleCreate_EmptyTitle(t *testing.T) {
	r, store := newIntegrationSetup(t)
	before := len(mustList(t, store))

	body := url.Values{"title": {""}, "priority": {"Medium"}}
	req := httptest.NewRequest(http.MethodPost, "/tasks/",
		strings.NewReader(body.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code == http.StatusSeeOther {
		t.Error("empty title should not redirect — should re-render with error")
	}
	if after := len(mustList(t, store)); after != before {
		t.Error("empty-title submission should not create a task")
	}
}

func TestHandleCreate_InvalidPriority(t *testing.T) {
	r, store := newIntegrationSetup(t)
	before := len(mustList(t, store))

	body := url.Values{"title": {"Valid Title"}, "priority": {"ULTRA"}}
	req := httptest.NewRequest(http.MethodPost, "/tasks/",
		strings.NewReader(body.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	// NormalisePriority maps unknown → Medium, so validation passes and task IS created
	if rr.Code != http.StatusSeeOther {
		t.Errorf("unknown priority normalised to Medium, expected redirect, got %d", rr.Code)
	}
	if after := len(mustList(t, store)); after != before+1 {
		t.Errorf("normalised priority should allow creation; before=%d after=%d", before, after)
	}
}

// ── POST /tasks/{id}/complete ─────────────────────────────────────────────────

func TestHandleComplete_Success(t *testing.T) {
	r, store := newIntegrationSetup(t)
	store.Create(testCtx(), "Test task", "", PriorityMedium)
	id := firstID(store)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+id+"/complete", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("complete = %d, want 303", rr.Code)
	}
	task, found, _ := store.GetByID(testCtx(), id)
	if !found || !task.Completed {
		t.Error("task should be marked completed after POST to /complete")
	}
}

func TestHandleComplete_NotFound(t *testing.T) {
	r, _ := newIntegrationSetup(t)
	req := httptest.NewRequest(http.MethodPost, "/tasks/ghost-id/complete", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code == http.StatusOK || rr.Code == http.StatusSeeOther {
		t.Errorf("completing unknown task should fail, got %d", rr.Code)
	}
}

// ── POST /tasks/{id}/delete ───────────────────────────────────────────────────

func TestHandleDelete_Success(t *testing.T) {
	r, store := newIntegrationSetup(t)
	store.Create(testCtx(), "Delete me", "", PriorityLow)
	before := len(mustList(t, store))
	id := firstID(store)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+id+"/delete", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("delete = %d, want 303", rr.Code)
	}
	if after := len(mustList(t, store)); after != before-1 {
		t.Errorf("expected %d tasks after delete, got %d", before-1, after)
	}
}

func TestHandleDelete_NotFound(t *testing.T) {
	r, _ := newIntegrationSetup(t)
	req := httptest.NewRequest(http.MethodPost, "/tasks/ghost-id/delete", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code == http.StatusSeeOther {
		t.Error("deleting unknown task should not redirect with 303")
	}
}

// ── GET /api/tasks ────────────────────────────────────────────────────────────

func TestHandleAPIList_ReturnsJSON(t *testing.T) {
	r, store := newIntegrationSetup(t)
	store.Create(testCtx(), "API Task 1", "", PriorityHigh)
	store.Create(testCtx(), "API Task 2", "", PriorityLow)

	req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("GET /api/tasks = %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var tasks []JSONTask
	if err := json.Unmarshal(rr.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("response not valid JSON: %v\nBody: %s", err, rr.Body.String())
	}
	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(tasks))
	}
}

// ── GET /api/export ───────────────────────────────────────────────────────────

func TestHandleAPIExport_DownloadHeaders(t *testing.T) {
	r, _ := newIntegrationSetup(t)
	req := httptest.NewRequest(http.MethodGet, "/api/export", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("GET /api/export = %d, want 200", rr.Code)
	}
	cd := rr.Header().Get("Content-Disposition")
	if !strings.Contains(cd, "attachment") || !strings.Contains(cd, "tasks.json") {
		t.Errorf("unexpected Content-Disposition: %q", cd)
	}
}

// ── toJSONTask ────────────────────────────────────────────────────────────────

func TestToJSONTask(t *testing.T) {
	store := newSeededStore()
	tasks, _ := store.List(testCtx(), "all")
	if len(tasks) == 0 {
		t.Fatal("expected seeded tasks")
	}
	jt := toJSONTask(tasks[0])
	if jt.ID == "" || jt.Title == "" || jt.CreatedAt == "" || jt.Status == "" {
		t.Errorf("toJSONTask has empty fields: %+v", jt)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// MOCK STORE INTEGRATION TEST
// Tests that the MockStore + handler work together correctly.
// This proves mocking works — the handler cannot tell it's talking to a mock.
// ─────────────────────────────────────────────────────────────────────────────

func TestMockStore_WithHandler(t *testing.T) {
	mock := &MockStore{
		Tasks: []Task{
			{ID: "abc", Title: "Mocked Task", Priority: PriorityHigh},
		},
	}

	// Directly test the API endpoint using the mock store
	// (bypasses template loading — pure JSON handler test)
	req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	rr := httptest.NewRecorder()

	// Call the handler method directly with the mock store injected
	server := &Server{store: mock, templates: nil}
	server.handleAPIList(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("mock handleAPIList = %d, want 200", rr.Code)
	}

	var tasks []JSONTask
	if err := json.Unmarshal(rr.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Mocked Task" {
		t.Errorf("expected 1 mocked task, got: %+v", tasks)
	}

	// Verify the mock recorded the call
	if len(mock.ListFilters) != 1 {
		t.Errorf("expected List to be called once, got %d times", len(mock.ListFilters))
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// HELPER
// ─────────────────────────────────────────────────────────────────────────────

func mustList(t *testing.T, store TaskStore) []Task {
	t.Helper()
	tasks, err := store.List(testCtx(), "all")
	if err != nil {
		t.Fatalf("mustList: %v", err)
	}
	return tasks
}
