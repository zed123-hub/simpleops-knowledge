package rag

import "github.com/zed123-hub/simpleops-knowledge/internal/sensitive"

// 敏感信息检测在 internal/sensitive。这里起几个别名，知识库里的代码写起来短一些。

// 敏感信息的处理方式。
const (
	SensitiveAsk  = sensitive.SensitiveAsk
	SensitiveMask = sensitive.SensitiveMask
	SensitiveKeep = sensitive.SensitiveKeep
)

type (
	// SensitiveCount 是一个版本里检测到的某类敏感信息的数量（不记原文）。
	SensitiveCount = sensitive.SensitiveCount
	// Finding 是检测到的一处敏感信息。
	Finding = sensitive.Finding
	// SensitiveError 表示内容里有敏感信息，需要用户决定怎么处理。
	SensitiveError = sensitive.SensitiveError
)

func applySensitivePolicy(content, mode string) (string, []SensitiveCount, error) {
	return sensitive.ApplyPolicy(content, mode)
}

// truncateRunes 按字符截短。
func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
