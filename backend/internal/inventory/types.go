// Package inventory 是知识库平台的“项目和库”登记（数据目录下的 libraries.json）。
//
// 每个项目一个通用库，每个环境一个环境库：
//
//	项目（project）       → 项目通用库：所有环境都能查的资料
//	└── 环境（environment） → 环境库：只属于这个环境的资料（例如 prod 的参数表）
//
// 文件格式和 SimpleOps Agent 的资源登记相同，但只用到项目和环境两层（主机、中间件等是 Agent 的事，这里不登记）。
// 项目、环境的 ID 和 Agent 那边一样时，Agent 在那个环境里自动查对应的库，不用另外设置。
package inventory

import (
	"encoding/json"
	"fmt"
)

// File 是整个登记文件。
type File struct {
	// Version 是登记格式的版本号，目前固定为 1。以后格式变化时用来做兼容。
	Version  int       `json:"version"`
	Projects []Project `json:"projects"`
}

// Project 是一个项目（一套业务系统），有一个通用库。
type Project struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Description  string        `json:"description,omitempty"`
	Environments []Environment `json:"environments"`
}

// Environment 是项目下的一个环境，有一个环境库。
type Environment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Description 是这个环境的说明（给人看）。
	Description string `json:"description,omitempty"`
	// Timezone 是这个环境的时区（IANA 名称，例如 "Asia/Tokyo"），定时同步按它算时间。
	Timezone string `json:"timezone"`
	// Color 是页面上环境名前面色点的颜色：red、orange、yellow、green、blue、gray，不填按灰色。
	// 只是提示，不影响权限；上传框只有红色环境才醒目标红。
	Color string `json:"color,omitempty"`
	// Hosts、Middlewares 是早期版本写进来的空列表（那时和 Agent 的资源登记共用一种写法），知识库平台不用。
	// 留着只为了读得了旧文件；里面有内容也不看，保存时不再写出。
	Hosts       []json.RawMessage `json:"hosts,omitempty"`
	Middlewares []json.RawMessage `json:"middlewares,omitempty"`
}

// Scope 是“项目 + 环境”，指一个环境库。
type Scope struct {
	ProjectID   string `json:"project_id"`
	Environment string `json:"environment"`
}

// String 返回 "项目/环境"，例如 "demo/dev"。
func (s Scope) String() string {
	return fmt.Sprintf("%s/%s", s.ProjectID, s.Environment)
}
