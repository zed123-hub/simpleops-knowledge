package httpapi

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/zed123-hub/simpleops-knowledge/internal/rag"
)

// 本文件是请求体的大小和读取时限（和 SimpleOps Agent 的做法一样，数字按知识库的接口定）。
//
//   - 大小：普通接口最多 1MB；文档正文 11MB、上传文件 204MB、项目和库 2MB 单独放宽（bodyLimits）。超了直接回 413，不往下处理。
//     登录这类不用登录就能调的接口也在内：不限的话，谁都能用几个大请求把内存吃满。
//   - 时限：普通接口的请求体要在 1 分钟内传完，上传文件 10 分钟。
//
// 为什么不用 http.Server.ReadTimeout：它对整个连接生效，请求体读完以后还在计时，到点会把请求的 context 取消，
// 测试模型、导入大文件这类要等一会儿才返回的接口会被误伤。所以这里只在“读请求体”这一段设时限：
// 普通接口在中间件里就把请求体整个读进内存，读完马上清掉时限，再交给处理函数；
// 上传的文件太大不读进内存，由处理函数解析完表单后清掉时限（parseUpload）。

const (
	defaultBodyLimit  int64 = 1 << 20 // 普通接口的请求体上限
	bodyReadTimeout         = time.Minute
	uploadReadTimeout       = 10 * time.Minute

	// contentBodyLimit 是带文档正文的接口的上限：正文最多 rag.MaxContentBytes（5MB），
	// 换行、引号在 JSON 里要写成两个字符，所以按两倍算，再加 1MB 放标题、说明这些字段。
	contentBodyLimit int64 = 2*rag.MaxContentBytes + 1<<20
	// uploadBodyLimit 是上传文件的上限：合计 200MB，再加 4MB 放表单本身的开销（传整个文件夹时每个文件都带一段说明）。
	uploadBodyLimit int64 = rag.MaxZipBytes + 4<<20
)

// bodyLimits 是请求体上限比默认大的接口（方法 + 路由 → 上限）。
var bodyLimits = map[string]int64{
	uploadRoute: uploadBodyLimit,

	"POST /api/v1/knowledge/documents":                        contentBodyLimit,
	"PUT /api/v1/knowledge/documents/:id/content":             contentBodyLimit,
	"POST /api/v1/knowledge/integration/documents":            contentBodyLimit,
	"PUT /api/v1/knowledge/integration/documents/:id/content": contentBodyLimit,
	"POST /api/v1/knowledge/integration/incident-drafts":      contentBodyLimit,

	"PUT /api/v1/inventory":          maxInventorySize,
	"POST /api/v1/inventory/changes": maxInventorySize,
}

// uploadRoute 是上传文件的接口：请求体太大，不读进内存，时限也长一些。
const uploadRoute = "POST /api/v1/knowledge/upload"

// limitBody 限制请求体的大小和读取时限。没有请求体的请求（GET）直接放过。
func limitBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body == nil || c.Request.Body == http.NoBody || c.Request.ContentLength == 0 {
			c.Next()
			return
		}
		route := c.Request.Method + " " + c.FullPath()
		limit, ok := bodyLimits[route]
		if !ok {
			limit = defaultBodyLimit
		}
		if c.Request.ContentLength > limit {
			errorJSON(c, http.StatusRequestEntityTooLarge, tooLargeText(limit))
			return
		}
		rc := http.NewResponseController(c.Writer)
		if route == uploadRoute {
			_ = rc.SetReadDeadline(time.Now().Add(uploadReadTimeout))
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
			c.Next()
			return
		}
		_ = rc.SetReadDeadline(time.Now().Add(bodyReadTimeout))
		raw, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, limit))
		_ = rc.SetReadDeadline(time.Time{}) // 读完了：后面处理多久都不受影响
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			errorJSON(c, http.StatusRequestEntityTooLarge, tooLargeText(limit))
			return
		case err != nil:
			errorJSON(c, http.StatusBadRequest, "读取请求内容失败（传得太慢或连接断开了）")
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(raw))
		c.Next()
	}
}

// parseUpload 读完并解析上传的表单（大于 8MB 的部分 Gin 写到临时文件），然后清掉读取时限，后面导入多久都不受影响。
// 要在读任何表单字段之前调用。太大或没传完时回答错误并返回 false。
func parseUpload(c *gin.Context) bool {
	_, err := c.MultipartForm()
	_ = http.NewResponseController(c.Writer).SetReadDeadline(time.Time{})
	var tooLarge *http.MaxBytesError
	switch {
	case err == nil:
		return true
	case errors.As(err, &tooLarge):
		errorJSON(c, http.StatusRequestEntityTooLarge, fmt.Sprintf("一次上传合计不能超过 %d MB", rag.MaxZipBytes>>20))
	default:
		errorJSON(c, http.StatusBadRequest, "没有收到完整的文件（没有选文件、传得太慢或连接断开了），请重新上传")
	}
	return false
}

// tooLargeText 是请求体超过上限时的说明。
func tooLargeText(limit int64) string {
	return fmt.Sprintf("请求内容太大（这个接口最多 %d MB）", limit>>20)
}
