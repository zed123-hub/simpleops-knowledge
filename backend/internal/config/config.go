// Package config 读取知识库平台自己的运行配置（/etc/simpleops-knowledge/config.yaml）。
//
// 这里只放“服务怎么跑”的设置：监听地址、安装令牌、数据库、数据目录。
// 项目和库放在 inventory 包管的 libraries.json 里；向量、重排、图片理解模型在网页“设定 › 模型”里配，都不在这里。
package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/zed123-hub/simpleops-knowledge/internal/secretref"
)

// Config 是整个配置文件的结构，和 configs/knowledge.default.yaml 一一对应。
// 配置文件里多写的字段（例如从 Agent 的配置复制过来的 model、ssh）不报错，直接忽略。
type Config struct {
	// DataDir 是程序自己的可写数据目录：网页上接的数据库地址（database.json）、模型设置的加密密钥、
	// Git 同步的工作目录都在这里。必须只有运行账号能读写。
	DataDir   string          `yaml:"data_dir"`
	Server    ServerConfig    `yaml:"server"`
	Database  DatabaseConfig  `yaml:"database"`
	Inventory InventoryConfig `yaml:"inventory"`
}

// ServerConfig 是 HTTP 服务的设置。
type ServerConfig struct {
	// Listen 是监听地址，例如 "0.0.0.0:18900"。
	Listen string `yaml:"listen"`
	// AccessTokenRef 是安装令牌的凭据引用：服务器上的脚本调用接口时带上
	// "Authorization: Bearer <令牌>"，身份是管理员。网页用账号密码登录，Agent 用网页上发的接口令牌（access 包）。
	// 留空表示不校验、网页也不用登录，只适合本机开发。
	AccessTokenRef string `yaml:"access_token_ref"`
	// WebDir 一般留空：网页已经编进程序里，后端顺便提供网页，部署时只需开一个端口。
	// 开发时填前端打包产物（frontend/dist）所在目录，目录存在就改用它，改了前端不用重新编译后端。
	WebDir string `yaml:"web_dir"`
	// TrustedProxies 是放在知识库平台前面的反向代理（nginx、负载均衡）的 IP 或网段，例如 ["127.0.0.1", "10.0.0.0/24"]。
	// 只有从这些地址来的请求，才认请求头里的 X-Forwarded-For / X-Real-IP 当作用户的真实地址；
	// 留空（默认）一律用 TCP 连接的地址——否则谁都能伪造这个头，绕过登录限速、让操作日志记错来源。
	TrustedProxies []string `yaml:"trusted_proxies"`
	// PublicURL 是用户浏览器打开网页的地址：MCP 检索结果里的原文地址、Agent 侧栏“知识库”跳过去的地址都用它，
	// 例如 https://kb.example.com。不填时结果里给相对地址。
	PublicURL string `yaml:"public_url"`
	// TLS 填了证书和私钥就直接用 HTTPS 提供网页和接口。别的机器要连（不是只监听本机）时最好走 HTTPS：
	// 要么填这里，要么放在做 HTTPS 的反向代理（Nginx、Caddy、负载均衡）后面。
	TLS TLSConfig `yaml:"tls"`
}

// TLSConfig 是 HTTPS 证书。两项都填才生效，只填一项启动时报错。
type TLSConfig struct {
	// CertFile 是证书文件（PEM，含中间证书），例如 /etc/simpleops-knowledge/tls/server.crt。
	CertFile string `yaml:"cert_file"`
	// KeyFile 是私钥文件（PEM），只有运行账号能读。
	KeyFile string `yaml:"key_file"`
}

// Enabled 表示配了证书，走 HTTPS。
func (t TLSConfig) Enabled() bool { return t.CertFile != "" && t.KeyFile != "" }

// DatabaseConfig 是数据库设置。数据库只支持 PostgreSQL（需要 pgvector 扩展），
// 设计见 docs/design/12-RAG知识库与数据库设计.md。
type DatabaseConfig struct {
	// Mode 只影响页面显示和备份信息，连接方式都一样。程序和数据库是分开的，新装都是 external；
	// builtin 是早期测试版（安装脚本在本机起数据库）留下的写法，还认，但不再用。
	Mode string `yaml:"mode"`
	// URLRef 是连接串的凭据引用（file: 或 env:），给自动部署（Docker、K8s、Ansible）用。
	// 不填、或者引用的文件 / 环境变量还不存在时，程序启动后由管理员在网页上填数据库地址
	// （存在 data_dir/database.json 里，加密），见 internal/dbsetup。
	// 连接串可以是 postgres://用户:密码@主机:端口/库名?sslmode=disable，
	// 也可以是 host=… port=… user=… password=… dbname=… 的写法。
	URLRef string `yaml:"url_ref"`
	// URL 直接写连接串，只适合本机开发（没有密码的本地库）。URLRef 填了以 URLRef 为准。
	URL string `yaml:"url"`
	// MaxOpenConns 是最多同时打开几个连接（内置数据库的 max_connections 是 30，留出余量）。
	MaxOpenConns int `yaml:"max_open_conns"`
	// MaxIdleConns 是空闲时保留几个连接。
	MaxIdleConns int `yaml:"max_idle_conns"`
	// BackupDir 是内置数据库每日备份的目录，“设定 › 数据库”从这里读备份情况。外部数据库不用填。
	BackupDir string `yaml:"backup_dir"`
}

// 数据库部署方式。
const (
	DatabaseBuiltin  = "builtin"
	DatabaseExternal = "external"
)

