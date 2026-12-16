package kbsync

import (
	"context"
)

// 本文件记下每次同步“通知了没有”。知识库平台还没有通知渠道（邮件、飞书等在 SimpleOps Agent 那边），
// 所以这里只按来源的通知方式（默认只在失败时）写一句说明，同步记录里看得到；以后平台有了通知渠道再真正发送。

// shouldNotify 判断这次同步要不要通知：“只在失败时”包括整次失败和有文件失败。
func shouldNotify(mode string, run *Run) bool {
	switch mode {
	case NotifyAlways:
		return true
	case NotifyFailure:
		return run.Status == RunFailed || run.Status == RunPartial
	}
	return false
}

// notifyRun 按通知方式写下这次同步的通知结果。
func (s *Service) notifyRun(ctx context.Context, src *Source, run *Run) {
	result := "知识库平台还没有通知渠道，没有发送"
	if !shouldNotify(src.NotifyMode, run) {
		if src.NotifyMode == NotifyNone {
			result = "来源设为不通知"
		} else {
			result = "同步成功，按“只在失败时通知”没有发送"
		}
	}
	run.NotifyResult = result
	s.db.WithContext(context.WithoutCancel(ctx)).Model(run).Update("notify_result", result)
}
