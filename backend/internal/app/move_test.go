package app_test

import (
	"context"
	"errors"
	"testing"

	"kanban/internal/adapter/memory"
	"kanban/internal/app"
	"kanban/internal/domain"
)

func mustCreate(t *testing.T, svc *app.TaskService, title string) domain.Task {
	t.Helper()
	task, err := svc.CreateTask(context.Background(), title)
	if err != nil {
		t.Fatal(err)
	}
	return task
}

// T-003: 隣接遷移の成功(todo→doing→done→doing→todo)
func TestMoveTask_AdjacentTransitions(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	ctx := context.Background()
	task := mustCreate(t, svc, "x")

	for _, to := range []domain.Status{
		domain.StatusDoing, domain.StatusDone, domain.StatusDoing, domain.StatusTodo,
	} {
		moved, err := svc.MoveTask(ctx, task.ID, to)
		if err != nil {
			t.Fatalf("MoveTask(%s): %v", to, err)
		}
		if moved.Status != to {
			t.Fatalf("Status = %v; want %v", moved.Status, to)
		}
	}

	// 永続化にも反映されている
	tasks, _ := svc.ListTasks(ctx)
	if len(tasks) != 1 || tasks[0].Status != domain.StatusTodo {
		t.Errorf("永続化が更新されていない: %+v", tasks)
	}
}

// T-003: 隣接しない遷移は ErrInvalidTransition
func TestMoveTask_SkipTransitionDenied(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	ctx := context.Background()
	task := mustCreate(t, svc, "x")

	_, err := svc.MoveTask(ctx, task.ID, domain.StatusDone)
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Errorf("todo→done は ErrInvalidTransition であるべき: %v", err)
	}
	// 失敗時は状態が変わらない
	tasks, _ := svc.ListTasks(ctx)
	if tasks[0].Status != domain.StatusTodo {
		t.Errorf("失敗時に状態が変わっている: %v", tasks[0].Status)
	}
}

// T-003: 存在しないIDは ErrTaskNotFound
func TestMoveTask_NotFound(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	_, err := svc.MoveTask(context.Background(), "nope", domain.StatusDoing)
	if !errors.Is(err, app.ErrTaskNotFound) {
		t.Errorf("ErrTaskNotFound であるべき: %v", err)
	}
}