// InventoryConfig 指明“项目和库”文件（libraries.json）的位置。
type InventoryConfig struct {
	Path string `yaml:"path"`
}

// Load 读取并校验配置文件，没填的项用默认值补上。
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件 %s 失败: %w", path, err)
	}

	cfg := defaults()
	if err := yaml.Unmarshal(raw, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件 %s 失败: %w", path, err)
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("配置文件 %s 有误: %w", path, err)
	}
	return cfg, nil
}

// defaults 返回一份默认配置。配置文件里写了的值会覆盖这里的值。
func defaults() *Config {
	return &Config{
		DataDir:   "data",
		Server:    ServerConfig{Listen: "127.0.0.1:18900"},
		Database:  DatabaseConfig{Mode: DatabaseExternal, MaxOpenConns: 10, MaxIdleConns: 2},
		Inventory: InventoryConfig{Path: "data/libraries.json"},
	}
}

// validate 检查配置里明显的错误，尽早在启动时报出来。
func (c *Config) validate() error {
	if err := c.Database.normalize(); err != nil {
		return err
	}
	for _, p := range c.Server.TrustedProxies {
		if !validProxy(p) {
			return fmt.Errorf("server.trusted_proxies 里的 %q 不是 IP 也不是网段（例如 127.0.0.1、10.0.0.0/24）", p)
		}
	}

	if (c.Server.TLS.CertFile == "") != (c.Server.TLS.KeyFile == "") {
		return fmt.Errorf("server.tls 的 cert_file 和 key_file 要一起填（只填了一项）")
	}

	// 下面这些引用是可选的，填了才校验写法。
	optionalRefs := map[string]string{
		"server.access_token_ref": c.Server.AccessTokenRef,
		"database.url_ref":        c.Database.URLRef,
	}
	for field, ref := range optionalRefs {
		if ref == "" {
			continue
		}
		if err := secretref.Validate(ref); err != nil {
			return fmt.Errorf("%s: %w", field, err)
		}
	}

	if c.DataDir == "" {
		return fmt.Errorf("data_dir 不能为空")
	}
	return nil
}

// normalize 检查数据库设置，并补上默认值。
func (d *DatabaseConfig) normalize() error {
	// 地址可以不填：没填（或引用的文件还不存在）时程序以“接数据库”模式启动，管理员在网页上填。
	switch d.Mode {
	case "":
		d.Mode = DatabaseExternal
	case DatabaseBuiltin, DatabaseExternal:
	default:
		return fmt.Errorf("database.mode 只能是 builtin（内置）或 external（外部），当前是 %q", d.Mode)
	}
	if d.MaxOpenConns <= 0 {
		d.MaxOpenConns = 10
	}
	if d.MaxIdleConns < 0 || d.MaxIdleConns > d.MaxOpenConns {
		d.MaxIdleConns = 2
	}
	return nil
}

// ConnString 返回数据库连接串（url_ref 优先于 url）。连接串里有密码，不要打印到日志。
func (d DatabaseConfig) ConnString() (string, error) {
	if d.URLRef != "" {
		if !d.refPresent() {
			return "", ErrNoDatabase
		}
		url, err := secretref.Resolve(d.URLRef)
		if err != nil {
			return "", fmt.Errorf("读取数据库连接串（%s）失败: %w", d.URLRef, err)
		}
		return strings.TrimSpace(url), nil
	}
	if strings.TrimSpace(d.URL) == "" {
		return "", ErrNoDatabase
	}
	return d.URL, nil
}

// ErrNoDatabase 表示还没接数据库：配置里没写地址，或者引用的文件 / 环境变量还不存在。
// 这时程序以“接数据库”模式启动，由管理员在网页上填地址（见 internal/dbsetup）。
var ErrNoDatabase = errors.New("还没有接数据库")

// refPresent 说明 url_ref 指向的东西在不在：文件不存在、环境变量没设都算“还没接”，不算出错。
func (d DatabaseConfig) refPresent() bool {
	switch {
	case strings.HasPrefix(d.URLRef, "file:"):
		info, err := os.Stat(strings.TrimPrefix(d.URLRef, "file:"))
		return err == nil && info.Size() > 0
	case strings.HasPrefix(d.URLRef, "env:"):
		return os.Getenv(strings.TrimPrefix(d.URLRef, "env:")) != ""
	}
	return true
}

// validProxy 判断可信反向代理的写法：一个 IP 或一个网段。
func validProxy(p string) bool {
	p = strings.TrimSpace(p)
	if net.ParseIP(p) != nil {
		return true
	}
	_, _, err := net.ParseCIDR(p)
	return err == nil
}

// LoopbackListen 判断监听地址是不是只有本机能连（127.0.0.1、::1、localhost）。
// ":18800"、"0.0.0.0:18800" 这类监听所有网卡的、写主机名的、写不出主机部分的，都按“别的机器也能连”算。
func LoopbackListen(listen string) bool {
	host, _, err := net.SplitHostPort(listen)
	if err != nil || host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// CheckListenToken 是启动前的安全检查：没有安装令牌时网页不用登录、谁都是根账号，
// 这种模式只能监听本机地址；监听别的地址就必须配 server.access_token_ref，否则拒绝启动。
func CheckListenToken(listen string, hasToken bool) error {
	if hasToken || LoopbackListen(listen) {
		return nil
	}
	return fmt.Errorf("监听地址 %s 别的机器也能连，但没有配置安装令牌（server.access_token_ref）："+
		"这样网页不用登录、任何人都能当根账号使用。请配置安装令牌，或把 server.listen 改成 127.0.0.1:端口 只在本机开发", listen)
}
