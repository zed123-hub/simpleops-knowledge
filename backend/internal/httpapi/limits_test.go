package httpapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zed123-hub/simpleops-knowledge/internal/access"
	"github.com/zed123-hub/simpleops-knowledge/internal/dbsetup"
	"github.com/zed123-hub/simpleops-knowledge/internal/inventory"
	"github.com/zed123-hub/simpleops-knowledge/internal/jobs"
	"github.com/zed123-hub/simpleops-knowledge/internal/rag"
	"github.com/zed123-hub/simpleops-knowledge/internal/secretbox"
	"github.com/zed123-hub/simpleops-knowledge/internal/storage/storagetest"
)

var filler = bytes.Repeat([]byte("a"), 64<<10)

// countingBody 是一个要多大有多大的请求体，记下服务端读走了多少。不是 *bytes.Reader，httptest 不会填 Content-Length，
// 等于客户端没说有多大（分块传）。
type countingBody struct{ left, read int64 }

func (b *countingBody) Read(p []byte) (int, error) {
	if b.left <= 0 {
		return 0, io.EOF
	}
	n := int64(copy(p[:min(int64(len(p)), b.left)], filler))
	b.left, b.read = b.left-n, b.read+n
	return int(n), nil
}

// 不用登录就能调的接口，请求体再大也只读到上限：不然谁都能用几个大请求把内存吃满。
func TestAnonymousBodyIsLimited(t *testing.T) {
	routers := map[string]http.Handler{
		"正常使用":    NewKnowledgeRouter(&Handlers{}),
		"还没接数据库时": NewSetupRouter(&dbsetup.Service{}, nil, nil),
	}
	for name, router := range routers {
		const size = 20 << 20
		for _, declared := range []bool{true, false} {
			body := &countingBody{left: size}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", body)
			if declared {
				req.ContentLength = size
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "MB") {
				t.Errorf("%s：20MB 的登录请求应回 413 并说明上限（声明长度=%v），得到 %d %s", name, declared, rec.Code, rec.Body.String())
			}
			if body.read > 2<<20 {
				t.Errorf("%s：超过上限就不该再读（声明长度=%v），实际读了 %d 字节", name, declared, body.read)
			}
		}
	}
}

// 正文、登记、上传比普通接口放得宽：正文能存到 5MB，整个上传 200MB；超了各自回 413。
func TestKnowledgeBodyLimits(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir()) // 大的上传会先落成临时文件，跑完跟着目录一起删
	inv, err := inventory.Parse([]byte(testLibraries))
	if err != nil {
		t.Fatal(err)
	}
	db := storagetest.Gorm(t)
	svc := access.NewService(db, "install-secret")
	if _, err := svc.EnsureRoot(context.Background()); err != nil {
		t.Fatal(err)
	}
	sealer, err := secretbox.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	kb := rag.NewService(rag.Options{DB: db, Queue: jobs.NewPGQueue(db), Sealer: sealer})
	router := NewKnowledgeRouter(&Handlers{Inventory: inv, Access: svc, Knowledge: kb})
	_, out := call(t, router, http.MethodPost, "/api/v1/auth/login", `{"username":"SimpleOps","password":"SimpleOps"}`)
	root := out["token"].(string)

	// 5MB 的正文，全是引号和换行：转成 JSON 会变大一倍，也要能交到处理函数手里。
	// 故意不写标题：处理函数回“标题不能为空”就说明正文收到了，不用真的存一篇大文档（查敏感信息要好几秒）。
	text := strings.Repeat("\\\"\\n", rag.MaxContentBytes/2)
	create := func(path, content string) (int, map[string]any) {
		return callAs(t, router, root, http.MethodPost, path,
			`{"project_id":"demo","common":true,"content":"`+content+`"}`)
	}
	if code, out := create("/api/v1/knowledge/documents", text); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(out["error"]), "标题不能为空") {
		t.Fatalf("5MB 的正文应能交到处理函数：%d %v", code, out)
	}
	if code, _ := create("/api/v1/knowledge/documents", strings.Repeat("a", 20<<20)); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("20MB 的正文应 413：%d", code)
	}
	if code, _ := callAs(t, router, root, http.MethodPost, "/api/v1/knowledge/search", `{"query":"`+strings.Repeat("a", 2<<20)+`"}`); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("普通接口超过 1MB 应 413：%d", code)
	}

	// 上传：30MB 的文件照常收下（内容不是能解析的格式，只会被跳过）；合计超过上限的读到上限为止，回 413 说清楚。
	upload := func(size int64) (int, string) {
		var head bytes.Buffer
		w := multipart.NewWriter(&head)
		if err := errors.Join(w.WriteField("project_id", "demo"), w.WriteField("common", "true")); err != nil {
			t.Fatal(err)
		}
		if _, err := w.CreateFormFile("files", "大文件.bin"); err != nil {
			t.Fatal(err)
		}
		tail := "\r\n--" + w.Boundary() + "--\r\n"
		req := httptest.NewRequest(http.MethodPost, "/api/v1/knowledge/upload",
			io.MultiReader(&head, &countingBody{left: size}, strings.NewReader(tail)))
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+root)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	if code, body := upload(30 << 20); code != http.StatusOK || !strings.Contains(body, "大文件.bin") {
		t.Fatalf("30MB 的文件应能上传：%d %s", code, body)
	}
	if code, body := upload(rag.MaxZipBytes + 50<<20); code != http.StatusRequestEntityTooLarge || !strings.Contains(body, "200 MB") {
		t.Fatalf("超过一次上传的合计上限应 413 并说明：%d %s", code, body)
	}
}
