package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// listScopes 列出所有“项目 + 环境”（每个是一个环境库），供页面选择。GET /api/v1/scopes
func (h *Handlers) listScopes(c *gin.Context) {
	scopes := h.Inventory.Scopes()
	if p := principalOf(c); len(p.Projects) > 0 { // 限定了项目的接口令牌只看到那几个项目
		visible := scopes[:0:0]
		for _, s := range scopes {
			if p.AllowsProject(s.ProjectID) {
				visible = append(visible, s)
			}
		}
		scopes = visible
	}
	c.JSON(http.StatusOK, gin.H{"scopes": scopes})
}
