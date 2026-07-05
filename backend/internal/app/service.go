// Package app はユースケース(アプリケーション層)。ポートにのみ依存する。
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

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

// CreateTask はタイトルを検証し、Todo状態の新規タスクを保存する。
func (s *TaskService) CreateTask(ctx context.Context, title string) (domain.Task, error) {
	taskTitle, err := domain.NewTaskTitle(title)
	if err != nil {
		return domain.Task{}, err
	}
	task := domain.NewTask(newTaskID(), taskTitle, time.Now())
	if err := s.repo.Create(ctx, task); err != nil {
		return domain.Task{}, err
	}
	return task, nil
}

// newTaskID は一意なタスクIDを生成する(外部依存を増やさないため標準ライブラリのみ使用)。
func newTaskID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand が失敗するのは極めて異常な状況。時刻ベースにフォールバックする。
		return hex.EncodeToString([]byte(time.Now().Format(time.RFC3339Nano)))
	}
	return hex.EncodeToString(b)
}
