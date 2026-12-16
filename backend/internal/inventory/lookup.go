package inventory

import (
	"fmt"
	"time"
)

// 本文件提供“按 ID 查找项目和环境”的方法。

// Scopes 列出所有“项目 + 环境”（每个是一个环境库），供页面选择。
func (inv *Inventory) Scopes() []ScopeSummary {
	var result []ScopeSummary
	for _, project := range inv.current().Projects {
		for _, env := range project.Environments {
			result = append(result, ScopeSummary{
				Scope:           Scope{ProjectID: project.ID, Environment: env.ID},
				ProjectName:     project.Name,
				EnvironmentName: env.Name,
				ProjectDesc:     project.Description,
				Description:     env.Description,
				Timezone:        env.Timezone,
				Color:           env.Color,
			})
		}
	}
	return result
}

// ScopeSummary 是给页面看的“项目 + 环境”简介。
type ScopeSummary struct {
	Scope
	ProjectName     string `json:"project_name"`
	EnvironmentName string `json:"environment_name"`
	ProjectDesc     string `json:"project_description,omitempty"`
	Description     string `json:"description,omitempty"` // 环境的说明
	Timezone        string `json:"timezone"`
	Color           string `json:"color,omitempty"` // 色点颜色，空表示没选（灰色）
}

// Environment 找到一个环境。找不到时返回错误。
func (inv *Inventory) Environment(scope Scope) (*Environment, error) {
	file := inv.current()
	for pi := range file.Projects {
		project := &file.Projects[pi]
		if project.ID != scope.ProjectID {
			continue
		}
		for ei := range project.Environments {
			if project.Environments[ei].ID == scope.Environment {
				return &project.Environments[ei], nil
			}
		}
	}
	return nil, fmt.Errorf("项目和库里没有环境 %s", scope)
}

// Project 按 ID 找项目。
func (inv *Inventory) Project(projectID string) (*Project, error) {
	file := inv.current()
	for i := range file.Projects {
		if file.Projects[i].ID == projectID {
			return &file.Projects[i], nil
		}
	}
	return nil, fmt.Errorf("项目和库里没有项目 %q", projectID)
}

// Projects 列出所有项目（没有环境的项目也有通用库）。返回的是副本。
func (inv *Inventory) Projects() []Project {
	file := inv.current()
	out := make([]Project, len(file.Projects))
	copy(out, file.Projects)
	return out
}

// Location 返回环境的时区。校验时已确认时区有效，这里出错只可能是找不到环境。
func (inv *Inventory) Location(scope Scope) (*time.Location, error) {
	env, err := inv.Environment(scope)
	if err != nil {
		return nil, err
	}
	return time.LoadLocation(env.Timezone)
}
