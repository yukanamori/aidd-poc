package httpapi_test

import (
	"net/http"
	"testing"
)

func moveTaskReq(t *testing.T, url, id, to string) *http.Response {
	t.Helper()
	return postJSON(t, url+"/api/tasks/"+id+"/move", `{"to":"`+to+`"}`)
}

// T-004: WIP超過 → 422 {"error":{"code":"wip_limit"}}
func TestMoveTask_WIPLimit422(t *testing.T) {
	srv := newServer(t)
	for i := 0; i < 3; i++ {
		id := createTask(t, srv.URL, "wip")
		if res := moveTaskReq(t, srv.URL, id, "doing"); res.StatusCode != http.StatusOK {
			t.Fatalf("%d件目: status = %d", i+1, res.StatusCode)
		}
	}

	fourth := createTask(t, srv.URL, "4件目")
	res := moveTaskReq(t, srv.URL, fourth, "doing")
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d; want 422", res.StatusCode)
	}
	if code := decodeErrCode(t, res); code != "wip_limit" {
		t.Errorf("code = %q; want wip_limit", code)
	}
}
