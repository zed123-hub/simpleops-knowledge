package dbswitch

import "github.com/zed123-hub/simpleops-knowledge/internal/storage"

// Program 说明是哪个程序在换库：库名和迁移脚本。测试新地址时按它检查“是不是这个程序的库”、表结构版本和同名表。
type Program struct {
	Name     string      // 页面上显示的名字
	Database string      // 程序自己的库名（地址里没写库名时用它）
	Set      storage.Set // 程序自己的迁移脚本
}

// KnowledgeProgram 是知识库平台（simpleops-knowledge）：库 simpleops_knowledge，要 pgvector。
var KnowledgeProgram = Program{Name: "SimpleOps Knowledge", Database: storage.KnowledgeDatabase, Set: storage.KnowledgeSet}

// agentName 是 SimpleOps Agent 的名字：新地址是 Agent 的库时，提示里说清楚。
const agentName = "SimpleOps Agent"

// program 返回 Switcher 换的是哪个程序的库（没设时是知识库平台）。
func (s *Switcher) program() Program {
	if s.Program.Database == "" {
		return KnowledgeProgram
	}
	return s.Program
}
