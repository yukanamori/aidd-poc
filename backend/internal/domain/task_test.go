package domain_test

import (
	"testing"
	"time"

	"kanban/internal/domain"
)

// T-001: ドメインの最小骨格(Status と Task)
func TestParseStatus(t *testing.T) {
	cases := []struct {
		in      string
		want    domain.Status
		wantErr bool
	}{
		{"todo", domain.StatusTodo, false},
		{"doing", domain.StatusDoing, false},
		{"done", domain.StatusDone, false},
		{"", "", true},
		{"archived", "", true},
		{"TODO", "", true}, // 大文字は不正(API契約は小文字)
	}
	for _, c := range cases {
		got, err := domain.ParseStatus(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("ParseStatus(%q): エラーになるべき", c.in)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("ParseStatus(%q) = %v, %v; want %v", c.in, got, err, c.want)
		}
	}
}

func TestNewTask(t *testing.T) {
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	task := domain.NewTask("id-1", "牛乳を買う", now)
	if task.ID != "id-1" || task.Title != "牛乳を買う" {
		t.Errorf("NewTask: id/title が保持されない: %+v", task)
	}
	if task.Status != domain.StatusTodo {
		t.Errorf("NewTask: 初期状態はtodoであるべき: %v", task.Status)
	}
	if !task.CreatedAt.Equal(now) || !task.UpdatedAt.Equal(now) {
		t.Errorf("NewTask: 時刻が保持されない: %+v", task)
	}
}
