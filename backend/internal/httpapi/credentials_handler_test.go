package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/zed123-hub/simpleops-knowledge/internal/access"
	"github.com/zed123-hub/simpleops-knowledge/internal/credstore"
	"github.com/zed123-hub/simpleops-knowledge/internal/inventory"
	"github.com/zed123-hub/simpleops-knowledge/internal/secretref"
	"github.com/zed123-hub/simpleops-knowledge/internal/storage/storagetest"
)

// Git 来源的只读令牌：管理员能存、能列（只有名字和引用，没有内容）、能删；运维看不到。
func TestCredentialEndpoints(t *testing.T) {
	inv, err := inventory.Parse([]byte(testLibraries))
	if err != nil {
		t.Fatal(err)
	}
	svc := access.NewService(storagetest.Gorm(t), "install-secret")
	if _, err := svc.EnsureRoot(context.Background()); err != nil {
		t.Fatal(err)
	}
	store := credstore.New(t.TempDir())
	router := NewKnowledgeRouter(&Handlers{Inventory: inv, Access: svc, Credentials: store})
	_, out := call(t, router, http.MethodPost, "/api/v1/auth/login", `{"username":"SimpleOps","password":"SimpleOps"}`)
	root := out["token"].(string)

	code, out := callAs(t, router, root, http.MethodPut, "/api/v1/credentials/gitlab-read-token", `{"value":"glpat-secret-value\n"}`)
	if code != http.StatusOK || !strings.HasPrefix(out["ref"].(string), "file:") {
		t.Fatalf("保存凭据：%d %v", code, out)
	}
	ref := out["ref"].(string)
	if v, err := secretref.Resolve(ref); err != nil || v != "glpat-secret-value" {
		t.Fatalf("引用应该能读出内容（去掉首尾空白）：%q %v", v, err)
	}

	code, out = callAs(t, router, root, http.MethodGet, "/api/v1/credentials", "")
	list, _ := out["credentials"].([]any)
	if code != http.StatusOK || len(list) != 1 {
		t.Fatalf("列凭据：%d %v", code, out)
	}
	item := list[0].(map[string]any)
	if item["name"] != "gitlab-read-token" || item["ref"] != ref {
		t.Fatalf("列表里应该有名字和引用：%v", item)
	}
	if strings.Contains(callBody(t, router, root, "/api/v1/credentials"), "glpat-secret-value") {
		t.Fatal("列表里不能出现凭据内容")
	}

	if code, out := callAs(t, router, root, http.MethodPut, "/api/v1/credentials/.hidden", `{"value":"x"}`); code != http.StatusBadRequest {
		t.Fatalf("名字要字母或数字开头：%d %v", code, out)
	}

	// 运维账号碰不到凭据。
	if code, out := callAs(t, router, root, http.MethodPost, "/api/v1/users",
		`{"username":"wangwu","role":"operator","password":"Init-pass1"}`); code != http.StatusCreated {
		t.Fatalf("新建账号：%d %v", code, out)
	}
	_, out = call(t, router, http.MethodPost, "/api/v1/auth/login", `{"username":"wangwu","password":"Init-pass1"}`)
	op := out["token"].(string)
	callAs(t, router, op, http.MethodPut, "/api/v1/me/password", `{"old_password":"Init-pass1","new_password":"Wangwu-pass-2"}`)
	if code, _ := callAs(t, router, op, http.MethodGet, "/api/v1/credentials", ""); code != http.StatusForbidden {
		t.Fatalf("运维不能列凭据：%d", code)
	}

	if code, _ := callAs(t, router, root, http.MethodDelete, "/api/v1/credentials/gitlab-read-token", ""); code != http.StatusNoContent {
		t.Fatalf("删除凭据：%d", code)
	}
	if code, _ := callAs(t, router, root, http.MethodDelete, "/api/v1/credentials/gitlab-read-token", ""); code != http.StatusNotFound {
		t.Fatalf("删两次应该 404：%d", code)
	}
}

// callBody 带着令牌 GET，返回原始响应体。
func callBody(t *testing.T, router http.Handler, token, path string) string {
	t.Helper()
	req := httptestRequest(http.MethodGet, path, token)
	rec := newRecorder()
	router.ServeHTTP(rec, req)
	return rec.Body.String()
}
