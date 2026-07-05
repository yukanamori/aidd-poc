package app_test

import (
	"context"
	"errors"
	"testing"

	"kanban/internal/adapter/memory"
	"kanban/internal/app"
	"kanban/internal/domain"
)

// T-004: Doing列のWIP制限は3件(制限値はdomain層の定数)
func TestDoingWIPLimitIsThree(t *testing.T) {
	if domain.DoingWIPLimit != 3 {
		t.Errorf("DoingWIPLimit = %d; want 3", domain.DoingWIPLimit)
	}
}

func fillDoing(t *testing.T, svc *app.TaskService, n int) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < n; i++ {
		task := mustCreate(t, svc, "doing埋め")
		if _, err := svc.MoveTask(ctx, task.ID, domain.StatusDoing); err != nil {
			t.Fatalf("%d件目のdoing遷移: %v", i+1, err)
		}
	}
}

// T-004: Doingに3件あるとき4件目の流入は ErrWIPLimitExceeded、状態は不変
func TestMoveTask_WIPLimitExceeded(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	ctx := context.Background()
	fillDoing(t, svc, 3)

	fourth := mustCreate(t, svc, "4件目")
	_, err := svc.MoveTask(ctx, fourth.ID, domain.StatusDoing)
	if !errors.Is(err, domain.ErrWIPLimitExceeded) {
		t.Fatalf("ErrWIPLimitExceeded であるべき: %v", err)
	}

	tasks, _ := svc.ListTasks(ctx)
	var doing, todo int
	for _, task := range tasks {
		switch task.Status {
		case domain.StatusDoing:
			doing++
		case domain.StatusTodo:
			todo++
		}
	}
	if doing != 3 || todo != 1 {
		t.Errorf("doing=%d todo=%d; want 3/1(失敗時不変)", doing, todo)
	}
}

// T-004: Doingが2件なら3件目は成功する(境界値)
func TestMoveTask_WIPLimitBoundary(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	ctx := context.Background()
	fillDoing(t, svc, 2)

	third := mustCreate(t, svc, "3件目")
	if _, err := svc.MoveTask(ctx, third.ID, domain.StatusDoing); err != nil {
		t.Errorf("3件目のdoing遷移は成功すべき: %v", err)
	}
}

// T-004: Doingからの流出(doing→done)は3件のときでも成功する
func TestMoveTask_WIPLimitOnlyRestrictsInflow(t *testing.T) {
	svc := app.NewTaskService(memory.NewTaskRepository())
	ctx := context.Background()
	fillDoing(t, svc, 3)

	tasks, _ := svc.ListTasks(ctx)
	var target string
	for _, task := range tasks {
		if task.Status == domain.StatusDoing {
			target = task.ID
			break
		}
	}
	if _, err := svc.MoveTask(ctx, target, domain.StatusDone); err != nil {
		t.Errorf("doing→done はWIP制限の対象外であるべき: %v", err)
	}
}
