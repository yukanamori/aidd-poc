package domain

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ErrInvalidTitle はタスクタイトルが不正なときの sentinel エラー。
var ErrInvalidTitle = errors.New("タイトルが不正です")

// TaskTitle はタスクのタイトル(value object)。1〜100ルーン、空白のみ(全角含む)は不可。
type TaskTitle string

// NewTaskTitle は文字列を検証してタイトルに変換する。
func NewTaskTitle(s string) (TaskTitle, error) {
	if strings.TrimSpace(s) == "" {
		return "", fmt.Errorf("タイトルは空にできません: %w", ErrInvalidTitle)
	}
	if n := utf8.RuneCountInString(s); n > 100 {
		return "", fmt.Errorf("タイトルは100文字以内である必要があります(%d文字): %w", n, ErrInvalidTitle)
	}
	return TaskTitle(s), nil
}
