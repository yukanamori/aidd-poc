package domain_test

import (
	"errors"
	"strings"
	"testing"

	"kanban/internal/domain"
)

// T-002: value object TaskTitle(1〜100文字、空白のみ不可)
func TestNewTaskTitle(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantErr bool
	}{
		{"空文字はエラー", "", true},
		{"半角空白のみはエラー", "   ", true},
		{"全角空白のみはエラー", "　　", true},
		{"1文字は成功", "a", false},
		{"100文字ちょうどは成功", strings.Repeat("あ", 100), false},
		{"101文字はエラー(バイトでなくルーン数)", strings.Repeat("あ", 101), true},
		{"通常のタイトルは成功", "牛乳を買う", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			title, err := domain.NewTaskTitle(c.in)
			if c.wantErr {
				if err == nil {
					t.Fatalf("NewTaskTitle(%q): エラーになるべき", c.in)
				}
				if !errors.Is(err, domain.ErrInvalidTitle) {
					t.Errorf("ErrInvalidTitle であるべき: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewTaskTitle(%q): %v", c.in, err)
			}
			if string(title) != c.in {
				t.Errorf("値が保持されない: %q != %q", title, c.in)
			}
		})
	}
}
