package domain_test

import (
	"errors"
	"testing"

	"kanban/internal/domain"
)

// T-003: 状態遷移は隣接列間のみ(Todo⇄Doing⇄Done)
func TestTransition(t *testing.T) {
	allowed := []struct{ from, to domain.Status }{
		{domain.StatusTodo, domain.StatusDoing},
		{domain.StatusDoing, domain.StatusDone},
		{domain.StatusDoing, domain.StatusTodo},
		{domain.StatusDone, domain.StatusDoing},
	}
	for _, c := range allowed {
		if err := domain.ValidateTransition(c.from, c.to); err != nil {
			t.Errorf("%s→%s は許可されるべき: %v", c.from, c.to, err)
		}
	}

	denied := []struct{ from, to domain.Status }{
		{domain.StatusTodo, domain.StatusDone},
		{domain.StatusDone, domain.StatusTodo},
		{domain.StatusTodo, domain.StatusTodo},
		{domain.StatusDoing, domain.StatusDoing},
		{domain.StatusDone, domain.StatusDone},
	}
	for _, c := range denied {
		err := domain.ValidateTransition(c.from, c.to)
		if err == nil {
			t.Errorf("%s→%s は拒否されるべき", c.from, c.to)
			continue
		}
		if !errors.Is(err, domain.ErrInvalidTransition) {
			t.Errorf("ErrInvalidTransition であるべき: %v", err)
		}
	}
}
