package wailsapi

import (
	"PulseBrief/internal/workspace"
	"context"
	"errors"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// WorkspaceAPI 是暴露给 Wails 前端的工作空间接口。
type WorkspaceAPI struct {
	ctx     context.Context
	service *workspace.Service
}

// NewWorkspaceAPI 创建空的 Workspace API。
// 使用前需要调用 Init 完成初始化。
func NewWorkspaceAPI() *WorkspaceAPI {
	return &WorkspaceAPI{}
}

// Init 初始化 Workspace API。
func (a *WorkspaceAPI) Init(ctx context.Context, service *workspace.Service) {
	a.ctx = ctx
	a.service = service
}

// Create 创建工作空间。
func (a *WorkspaceAPI) Create(req workspace.WorkspaceCreateRequest) (*workspace.Workspace, error) {
	return executeRequest(a.ctx, "workspace.create", func(ctx context.Context) (*workspace.Workspace, error) {
		return a.service.Create(ctx, req)
	})
}

// Update 更新工作空间。
func (a *WorkspaceAPI) Update(req workspace.WorkspaceUpdateRequest) (*workspace.Workspace, error) {
	return executeRequest(a.ctx, "workspace.update", func(ctx context.Context) (*workspace.Workspace, error) {
		return a.service.Update(ctx, req)
	})
}

// Delete 删除工作空间。
func (a *WorkspaceAPI) Delete(id string) error {
	return executeRequestWithoutResult(a.ctx, "workspace.delete", func(ctx context.Context) error {
		return a.service.Delete(ctx, id)
	})
}

// GetByID 根据 ID 查询工作空间。
func (a *WorkspaceAPI) GetByID(id string) (*workspace.Workspace, error) {
	return executeRequest(a.ctx, "workspace.get_by_id", func(ctx context.Context) (*workspace.Workspace, error) {
		return a.service.FindByID(ctx, id)
	})
}

// List 查询全部工作空间。
//
// 适用于工作空间切换器等数据量较小的场景。
func (a *WorkspaceAPI) List() ([]*workspace.Workspace, error) {
	return executeRequest(a.ctx, "workspace.list", func(ctx context.Context) ([]*workspace.Workspace, error) {
		return a.service.List(ctx)
	})
}

// ListPage 分页查询工作空间。
//
// 适用于工作空间管理页面，支持分页、搜索、筛选。
func (a *WorkspaceAPI) ListPage(req workspace.WorkspaceListRequest) (*WorkspacePageResponse, error) {
	return executeRequest(a.ctx, "workspace.list_page", func(ctx context.Context) (*WorkspacePageResponse, error) {
		result, err := a.service.ListPage(ctx, req)
		if err != nil {
			return nil, err
		}

		return &WorkspacePageResponse{
			Items:       result.Items,
			Total:       result.Meta.Total,
			Page:        result.Meta.Page,
			PageSize:    result.Meta.PageSize,
			TotalPages:  result.Meta.TotalPages,
			HasPrevious: result.Meta.HasPrevious,
			HasNext:     result.Meta.HasNext,
		}, nil
	})
}

// Enable 启用工作空间。
func (a *WorkspaceAPI) Enable(id string) (*workspace.Workspace, error) {
	return executeRequest(a.ctx, "workspace.enable", func(ctx context.Context) (*workspace.Workspace, error) {
		return a.service.Enable(ctx, id)
	})
}

// Disable 禁用工作空间。
func (a *WorkspaceAPI) Disable(id string) (*workspace.Workspace, error) {
	return executeRequest(a.ctx, "workspace.disable", func(ctx context.Context) (*workspace.Workspace, error) {
		return a.service.Disable(ctx, id)
	})
}

// SelectWatchPath 打开系统原生对话框并返回用户选择的监听路径。
func (a *WorkspaceAPI) SelectWatchPath(pathType string) (string, error) {
	switch pathType {
	case "directory":
		return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
			Title: "选择监听文件夹",
		})
	case "file":
		return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
			Title: "选择监听文件",
		})
	default:
		return "", errors.New("不支持的监听路径类型")
	}
}
