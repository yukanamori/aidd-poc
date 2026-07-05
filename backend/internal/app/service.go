// Package app はユースケース(アプリケーション層)。ポートにのみ依存する。
package app

import (
	"context"

	"kanban/internal/domain"
	"kanban/internal/port"
)

type TaskService struct {
	repo port.TaskRepository
}

func NewTaskService(repo port.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

// ListTasks は全タスクを返す。
func (s *TaskService) ListTasks(ctx context.Context) ([]domain.Task, error) {
	return s.repo.List(ctx)
}
