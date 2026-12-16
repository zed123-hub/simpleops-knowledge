package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// testLibraries 是测试用的“项目和库”：一个项目 demo，两个环境 dev、prod。
const testLibraries = `{
  "version": 1,
  "projects": [{"id": "demo", "name": "演示项目", "environments": [
    {"id": "dev", "name": "开发环境", "timezone": "Asia/Tokyo"},
    {"id": "prod", "name": "生产环境", "timezone": "Asia/Tokyo", "color": "red"}
  ]}]
}`

// call 不带令牌发请求，返回状态码和 JSON。
func call(t *testing.T, router http.Handler, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// httptestRequest 建一个带令牌的请求。
func httptestRequest(method, path, token string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

// newRecorder 是 httptest.NewRecorder 的简写。
func newRecorder() *httptest.ResponseRecorder { return httptest.NewRecorder() }
