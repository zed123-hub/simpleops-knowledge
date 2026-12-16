package httpapi

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/zed123-hub/simpleops-knowledge/internal/inventory"
)

// 本文件是“项目和库”的修改接口：增删改项目和环境（登记在 data_dir/libraries.json）。

// maxInventorySize 是一次提交的登记 JSON 最大字节数。
const maxInventorySize = 2 << 20

// getInventory 返回完整的登记 JSON 和是否可写。GET /api/v1/inventory
func (h *Handlers) getInventory(c *gin.Context) {
	doc, err := h.Editor.Document()
	if err != nil {
		errorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp := gin.H{"path": h.Editor.Path(), "writable": true, "document": string(doc)}
	if err := h.Editor.Writable(); err != nil {
		resp["writable"], resp["readonly_reason"] = false, err.Error()
	}
	c.JSON(http.StatusOK, resp)
}

// replaceInventory 用请求体里的完整 JSON 替换登记。PUT /api/v1/inventory
func (h *Handlers) replaceInventory(c *gin.Context) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, maxInventorySize+1))
	if err != nil || len(raw) > maxInventorySize {
		errorJSON(c, http.StatusBadRequest, "登记内容读取失败或超过 2 MB")
		return
	}
	h.respondInventoryChange(c, h.Editor.ReplaceAll(raw))
}

// changeInventory 新增、修改或删除一个项目或环境。POST /api/v1/inventory/changes
//
//	{"op": "add", "kind": "project", "item": {...}}
//	{"op": "update", "kind": "environment", "project_id": "demo", "id": "dev", "item": {...}}
//	{"op": "delete", "kind": "environment", "project_id": "demo", "id": "dev"}
func (h *Handlers) changeInventory(c *gin.Context) {
	var change inventory.Change
	if err := c.ShouldBindJSON(&change); err != nil {
		errorJSON(c, http.StatusBadRequest, "请求格式错误："+err.Error())
		return
	}
	h.respondInventoryChange(c, h.Editor.Apply(change))
}

// respondInventoryChange 统一返回修改结果：校验不通过时返回 400 和全部问题。
func (h *Handlers) respondInventoryChange(c *gin.Context, err error) {
	var validation *inventory.ValidationError
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"ok": true, "scopes": h.Inventory.Scopes()})
	case errors.As(err, &validation):
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "没有保存：登记内容有问题", "problems": validation.Problems})
	default:
		errorJSON(c, http.StatusInternalServerError, err.Error())
	}
}
