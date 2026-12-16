package inventory

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// validJSON 是一份合法的“项目和库”：两个项目，第一个有两个环境。
// dev 环境带着早期版本写进来的 hosts、middlewares 空列表（旧文件要能读）。
const validJSON = `{
  "version": 1,
  "projects": [
    {"id": "demo", "name": "演示项目", "environments": [
      {"id": "dev", "name": "开发环境", "timezone": "Asia/Tokyo", "color": "green", "hosts": [], "middlewares": []},
      {"id": "prod", "name": "生产环境", "timezone": "Asia/Tokyo", "color": "red"}
    ]},
    {"id": "shop", "name": "网店", "environments": []}
  ]
}`

// newTestEditor 把 validJSON 写进临时目录，返回编辑器、登记、文件路径和“换上新内容”的次数。
func newTestEditor(t *testing.T) (*Editor, *Inventory, string, *int) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "libraries.json")
	if err := os.WriteFile(path, []byte(validJSON), 0o640); err != nil {
		t.Fatal(err)
	}
	inv, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	changes := 0
	return NewEditor(inv, path, func() { changes++ }), inv, path, &changes
}

func TestParseAndLookup(t *testing.T) {
	inv, err := Parse([]byte(validJSON))
	if err != nil {
		t.Fatal(err)
	}
	if got := len(inv.Projects()); got != 2 {
		t.Fatalf("应有 2 个项目，实际 %d", got)
	}
	if got := len(inv.Scopes()); got != 2 {
		t.Fatalf("应有 2 个环境库，实际 %d", got)
	}
	env, err := inv.Environment(Scope{ProjectID: "demo", Environment: "prod"})
	if err != nil || env.Color != "red" {
		t.Fatalf("找环境: %+v %v", env, err)
	}
	if loc, err := inv.Location(Scope{ProjectID: "demo", Environment: "dev"}); err != nil || loc.String() != "Asia/Tokyo" {
		t.Fatalf("时区: %v %v", loc, err)
	}
	if _, err := inv.Environment(Scope{ProjectID: "shop", Environment: "dev"}); err == nil {
		t.Fatal("别的项目下的同名环境不应该找到")
	}
	if _, err := inv.Project("nope"); err == nil {
		t.Fatal("没有的项目应该报错")
	}
}

// 从 Agent 的资源登记拷过来的文件（带主机、告警来源等）也能读，多出来的字段忽略。
func TestParseIgnoresAgentFields(t *testing.T) {
	raw := `{"version": 1, "projects": [{"id": "demo", "name": "演示", "environments": [
	  {"id": "dev", "name": "开发", "timezone": "UTC", "answer_language": "en", "isolated": true,
	   "hosts": [{"id": "vm-01"}], "alert_sources": [{"id": "am"}]}]}]}`
	if _, err := Parse([]byte(raw)); err != nil {
		t.Fatalf("应能读: %v", err)
	}
}

func TestParseRejectsBadContent(t *testing.T) {
	cases := map[string]string{
		"没有项目":     `{"version": 1, "projects": []}`,
		"版本不对":     `{"version": 2, "projects": [{"id": "demo", "name": "演示", "environments": []}]}`,
		"项目 ID 大写": `{"version": 1, "projects": [{"id": "Demo", "name": "演示", "environments": []}]}`,
		"环境 ID 重复": `{"version": 1, "projects": [{"id": "demo", "name": "演示", "environments": [
		  {"id": "dev", "name": "a", "timezone": "UTC"}, {"id": "dev", "name": "b", "timezone": "UTC"}]}]}`,
		"时区不对": `{"version": 1, "projects": [{"id": "demo", "name": "演示", "environments": [
		  {"id": "dev", "name": "a", "timezone": "Tokyo"}]}]}`,
		"颜色不认识": `{"version": 1, "projects": [{"id": "demo", "name": "演示", "environments": [
		  {"id": "dev", "name": "a", "timezone": "UTC", "color": "pink"}]}]}`,
	}
	for name, raw := range cases {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("%s：应该报错", name)
		}
	}
}

