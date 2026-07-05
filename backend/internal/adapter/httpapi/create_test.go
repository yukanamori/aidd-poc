package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func postJSON(t *testing.T, url, body string) *http.Response {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

// T-002: POST /api/tasks(正常系)→ 201、一覧に反映
func TestCreateTask_Created(t *testing.T) {
	srv := newServer(t)
	res := postJSON(t, srv.URL+"/api/tasks", `{"title":"牛乳を買う"}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d; want 201", res.StatusCode)
	}
	var task map[string]any
	if err := json.NewDecoder(res.Body).Decode(&task); err != nil {
		t.Fatal(err)
	}
	if task["id"] == "" || task["title"] != "牛乳を買う" || task["status"] != "todo" {
		t.Errorf("body = %v", task)
	}

	res2, err := http.Get(srv.URL + "/api/tasks")
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	var list struct {
		Tasks []map[string]any `json:"tasks"`
	}
	if err := json.NewDecoder(res2.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Tasks) != 1 || list.Tasks[0]["title"] != "牛乳を買う" {
		t.Errorf("一覧に反映されない: %v", list.Tasks)
	}
}

// T-002: タイトル不正 → 400 invalid_title
func TestCreateTask_InvalidTitle400(t *testing.T) {
	srv := newServer(t)
	for _, body := range []string{
		`{"title":""}`,
		`{"title":"   "}`,
		`{"title":"` + strings.Repeat("あ", 101) + `"}`,
	} {
		res := postJSON(t, srv.URL+"/api/tasks", body)
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("body %s: status = %d; want 400", body, res.StatusCode)
			continue
		}
		var eb struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.NewDecoder(res.Body).Decode(&eb); err != nil {
			t.Fatal(err)
		}
		if eb.Error.Code != "invalid_title" {
			t.Errorf("code = %q; want invalid_title", eb.Error.Code)
		}
	}
}

// T-002: 不正JSON → 400 bad_request
func TestCreateTask_BadJSON400(t *testing.T) {
	srv := newServer(t)
	res := postJSON(t, srv.URL+"/api/tasks", `{not json`)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d; want 400", res.StatusCode)
	}
	var eb struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&eb); err != nil {
		t.Fatal(err)
	}
	if eb.Error.Code != "bad_request" {
		t.Errorf("code = %q; want bad_request", eb.Error.Code)
	}
}
