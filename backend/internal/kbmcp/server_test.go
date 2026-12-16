package kbmcp_test

// 这里测知识库平台对外的 MCP 接口（search + fetch）。SimpleOps Agent 和别的 Agent 都经它查知识库，
// 返回的格式是两边的约定：改了字段要同时改 contract/knowledge-api.json（httpapi/contract_test.go 核对）和 Agent 仓库里的同一份样例。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/zed123-hub/simpleops-knowledge/internal/inventory"
	"github.com/zed123-hub/simpleops-knowledge/internal/jobs"
	"github.com/zed123-hub/simpleops-knowledge/internal/kbmcp"
	"github.com/zed123-hub/simpleops-knowledge/internal/rag"
	"github.com/zed123-hub/simpleops-knowledge/internal/secretbox"
	"github.com/zed123-hub/simpleops-knowledge/internal/storage"
	"github.com/zed123-hub/simpleops-knowledge/internal/storage/storagetest"
)

const libraries = `{
  "version": 1,
  "projects": [{"id": "demo", "name": "演示项目", "environments": [
    {"id": "dev", "name": "开发环境", "timezone": "Asia/Tokyo"},
    {"id": "prod", "name": "生产环境", "timezone": "Asia/Tokyo"}
  ]}]}`

const token = "sok_test_token"

type platform struct {
	url  string
	docs map[string]uint // 标题 → 文档编号

	mu    sync.Mutex
	auths []string // 收到的 Authorization 头
}

// newPlatform 起一个只有 /mcp 的知识库平台：建好项目和几篇文档（含一篇草稿），检索索引也建好。
func newPlatform(t *testing.T) *platform {
	t.Helper()
	ctx := context.Background()
	db := storagetest.Gorm(t)
	sealer, err := secretbox.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	queue := jobs.NewPGQueue(db)
	kb := rag.NewService(rag.Options{DB: db, Queue: queue, Sealer: sealer,
		Features: storage.Features{IterativeScan: false, AvoidParallelBuild: true}})
	inv, err := inventory.Parse([]byte(libraries))
	if err != nil {
		t.Fatal(err)
	}

	p := &platform{docs: map[string]uint{}}
	for _, d := range []rag.DocumentInput{
		{Environment: "", Title: "通用排查手册", Content: "# nginx\n\nnginx upstream timeout 时先看后端的连接数和慢请求。\n"},
		{Environment: "dev", Title: "开发环境说明", Content: "# nginx\n\n开发环境的 nginx upstream 指向 app-dev，timeout 设为 30 秒。\n"},
		{Environment: "prod", Title: "生产环境说明", Content: "# nginx\n\n生产环境的 nginx upstream timeout 是 60 秒。\n"},
		{Environment: "dev", Title: "未审核的复盘", Content: "# nginx\n\nnginx upstream timeout 复盘草稿。\n", Draft: true},
	} {
		d.ProjectID, d.By = "demo", "admin"
		res, err := kb.CreateDocument(ctx, d)
		if err != nil {
			t.Fatalf("建文档《%s》失败：%v", d.Title, err)
		}
		p.docs[d.Title] = res.Document.ID
	}
	handlers := kb.JobHandlers()
	for i := 0; ; i++ {
		job, err := queue.Claim(ctx, []string{rag.JobIndexDocument, rag.JobBuildGeneration, rag.JobMaintain}, "test")
		if err != nil {
			t.Fatal(err)
		}
		if job == nil {
			break
		}
		if err := handlers[job.Kind](ctx, job); err != nil {
			t.Fatalf("任务 %s 失败：%v", job.Kind, err)
		}
		queue.Complete(ctx, job.ID)
		if i > 100 {
			t.Fatal("建索引的任务一直执行不完")
		}
	}

	// 真的知识库平台在 /mcp 前面校验接口令牌（httpapi）；这里只记下请求头，看 Agent 有没有带上。
	inner := kbmcp.Handler(kbmcp.Deps{Knowledge: kb, Inventory: inv, PublicURL: "https://kb.example.com", Version: "test"})
	mux := http.NewServeMux()
	mux.Handle("/mcp", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		p.auths = append(p.auths, r.Header.Get("Authorization"))
		p.mu.Unlock()
		switch r.Header.Get("Authorization") {
		case "Bearer " + token:
		case "Bearer " + otherProjectToken: // 只允许别的项目的令牌（httpapi 按令牌设置放进请求）
			r = r.WithContext(kbmcp.WithCaller(r.Context(), []string{"other"}))
		case "Bearer " + demoOnlyToken:
			r = r.WithContext(kbmcp.WithCaller(r.Context(), []string{"demo"}))
		default:
			http.Error(w, `{"error":"接口令牌不对"}`, http.StatusUnauthorized)
			return
		}
		inner.ServeHTTP(w, r)
	}))
	// Agent 接上时读平台信息（令牌能看到的项目和环境库），这里写死一份和上面 libraries 一样的
	mux.HandleFunc("/api/v1/info", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, `{"error":"接口令牌不对"}`, http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"product":"simpleops-knowledge","version":"test","principal":{"name":"simpleops-agent","role":"operator"},
			"projects":[{"id":"demo","name":"演示","environments":[{"id":"dev","name":"开发"},{"id":"prod","name":"生产"}]}]}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	p.url = srv.URL
	return p
}