// 增、改、删项目和环境：每次都写文件、立即生效；旧格式的 hosts、middlewares 不再写出。
func TestEditorProjectsAndEnvironments(t *testing.T) {
	editor, inv, path, changes := newTestEditor(t)

	add := Change{Op: OpAdd, Kind: KindEnvironment, ProjectID: "demo",
		Item: []byte(`{"id": "test", "name": "测试环境", "timezone": "UTC", "hosts": [], "middlewares": []}`)}
	if err := editor.Apply(add); err != nil {
		t.Fatalf("加环境: %v", err)
	}
	if _, err := inv.Environment(Scope{ProjectID: "demo", Environment: "test"}); err != nil {
		t.Fatalf("加完应立即生效: %v", err)
	}
	if err := editor.Apply(add); err == nil {
		t.Fatal("同 ID 的环境不能再加")
	}

	update := Change{Op: OpUpdate, Kind: KindProject, ID: "shop",
		Item: []byte(`{"id": "shop", "name": "网店（新）", "description": "对外的网店", "environments": []}`)}
	if err := editor.Apply(update); err != nil {
		t.Fatalf("改项目: %v", err)
	}
	if p, _ := inv.Project("shop"); p.Name != "网店（新）" || p.Description != "对外的网店" {
		t.Fatalf("改项目没生效: %+v", p)
	}
	rename := Change{Op: OpUpdate, Kind: KindProject, ID: "shop",
		Item: []byte(`{"id": "shop2", "name": "网店", "environments": []}`)}
	if err := editor.Apply(rename); err == nil {
		t.Fatal("不能改项目 ID")
	}

	if err := editor.Apply(Change{Op: OpDelete, Kind: KindEnvironment, ProjectID: "demo", ID: "test"}); err != nil {
		t.Fatalf("删环境: %v", err)
	}
	if err := editor.Apply(Change{Op: OpDelete, Kind: KindProject, ID: "shop"}); err != nil {
		t.Fatalf("删项目: %v", err)
	}
	if *changes != 4 {
		t.Fatalf("应换上 4 次新内容，实际 %d", *changes)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "hosts") || strings.Contains(string(raw), "网店") {
		t.Fatalf("保存的文件不对:\n%s", raw)
	}
	if entries, _ := os.ReadDir(filepath.Join(filepath.Dir(path), "inventory-backups")); len(entries) == 0 {
		t.Fatal("改之前应该备份旧文件")
	}
}

func TestEditorRejectsBadChanges(t *testing.T) {
	editor, _, _, changes := newTestEditor(t)
	bad := []Change{
		{Op: "move", Kind: KindProject, ID: "demo"},
		{Op: OpAdd, Kind: "host", ProjectID: "demo", Item: []byte(`{"id": "vm-01"}`)},
		{Op: OpAdd, Kind: KindEnvironment, ProjectID: "nope", Item: []byte(`{"id": "dev", "name": "开发", "timezone": "UTC"}`)},
		{Op: OpAdd, Kind: KindEnvironment, ProjectID: "demo", Item: []byte(`{"id": "x", "name": "x", "timezone": "UTC", "password": "p"}`)},
		{Op: OpDelete, Kind: KindProject, ID: "nope"},
	}
	for _, c := range bad {
		var validation *ValidationError
		if err := editor.Apply(c); !errors.As(err, &validation) {
			t.Errorf("%+v 应被拒绝并说明原因，实际 %v", c, err)
		}
	}
	if *changes != 0 {
		t.Fatal("被拒绝的修改不应生效")
	}
}

func TestEditorReplaceAll(t *testing.T) {
	editor, inv, _, _ := newTestEditor(t)
	if err := editor.ReplaceAll([]byte(`{"version": 1, "projects": []}`)); err == nil {
		t.Fatal("没有项目的登记应被拒绝")
	}
	if err := editor.ReplaceAll([]byte(`{"version": 1, "projets": []}`)); err == nil {
		t.Fatal("网页上提交的 JSON 拼错字段应被拒绝")
	}
	doc, err := editor.Document()
	if err != nil {
		t.Fatal(err)
	}
	renamed := strings.Replace(string(doc), "演示项目", "演示项目（新）", 1)
	if err := editor.ReplaceAll([]byte(renamed)); err != nil {
		t.Fatalf("替换完整登记失败: %v", err)
	}
	if project, _ := inv.Project("demo"); project.Name != "演示项目（新）" {
		t.Fatalf("替换后应立即生效，项目名是 %q", project.Name)
	}
}
