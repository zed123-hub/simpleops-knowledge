// Package httpapi 是知识库平台的 HTTP 接口层（基于 Gin）。
//
// 这一层只做三件事：
//  1. 校验请求参数，转换成业务参数；
//  2. 调用业务服务（rag 知识库、kbsync Git 同步、access 账号和令牌等）；
//  3. 把结果转成 JSON 返回。
//
// 这里不写业务逻辑。路由都在 knowledge_router.go 的 NewKnowledgeRouter 里，接口以 /api/v1 开头，MCP 在 /mcp。
package httpapi

import (
	"io/fs"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/zed123-hub/simpleops-knowledge/internal/access"
	"github.com/zed123-hub/simpleops-knowledge/internal/credstore"
	"github.com/zed123-hub/simpleops-knowledge/internal/dbswitch"
	"github.com/zed123-hub/simpleops-knowledge/internal/inventory"
	"github.com/zed123-hub/simpleops-knowledge/internal/kbsync"
	"github.com/zed123-hub/simpleops-knowledge/internal/rag"
	"github.com/zed123-hub/simpleops-knowledge/internal/usage"
)

// Handlers 汇总接口层需要的业务服务。
type Handlers struct {
	Knowledge *rag.Service    // RAG 知识库
	GitSync   *kbsync.Service // 知识库更新策略：文件夹绑定 Git 仓库目录（为 nil 时不提供）
	KB        *KnowledgeSite  // 知识库平台自己的信息和 MCP 服务
	// Inventory 是“项目和库”（data_dir/libraries.json）：每个项目一个通用库，每个环境一个环境库。
	Inventory *inventory.Inventory
	Editor    *inventory.Editor // 项目和库的增删改
	Usage     *usage.Service    // 向量、重排、图片理解模型的 token 用量（为 nil 时不提供）
	// Credentials 是凭据保管处（Git 来源的只读令牌；为 nil 时不能在网页上保存凭据）。
	Credentials *credstore.Store
	// Access 是登录、账号、角色、接口令牌和操作日志。为 nil 时不校验（仅限本机开发和测试），所有人都当根账号。
	Access *access.Service
	// Database 返回“设定 › 数据库”页面的信息（为 nil 时不提供）。
	Database DatabaseInfo
	// DBSwitch 是更换数据库地址（为 nil 时不提供）。
	DBSwitch *dbswitch.Switcher
	Web      fs.FS // 网页文件（编进程序的，或开发时的 frontend/dist），为 nil 表示不提供网页
	// TrustedProxies 是可信反向代理（config.yaml 的 server.trusted_proxies）。只有从这些地址来的请求才认
	// X-Forwarded-For / X-Real-IP；为空时一律用 TCP 连接的地址（登录限速、操作日志的来源都靠它）。
	TrustedProxies []string
}

// errorJSON 统一的错误返回格式：{"error": "原因"}。
func errorJSON(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}

// idParam 读取路径里的 :id（正整数），不对时直接返回 400。
func idParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		errorJSON(c, http.StatusBadRequest, "ID 必须是正整数")
		return 0, false
	}
	return uint(id), true
}
