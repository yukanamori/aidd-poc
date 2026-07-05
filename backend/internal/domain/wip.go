package domain

import (
	"errors"
	"fmt"
)

// DoingWIPLimit はDoing列に同時に置ける最大タスク数(ADR-0005)。
const DoingWIPLimit = 3

// ErrWIPLimitExceeded はDoing列がWIP制限に達しているときの sentinel エラー。
var ErrWIPLimitExceeded = errors.New("DoingのWIP制限を超えています")

// ValidateWIPLimit はDoingへの流入(to == StatusDoing)についてのみWIP制限を検証する。
// 流出・Doing以外への遷移は対象外(nilを返す)。doingCount は遷移前のDoing件数。
func ValidateWIPLimit(to Status, doingCount int) error {
	if to != StatusDoing {
		return nil
	}
	if doingCount >= DoingWIPLimit {
		return fmt.Errorf("Doingが%d件で上限(%d件)です: %w", doingCount, DoingWIPLimit, ErrWIPLimitExceeded)
	}
	return nil
}
