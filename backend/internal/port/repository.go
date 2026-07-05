// Package port はアプリケーション層が依存するインターフェース(ポート)を定義する。
package port

import (
	"context"
	"errors"

	"kanban/internal/domain"
)

// ErrNotFound はIDに対応するタスクが存在しないときの sentinel エラー。
var ErrNotFound = errors.New("タスクが見つかりません")

// TaskRepository はタスク永続化のポート。アダプタ(memory / dynamodb)が実装する。
type TaskRepository interface {
	List(ctx context.Context) ([]domain.Task, error)
	Create(ctx context.Context, task domain.Task) error
	// Get はIDでタスクを取得する。見つからない場合は ErrNotFound を返す。
	Get(ctx context.Context, id string) (domain.Task, error)
	// Update は既存タスクを更新する。見つからない場合は ErrNotFound を返す。
	Update(ctx context.Context, task domain.Task) error
	// Delete はIDでタスクを削除する。見つからない場合は ErrNotFound を返す。
	Delete(ctx context.Context, id string) error
}
