package wailsapi

import (
	"PulseBrief/internal/workspace"
	"context"
)

// WorkspaceAPI 是暴露给 Wails 前端的工作空间接口。
type WorkspaceAPI struct {
	ctx     context.Context
	service *workspace.Service
}

// NewWorkspaceAPI 创建 Workspace API。
//
// 直接传入 Service，不需要 Init 方法。
func NewWorkspaceAPI() *WorkspaceAPI {
	return &WorkspaceAPI{}
}

func (a *WorkspaceAPI) Init(
	ctx context.Context,
	service *workspace.Service,
) {
	a.ctx = ctx
	a.service = service
}

// Create 创建工作空间。
func (a *WorkspaceAPI) Create(
	req workspace.WorkspaceCreateRequest,
) (*workspace.Workspace, error) {
	return a.service.Create(
		context.Background(),
		req,
	)
}

// Update 更新工作空间。
func (a *WorkspaceAPI) Update(
	req workspace.WorkspaceUpdateRequest,
) (*workspace.Workspace, error) {
	return a.service.Update(
		context.Background(),
		req,
	)
}

// Delete 删除工作空间。
func (a *WorkspaceAPI) Delete(
	id string,
) error {
	return a.service.Delete(
		context.Background(),
		id,
	)
}

// GetByID 根据 ID 查询工作空间。
func (a *WorkspaceAPI) GetByID(
	id string,
) (*workspace.Workspace, error) {
	return a.service.FindByID(
		context.Background(),
		id,
	)
}

// List 查询全部工作空间。
func (a *WorkspaceAPI) List() (
	[]*workspace.Workspace,
	error,
) {
	return a.service.List(
		context.Background(),
	)
}

// Enable 启用工作空间。
func (a *WorkspaceAPI) Enable(
	id string,
) (*workspace.Workspace, error) {
	return a.service.Enable(
		context.Background(),
		id,
	)
}

// Disable 禁用工作空间。
func (a *WorkspaceAPI) Disable(
	id string,
) (*workspace.Workspace, error) {
	return a.service.Disable(
		context.Background(),
		id,
	)
}
