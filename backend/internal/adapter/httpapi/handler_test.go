package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"kanban/internal/adapter/httpapi"
	"kanban/internal/adapter/memory"
	"kanban/internal/app"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	svc := app.NewTaskService(memory.NewTaskRepository())
	srv := httptest.NewServer(httpapi.NewHandler(svc))
	t.Cleanup(srv.Close)
	return srv
}

// T-001: GET /api/healthz → 200 {"status":"ok"}
func TestHealthz(t *testing.T) {
	srv := newServer(t)
	res, err := http.Get(srv.URL + "/api/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d; want 200", res.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Errorf(`body = %v; want {"status":"ok"}`, body)
	}
}

// T-001: GET /api/tasks → 200 {"tasks":[]}(nullではなく空配列)
func TestListTasks_EmptyArray(t *testing.T) {
	srv := newServer(t)
	res, err := http.Get(srv.URL + "/api/tasks")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d; want 200", res.StatusCode)
	}
	raw, _ := json.Marshal(json.RawMessage(`{"tasks":[]}`))
	var got, want any
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal(raw, &want)
	gm, _ := got.(map[string]any)
	if arr, ok := gm["tasks"].([]any); !ok || len(arr) != 0 {
		t.Errorf(`body = %v; want {"tasks":[]}`, got)
	}
}

// T-001: 未定義ルートは404
func TestNotFound(t *testing.T) {
	srv := newServer(t)
	res, err := http.Get(srv.URL + "/api/nope")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d; want 404", res.StatusCode)
	}
}
