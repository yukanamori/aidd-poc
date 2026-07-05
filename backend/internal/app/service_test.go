package app_test

import (
	"context"
	"testing"

	"kanban/internal/adapter/memory"
	"kanban/internal/app"
)

// T-001: 空のリポジトリで一覧が空配列になる
func TestListTasks_Empty(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	tasks, err := svc.ListTasks(context.Background())
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("空のはずが %d 件", len(tasks))
	}
}
