package app_test

import (
	"context"
	"errors"
	"testing"

	"kanban/internal/adapter/memory"
	"kanban/internal/app"
)

// T-005: タスク削除ユースケース
func TestDeleteTask(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	ctx := context.Background()
	task := mustCreate(t, svc, "消すタスク")
	keep := mustCreate(t, svc, "残すタスク")

	if err := svc.DeleteTask(ctx, task.ID); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}

	tasks, err := svc.ListTasks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != keep.ID {
		t.Errorf("削除後の一覧が不正: %+v", tasks)
	}
}

// T-005: 存在しないIDは ErrTaskNotFound
func TestDeleteTask_NotFound(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	err := svc.DeleteTask(context.Background(), "nope")
	if !errors.Is(err, app.ErrTaskNotFound) {
		t.Errorf("ErrTaskNotFound であるべき: %v", err)
	}
}
