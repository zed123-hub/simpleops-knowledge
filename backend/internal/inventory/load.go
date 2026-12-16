package inventory

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// Inventory 是加载并校验过的“项目和库”，提供按 ID 查找的方法。
//
// 可以被多个请求同时使用。网页上修改时（见 editor.go），会先校验一份全新的 File，
// 再整体换上去；正在处理的请求手里拿着的还是旧的那份，不会读到改了一半的数据。
type Inventory struct {
	file atomic.Pointer[File]
}

// current 返回当前生效的登记内容。调用方只读，不能修改。
func (inv *Inventory) current() *File { return inv.file.Load() }

func newInventory(file File) *Inventory {
	inv := &Inventory{}
	inv.file.Store(&file)
	return inv
}

// idPattern 是项目、环境 ID 的写法：小写字母、数字开头，后面可以有 - _ .，最长 63 个字符。
// 这样 ID 放进链接、日志里都不会出问题。
var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,62}$`)

// Load 读取登记文件，并做完整校验。校验不通过时一次性列出所有问题，方便一次改完。
func Load(path string) (*Inventory, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取项目和库的登记 %s 失败: %w", path, err)
	}
	return Parse(raw)
}

// Parse 从 JSON 内容解析登记。测试时可以直接传字符串。
//
// 启动时读文件不拒绝不认识的字段（从 Agent 的资源登记拷过来的文件也能用，多出来的字段忽略）；
// 网页上提交的完整 JSON 才严格检查（见 Editor.ReplaceAll），好发现拼写错误。
func Parse(raw []byte) (*Inventory, error) {
	var file File
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("项目和库的登记 JSON 格式错误: %w", err)
	}
	if problems := validate(file); len(problems) > 0 {
		return nil, fmt.Errorf("项目和库的登记校验失败:\n  - %s", strings.Join(problems, "\n  - "))
	}
	return newInventory(file), nil
}

// validate 检查整个登记文件，返回所有发现的问题。
func validate(file File) []string {
	var problems []string
	report := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	if file.Version != 1 {
		report("version 必须是 1，当前是 %d", file.Version)
	}
	if len(file.Projects) == 0 {
		report("至少需要登记一个项目")
	}

	projectIDs := map[string]bool{}
	for _, project := range file.Projects {
		if !idPattern.MatchString(project.ID) {
			report("项目 ID %q 写法不对（只能用小写字母、数字和 - _ .）", project.ID)
		}
		if projectIDs[project.ID] {
			report("项目 ID %q 重复", project.ID)
		}
		projectIDs[project.ID] = true

		envIDs := map[string]bool{}
		for _, env := range project.Environments {
			scope := Scope{ProjectID: project.ID, Environment: env.ID}
			if !idPattern.MatchString(env.ID) {
				report("%s: 环境 ID 写法不对", scope)
			}
			if envIDs[env.ID] {
				report("%s: 环境 ID 重复", scope)
			}
			envIDs[env.ID] = true
			if _, err := time.LoadLocation(env.Timezone); err != nil || env.Timezone == "" {
				report("%s: timezone %q 无效，请填写如 Asia/Tokyo、Asia/Shanghai", scope, env.Timezone)
			}
			if !ValidEnvColor(env.Color) {
				report("%s: color %q 不认识，只能填 red、orange、yellow、green、blue、gray（或不填）", scope, env.Color)
			}
		}
	}
	return problems
}

// EnvColors 是环境色点可以选的颜色。
var EnvColors = []string{"red", "orange", "yellow", "green", "blue", "gray"}

// ValidEnvColor：空（没选，按灰色）或 EnvColors 里的一种。
func ValidEnvColor(color string) bool {
	return color == "" || slices.Contains(EnvColors, color)
}
