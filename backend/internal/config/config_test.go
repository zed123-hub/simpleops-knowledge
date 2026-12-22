package config

import (
	"os"
	"path/filepath"
	"testing"
)

// load 把一段 YAML 写进临时文件再读取。
func load(t *testing.T, text string) (*Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(path)
}

// dbSection 是最小的数据库设置。
const dbSection = "database:\n  url_ref: env:SIMPLEOPS_DATABASE_URL\n"

// 默认值：本机 18900、外部数据库、项目和库在 data 目录里。
func TestDefaults(t *testing.T) {
	cfg, err := load(t, "data_dir: data\n"+dbSection)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Listen != "127.0.0.1:18900" || cfg.Inventory.Path != "data/libraries.json" {
		t.Fatalf("默认值不对: %+v", cfg)
	}
}

// 从 Agent 的配置文件复制过来、多出 model、ssh 等字段时照样能用。
func TestIgnoresAgentFields(t *testing.T) {
	cfg, err := load(t, dbSection+"model:\n  provider: nonsense\nssh:\n  command_timeout_seconds: 0\nincidents:\n  max_iterations: 0\n")
	if err != nil {
		t.Fatalf("多出的 Agent 字段应忽略: %v", err)
	}
	if cfg.Database.URLRef != "env:SIMPLEOPS_DATABASE_URL" {
		t.Fatalf("数据库设置没读到: %+v", cfg.Database)
	}
}

func TestDatabaseDefaults(t *testing.T) {
	cfg, err := load(t, dbSection)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.Mode != DatabaseExternal || cfg.Database.MaxOpenConns != 10 || cfg.Database.MaxIdleConns != 2 {
		t.Fatalf("数据库默认值不对: %+v", cfg.Database)
	}
}

// TestShippedConfigsLoad 确认随代码发布的两份配置（开发示例、安装包模板）都能通过校验。
func TestShippedConfigsLoad(t *testing.T) {
	for _, path := range []string{"../../../configs/knowledge.example.yaml", "../../../configs/knowledge.default.yaml"} {
		cfg, err := Load(path)
		if err != nil {
			t.Errorf("%s 加载失败: %v", path, err)
			continue
		}
		if cfg.Database.URLRef == "" {
			t.Errorf("%s 没有 database.url_ref", path)
		}
	}
}

// 没有安装令牌只能监听本机；对外监听必须配令牌。
func TestCheckListenToken(t *testing.T) {
	cases := []struct {
		listen   string
		hasToken bool
		ok       bool
	}{
		{"127.0.0.1:18800", false, true},
		{"127.8.0.1:18800", false, true},
		{"[::1]:18800", false, true},
		{"localhost:18800", false, true},
		{"LocalHost:18800", false, true},
		{"0.0.0.0:18800", false, false},
		{":18800", false, false},
		{"[::]:18800", false, false},
		{"192.0.2.10:18800", false, false},
		{"myhost:18800", false, false},
		{"18800", false, false},
		{"0.0.0.0:18800", true, true},
		{":18800", true, true},
	}
	for _, c := range cases {
		err := CheckListenToken(c.listen, c.hasToken)
		if (err == nil) != c.ok {
			t.Errorf("listen=%q token=%v：期望通过=%v，得到 %v", c.listen, c.hasToken, c.ok, err)
		}
	}
}

// server.trusted_proxies 只收 IP 或网段。
func TestTrustedProxiesValidation(t *testing.T) {
	for _, p := range []string{"127.0.0.1", "10.0.0.0/24", "::1", "fd00::/8"} {
		if !validProxy(p) {
			t.Fatalf("%s 应该算合法", p)
		}
	}
	for _, p := range []string{"", "nginx", "10.0.0.0/33", "10.0.0.1:80"} {
		if validProxy(p) {
			t.Fatalf("%q 不应该算合法", p)
		}
	}
}

// server.tls：默认不开；证书和私钥要一起填，只填一项启动时就报错。
func TestTLSValidation(t *testing.T) {
	cfg, err := load(t, dbSection)
	if err != nil || cfg.Server.TLS.Enabled() {
		t.Fatalf("默认不开 HTTPS：%v", err)
	}
	for _, half := range []string{"cert_file: /etc/x.crt", "key_file: /etc/x.key"} {
		if _, err := load(t, dbSection+"server:\n  tls:\n    "+half+"\n"); err == nil {
			t.Errorf("只填 %s 应该报错", half)
		}
	}
	cfg, err = load(t, dbSection+"server:\n  tls:\n    cert_file: /etc/x.crt\n    key_file: /etc/x.key\n")
	if err != nil || !cfg.Server.TLS.Enabled() {
		t.Fatalf("两项都填应开 HTTPS：%v", err)
	}
}