// 限定了项目的令牌（测试里的假令牌）。
const (
	otherProjectToken = "sok_only-other-project"
	demoOnlyToken     = "sok_only-demo-project"
)

// session 用官方 MCP SDK 当“别的 Agent”连上去。
func (p *platform) session(t *testing.T) *mcp.ClientSession {
	return p.sessionWith(t, token)
}

func (p *platform) sessionWith(t *testing.T, tok string) *mcp.ClientSession {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "other-agent", Version: "v0"}, nil)
	httpClient := &http.Client{Transport: bearer{token: tok}}
	s, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: p.url + "/mcp", HTTPClient: httpClient}, nil)
	if err != nil {
		t.Fatalf("连不上 MCP：%v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

func call[T any](t *testing.T, s *mcp.ClientSession, tool string, args map[string]any) (T, *mcp.CallToolResult) {
	t.Helper()
	var out T
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatalf("调用 %s 出错：%v", tool, err)
	}
	if !res.IsError && res.StructuredContent != nil {
		raw, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("%s 的结果解析不了：%v", tool, err)
		}
	}
	return out, res
}

func titles(out kbmcp.SearchOutput) map[string]bool {
	m := map[string]bool{}
	for _, r := range out.Results {
		m[strings.TrimSuffix(r.Title, ".md")] = true // 页面上新建的文档显示名带 .md
	}
	return m
}

func TestOnlySearchAndFetchAndBothReadOnly(t *testing.T) {
	p := newPlatform(t)
	tools, err := p.session(t).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("工具 %s 没有标成只读", tool.Name)
		}
	}
	if strings.Join(names, ",") != "search,fetch" && strings.Join(names, ",") != "fetch,search" {
		t.Fatalf("对外只应有 search 和 fetch，实际 %v", names)
	}
}

func TestSearchScopesLibrariesAndHidesDrafts(t *testing.T) {
	p := newPlatform(t)
	s := p.session(t)

	out, res := call[kbmcp.SearchOutput](t, s, kbmcp.ToolSearch, map[string]any{"query": "nginx upstream timeout", "environment": "dev", "mode": "keyword"})
	if res.IsError {
		t.Fatalf("search 失败：%+v", res.Content)
	}
	got := titles(out)
	if !got["开发环境说明"] || !got["通用排查手册"] {
		t.Fatalf("dev 环境应查到本环境库和项目通用库，实际 %v", got)
	}
	if got["生产环境说明"] {
		t.Fatal("dev 环境查到了生产环境库的文档")
	}
	if got["未审核的复盘"] {
		t.Fatal("草稿不应被检索到")
	}
	for _, r := range out.Results {
		if r.ID != strconv.FormatUint(uint64(r.Metadata.DocumentID), 10) || r.Metadata.VersionNo != 1 || r.Metadata.Project != "demo" || r.Metadata.Library == "" {
			t.Errorf("结果的编号或扩展信息不对：%+v", r)
		}
		if !strings.HasPrefix(r.URL, "https://kb.example.com/#/knowledge/") || r.Text == "" {
			t.Errorf("结果缺原文地址或正文：%+v", r)
		}
		if r.Metadata.Content != "" {
			t.Error("正文只放在 text 里，metadata 不应重复一份")
		}
	}

	// 不填环境：只查项目通用库。
	out, _ = call[kbmcp.SearchOutput](t, s, kbmcp.ToolSearch, map[string]any{"query": "nginx upstream timeout", "mode": "keyword"})
	if got := titles(out); len(got) != 1 || !got["通用排查手册"] {
		t.Fatalf("不填环境时只应查通用库，实际 %v", got)
	}

	// 参数不对时是工具错误（IsError），不是协议错误。
	for _, args := range []map[string]any{
		{"query": "  "},
		{"query": "nginx", "project": "nope"},
		{"query": "nginx", "mode": "magic"},
	} {
		if _, res := call[kbmcp.SearchOutput](t, s, kbmcp.ToolSearch, args); !res.IsError {
			t.Errorf("参数 %v 应该报错", args)
		}
	}
}

