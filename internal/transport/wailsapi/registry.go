package wailsapi

import (
	"PulseBrief/internal/workspace"
	"context"
)

type Registry struct {
	workspaceAPI *WorkspaceAPI
}

func NewRegistry() *Registry {
	return &Registry{
		workspaceAPI: NewWorkspaceAPI(),
	}
}

// Init 初始化所有 API 的依赖。
func (r *Registry) Init(ctx context.Context, workspaceService *workspace.Service) {
	r.workspaceAPI.Init(
		ctx,
		workspaceService,
	)
}

// Bindings 返回所有需要暴露给 Wails 的 API。
func (r *Registry) Bindings() []any {
	return []any{
		r.workspaceAPI,
	}
}
