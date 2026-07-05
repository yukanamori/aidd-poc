package app_test

import (
	"context"
	"errors"
	"testing"

	"kanban/internal/adapter/memory"
	"kanban/internal/app"
	"kanban/internal/domain"
)

// T-002: タスク作成ユースケース
func TestCreateTask(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	ctx := context.Background()

	task, err := svc.CreateTask(ctx, "牛乳を買う")
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if task.ID == "" {
		t.Error("IDが空")
	}
	if string(task.Title) != "牛乳を買う" {
		t.Errorf("Title = %q", task.Title)
	}
	if task.Status != domain.StatusTodo {
		t.Errorf("Status = %v; want todo", task.Status)
	}

	tasks, err := svc.ListTasks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != task.ID {
		t.Errorf("一覧に作成タスクが含まれない: %+v", tasks)
	}
}

func TestCreateTask_IDsAreUnique(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	ctx := context.Background()
	seen := map[string]bool{}
	for range 10 {
		task, err := svc.CreateTask(ctx, "x")
		if err != nil {
			t.Fatal(err)
		}
		if seen[task.ID] {
			t.Fatalf("ID重複: %s", task.ID)
		}
		seen[task.ID] = true
	}
}

func TestCreateTask_InvalidTitle(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	_, err := svc.CreateTask(context.Background(), "")
	if !errors.Is(err, domain.ErrInvalidTitle) {
		t.Errorf("ErrInvalidTitle であるべき: %v", err)
	}
	tasks, _ := svc.ListTasks(context.Background())
	if len(tasks) != 0 {
		t.Error("失敗時にタスクが保存されている")
	}
}