func TestFetchReturnsPublishedDocumentOnly(t *testing.T) {
	p := newPlatform(t)
	s := p.session(t)

	id := strconv.FormatUint(uint64(p.docs["开发环境说明"]), 10)
	out, res := call[kbmcp.FetchOutput](t, s, kbmcp.ToolFetch, map[string]any{"id": id})
	if res.IsError {
		t.Fatalf("fetch 失败：%+v", res.Content)
	}
	if out.ID != id || out.Title == "" || !strings.Contains(out.Text, "timeout 设为 30 秒") {
		t.Fatalf("fetch 结果不对：%+v", out)
	}
	if out.Metadata.VersionNo != 1 || out.Metadata.Environment != "dev" || out.Metadata.Project != "demo" || out.Metadata.Library == "" {
		t.Fatalf("fetch 的扩展信息不对：%+v", out.Metadata)
	}

	draft := strconv.FormatUint(uint64(p.docs["未审核的复盘"]), 10)
	for _, bad := range []string{draft, "abc", "0", "999999"} {
		if _, res := call[kbmcp.FetchOutput](t, s, kbmcp.ToolFetch, map[string]any{"id": bad}); !res.IsError {
			t.Errorf("fetch %q 应该报错（草稿、不是数字、不存在都不给）", bad)
		}
	}
}

// 令牌限定了项目：别的项目查不到也取不到全文；只允许一个项目时不填 project 就查它。
func TestTokenLimitedToProjects(t *testing.T) {
	p := newPlatform(t)
	other := p.sessionWith(t, otherProjectToken)
	if _, res := call[kbmcp.SearchOutput](t, other, kbmcp.ToolSearch, map[string]any{"query": "nginx timeout", "project": "demo"}); !res.IsError {
		t.Fatal("只允许别的项目的令牌不应该能查 demo")
	}
	if _, res := call[kbmcp.SearchOutput](t, other, kbmcp.ToolSearch, map[string]any{"query": "nginx timeout"}); !res.IsError {
		t.Fatal("令牌能看到的项目一个都没有时应该报错")
	}
	id := strconv.FormatUint(uint64(p.docs["开发环境说明"]), 10)
	if _, res := call[kbmcp.FetchOutput](t, other, kbmcp.ToolFetch, map[string]any{"id": id}); !res.IsError {
		t.Fatal("只允许别的项目的令牌不应该能取 demo 的文档")
	}

	demo := p.sessionWith(t, demoOnlyToken)
	out, res := call[kbmcp.SearchOutput](t, demo, kbmcp.ToolSearch, map[string]any{"query": "nginx upstream timeout", "environment": "dev"})
	if res.IsError || !titles(out)["开发环境说明"] {
		t.Fatalf("只允许 demo 的令牌不填项目也该查 demo：%+v %+v", res.Content, titles(out))
	}
	if _, res := call[kbmcp.FetchOutput](t, demo, kbmcp.ToolFetch, map[string]any{"id": id}); res.IsError {
		t.Fatalf("只允许 demo 的令牌应该能取 demo 的文档：%+v", res.Content)
	}
}
