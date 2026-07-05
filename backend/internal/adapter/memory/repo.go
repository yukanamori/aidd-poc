// Package memory は TaskRepository のインメモリ実装(ローカル実行・E2E・単体テスト用)。
package memory

import (
	"context"
	"sync"

	"kanban/internal/domain"
	"kanban/internal/port"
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

// Get はIDでタスクを取得する。見つからない場合は port.ErrNotFound を返す。
func (r *TaskRepository) Get(_ context.Context, id string) (domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, t := range r.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return domain.Task{}, port.ErrNotFound
}

// Update は既存タスクを更新する。見つからない場合は port.ErrNotFound を返す。
func (r *TaskRepository) Update(_ context.Context, task domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, t := range r.tasks {
		if t.ID == task.ID {
			r.tasks[i] = task
			return nil
		}
	}
	return port.ErrNotFound
}

// Delete はIDでタスクを削除する。見つからない場合は port.ErrNotFound を返す。
func (r *TaskRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, t := range r.tasks {
		if t.ID == id {
			r.tasks = append(r.tasks[:i], r.tasks[i+1:]...)
			return nil
		}
	}
	return port.ErrNotFound
}
