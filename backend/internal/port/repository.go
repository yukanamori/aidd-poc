// Package port はアプリケーション層が依存するインターフェース(ポート)を定義する。
package port

import (
	"context"

	"kanban/internal/domain"
)

// TaskRepository はタスク永続化のポート。アダプタ(memory / dynamodb)が実装する。
type TaskRepository interface {
	List(ctx context.Context) ([]domain.Task, error)
	Create(ctx context.Context, task domain.Task) error
}
