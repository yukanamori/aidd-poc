package httpapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func deleteReq(t *testing.T, url, id string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, url+"/api/tasks/"+id, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

// T-005: DELETE /api/tasks/{id} → 204(ボディなし)、一覧から消える
func TestDeleteTask_NoContent(t *testing.T) {
	srv := newServer(t)
	id := createTask(t, srv.URL, "消すタスク")

	res := deleteReq(t, srv.URL, id)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d; want 204", res.StatusCode)
	}
	body, _ := io.ReadAll(res.Body)
	if len(body) != 0 {
		t.Errorf("204のボディは空であるべき: %q", body)
	}

	res2, err := http.Get(srv.URL + "/api/tasks")
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	var list struct {
		Tasks []struct {
			ID string `json:"id"`
		} `json:"tasks"`
	}
	if err := json.NewDecoder(res2.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	for _, task := range list.Tasks {
		if task.ID == id {
			t.Error("削除したタスクが一覧に残っている")
		}
	}
}

// T-005: 存在しないID → 404 not_found
func TestDeleteTask_NotFound404(t *testing.T) {
	srv := newServer(t)
	res := deleteReq(t, srv.URL, "nope")
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d; want 404", res.StatusCode)
	}
	if code := decodeErrCode(t, res); code != "not_found" {
		t.Errorf("code = %q; want not_found", code)
	}
}
