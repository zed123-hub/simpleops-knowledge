package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/zed123-hub/simpleops-knowledge/internal/credstore"
)

// 凭据（管理员）：Git 来源的只读令牌。只能写入、覆盖、删除，接口永远不返回内容（见 internal/credstore）。

// credentialUse 是用到某个凭据的一处：现在只有 Git 来源。
type credentialUse struct {
	Kind string `json:"kind"` // git_source
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	// Scope 是“项目/环境”（项目通用库只有项目）
	Scope string `json:"scope"`
}

// credentialView 是凭据列表里的一项：名字、引用、大小、更新时间，和谁在用。
type credentialView struct {
	credstore.Info
	UsedBy []credentialUse `json:"used_by"`
}

// listCredentials 列出凭据（没有内容）。GET /api/v1/credentials
func (h *Handlers) listCredentials(c *gin.Context) {
	if h.Credentials == nil {
		c.JSON(http.StatusOK, gin.H{"credentials": []credentialView{}})
		return
	}
	list, err := h.Credentials.List()
	if err != nil {
		errorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}
	uses := map[string][]credentialUse{}
	if h.GitSync != nil {
		sources, err := h.GitSync.CredentialUses(c.Request.Context())
		if err != nil {
			errorJSON(c, http.StatusInternalServerError, err.Error())
			return
		}
		for ref, list := range sources {
			for _, src := range list {
				scope := src.ProjectID
				if src.Environment != "" {
					scope += "/" + src.Environment
				}
				uses[ref] = append(uses[ref], credentialUse{Kind: "git_source", ID: strconv.FormatUint(uint64(src.ID), 10), Name: src.Name, Scope: scope})
			}
		}
	}
	out := make([]credentialView, len(list))
	for i, info := range list {
		out[i] = credentialView{Info: info, UsedBy: append([]credentialUse{}, uses[info.Ref]...)}
	}
	c.JSON(http.StatusOK, gin.H{"credentials": out})
}

// putCredentialRequest 是写入凭据的请求体。
type putCredentialRequest struct {
	Value string `json:"value"`
}

// putCredential 写入或覆盖一个凭据，返回它的引用。PUT /api/v1/credentials/:name
func (h *Handlers) putCredential(c *gin.Context) {
	if h.Credentials == nil {
		errorJSON(c, http.StatusServiceUnavailable, "没有启用凭据保管")
		return
	}
	var req putCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorJSON(c, http.StatusBadRequest, "需要 value")
		return
	}
	info, err := h.Credentials.Put(c.Param("name"), req.Value)
	if err != nil {
		errorJSON(c, http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusOK, info)
}

// deleteCredential 删除一个凭据。DELETE /api/v1/credentials/:name
func (h *Handlers) deleteCredential(c *gin.Context) {
	if h.Credentials == nil {
		errorJSON(c, http.StatusServiceUnavailable, "没有启用凭据保管")
		return
	}
	err := h.Credentials.Delete(c.Param("name"))
	switch {
	case errors.Is(err, credstore.ErrNotFound):
		errorJSON(c, http.StatusNotFound, err.Error())
	case err != nil:
		errorJSON(c, http.StatusBadRequest, err.Error())
	default:
		c.Status(http.StatusNoContent)
	}
}
