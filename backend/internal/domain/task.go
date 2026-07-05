// Package domain はカンバンボードのドメインモデル(外部依存なし)。
package domain

import (
	"fmt"
	"time"
)

// Status はタスクの列(状態)。API契約上は小文字固定。
type Status string

const (
	StatusTodo  Status = "todo"
	StatusDoing Status = "doing"
	StatusDone  Status = "done"
)

// ParseStatus は文字列を検証付きで Status に変換する。
func ParseStatus(s string) (Status, error) {
	switch Status(s) {
	case StatusTodo, StatusDoing, StatusDone:
		return Status(s), nil
	default:
		return "", fmt.Errorf("不正な状態: %q", s)
	}
}

// Task はボード上の1タスク。
type Task struct {
	ID        string
	Title     TaskTitle
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewTask は Todo 状態の新規タスクを作る。
func NewTask(id string, title TaskTitle, now time.Time) Task {
	return Task{ID: id, Title: title, Status: StatusTodo, CreatedAt: now, UpdatedAt: now}
}
