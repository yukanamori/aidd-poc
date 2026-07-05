package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func createTask(t *testing.T, url, title string) string {
	t.Helper()
	res := postJSON(t, url+"/api/tasks", `{"title":"`+title+`"}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("createTask: status = %d", res.StatusCode)
	}
	var task struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(res.Body).Decode(&task); err != nil {
		t.Fatal(err)
	}
	return task.ID
}

func decodeErrCode(t *testing.T, res *http.Response) string {
	t.Helper()
	var eb struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&eb); err != nil {
		t.Fatal(err)
	}
	return eb.Error.Code
}

// T-003: POST /api/tasks/{id}/move(正常系)→ 200 で新しいstatusを返す
func TestMoveTask_OK(t *testing.T) {
	srv := newServer(t)
	id := createTask(t, srv.URL, "x")

	res := postJSON(t, srv.URL+"/api/tasks/"+id+"/move", `{"to":"doing"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d; want 200", res.StatusCode)
	}
	var task struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(res.Body).Decode(&task); err != nil {
		t.Fatal(err)
	}
	if task.Status != "doing" {
		t.Errorf("status = %q; want doing", task.Status)
	}
}

// T-003: 隣接しない遷移 → 422 invalid_transition
func TestMoveTask_SkipDenied422(t *testing.T) {
	srv := newServer(t)
	id := createTask(t, srv.URL, "x")

	res := postJSON(t, srv.URL+"/api/tasks/"+id+"/move", `{"to":"done"}`)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d; want 422", res.StatusCode)
	}
	if code := decodeErrCode(t, res); code != "invalid_transition" {
		t.Errorf("code = %q; want invalid_transition", code)
	}
}

// T-003: 不正な列名 → 400 invalid_status
func TestMoveTask_BadColumn400(t *testing.T) {
	srv := newServer(t)
	id := createTask(t, srv.URL, "x")

	res := postJSON(t, srv.URL+"/api/tasks/"+id+"/move", `{"to":"archived"}`)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d; want 400", res.StatusCode)
	}
	if code := decodeErrCode(t, res); code != "invalid_status" {
		t.Errorf("code = %q; want invalid_status", code)
	}
}

// T-003: 存在しないID → 404 not_found
func TestMoveTask_NotFound404(t *testing.T) {
	srv := newServer(t)
	res := postJSON(t, srv.URL+"/api/tasks/nope/move", `{"to":"doing"}`)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d; want 404", res.StatusCode)
	}
	if code := decodeErrCode(t, res); code != "not_found" {
		t.Errorf("code = %q; want not_found", code)
	}
}
