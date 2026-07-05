// Package memory は TaskRepository のインメモリ実装(ローカル実行・E2E・単体テスト用)。
package memory

import (
	"context"
	"sync"

	"kanban/internal/domain"
)

type TaskRepository struct {
	mu    sync.RWMutex
	tasks []domain.Task
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{tasks: []domain.Task{}}
}

func (r *TaskRepository) List(_ context.Context) ([]domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Task, len(r.tasks))
	copy(out, r.tasks)
	return out, nil
}

// Create はタスクを追加保存する。
func (r *TaskRepository) Create(_ context.Context, task domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks = append(r.tasks, task)
	return nil
}
