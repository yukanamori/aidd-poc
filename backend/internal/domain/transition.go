package domain

import (
	"errors"
	"fmt"
)

// ErrInvalidTransition は許可されていない状態遷移が要求されたときの sentinel エラー。
var ErrInvalidTransition = errors.New("許可されていない状態遷移です")

// adjacent は各状態からの遷移可能先(隣接列のみ、同一状態は不可)。
var adjacent = map[Status][]Status{
	StatusTodo:  {StatusDoing},
	StatusDoing: {StatusTodo, StatusDone},
	StatusDone:  {StatusDoing},
}

// ValidateTransition は from から to への遷移が隣接列間(Todo⇄Doing⇄Done)か検証する。
func ValidateTransition(from, to Status) error {
	for _, allowed := range adjacent[from] {
		if allowed == to {
			return nil
		}
	}
	return fmt.Errorf("%s→%s は許可されていません: %w", from, to, ErrInvalidTransition)
}
