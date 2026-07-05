// Package app はユースケース(アプリケーション層)。ポートにのみ依存する。
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"kanban/internal/domain"
	"kanban/internal/port"
)

// ErrTaskNotFound はIDに対応するタスクが存在しないときの sentinel エラー。
var ErrTaskNotFound = errors.New("タスクが見つかりません")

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

// MoveTask はタスクを別の列へ移す。隣接列間以外への遷移は domain.ErrInvalidTransition、
// 存在しないIDは ErrTaskNotFound を返す。失敗時は永続化を変更しない。
func (s *TaskService) MoveTask(ctx context.Context, id string, to domain.Status) (domain.Task, error) {
	task, err := s.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, port.ErrNotFound) {
			return domain.Task{}, fmt.Errorf("タスク %q: %w", id, ErrTaskNotFound)
		}
		return domain.Task{}, err
	}
	if err := domain.ValidateTransition(task.Status, to); err != nil {
		return domain.Task{}, err
	}
	task.Status = to
	task.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, task); err != nil {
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
