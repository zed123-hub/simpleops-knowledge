package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/zed123-hub/simpleops-knowledge/internal/usage"
)

// 本文件是“设定 › 用量”的接口：向量、重排、图片理解模型用了多少 token。

// getUsage 按模型汇总 token 用量。GET /api/v1/usage?from=…&to=…
// from、to 是 RFC 3339 时间（由页面按浏览器所在时区算好，例如“今天 0 点”），都可以不传，表示不限。
func (h *Handlers) getUsage(c *gin.Context) {
	if h.Usage == nil {
		errorJSON(c, http.StatusNotFound, "没有启用用量统计")
		return
	}
	from, ok := timeQuery(c, "from")
	if !ok {
		return
	}
	to, ok := timeQuery(c, "to")
	if !ok {
		return
	}
	summary, err := h.Usage.Summarize(c.Request.Context(), from, to)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, usage.ErrInvalidRange) {
			status = http.StatusBadRequest
		}
		errorJSON(c, status, err.Error())
		return
	}
	c.JSON(http.StatusOK, summary)
}

// getUsageTimeline 按模型、按小时 / 天 / 周 / 月统计 token 用量。
// GET /api/v1/usage/timeline?from=…&to=…&bucket=hour|day|week|month&tz=Asia/Tokyo
// tz 是浏览器所在的时区，决定“一天”从几点算起；不传按 UTC。按小时必须给 from，且最多 31 天。
func (h *Handlers) getUsageTimeline(c *gin.Context) {
	if h.Usage == nil {
		errorJSON(c, http.StatusNotFound, "没有启用用量统计")
		return
	}
	from, ok := timeQuery(c, "from")
	if !ok {
		return
	}
	to, ok := timeQuery(c, "to")
	if !ok {
		return
	}
	bucket := usage.Bucket(c.DefaultQuery("bucket", string(usage.BucketDay)))
	series, err := h.Usage.Timeline(c.Request.Context(), from, to, bucket, c.Query("tz"))
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, usage.ErrInvalidRange) || errors.Is(err, usage.ErrInvalidBucket) ||
			errors.Is(err, usage.ErrInvalidTimezone) || errors.Is(err, usage.ErrHourRangeTooLong) {
			status = http.StatusBadRequest
		}
		errorJSON(c, status, err.Error())
		return
	}
	c.JSON(http.StatusOK, series)
}

// timeQuery 读取一个可选的 RFC 3339 时间参数。
func timeQuery(c *gin.Context, name string) (*time.Time, bool) {
	raw := c.Query(name)
	if raw == "" {
		return nil, true
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		errorJSON(c, http.StatusBadRequest, name+" 必须是 RFC 3339 时间，例如 2026-12-08T00:00:00+09:00")
		return nil, false
	}
	return &t, true
}
