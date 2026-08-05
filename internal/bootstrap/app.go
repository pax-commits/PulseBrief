package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	ws "PulseBrief/internal/workspace"
)

// App 是 Wails 应用入口。
//
// 它负责：
//  1. 保存 Wails 启动时提供的 context。
//  2. 接收前端调用。
//  3. 调用对应的业务 Service。
//  4. 在应用关闭时释放数据库等资源。
//
// App 不应该直接执行 SQL，也不应该直接编写工作空间业务规则。
type App struct {
	ctx context.Context

	db               *sql.DB
	workspaceService *ws.Service
}

// NewApp 创建应用实例。
//
// db 和 workspaceService 都由 bootstrap 或 main.go 提前创建，
// 然后通过构造函数注入。
func NewApp(db *sql.DB, workspaceService *ws.Service) *App {
	if db == nil {
		panic("bootstrap.NewApp: db 不能为空")
	}

	if workspaceService == nil {
		panic("bootstrap.NewApp: workspaceService 不能为空")
	}

	return &App{
		db:               db,
		workspaceService: workspaceService,
	}
}

// Startup 在 Wails 应用启动时调用。
//
// 保存 Wails 提供的 context，后续数据库操作、文件扫描等业务
// 都使用这个 context。
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// Shutdown 在 Wails 应用退出时调用。
//
// 主要负责关闭数据库连接、文件监听器、后台任务等资源。
func (a *App) Shutdown(_ context.Context) {
	if a.db != nil {
		_ = a.db.Close()
	}
}

// Greet 是 Wails 默认示例方法。
// 项目功能开发完成后可以删除。
func (a *App) Greet(name string) string {
	return fmt.Sprintf(
		"Hello %s, It's show time!",
		name,
	)
}

// CreateWorkspace 创建工作空间。
//
// 该方法会暴露给 Vue 前端调用。
//
// 调用流程：
//
//	Vue
//	  → App.CreateWorkspace
//	  → workspace.Service.Create
//	  → workspace.Repository.Create
//	  → SQLite
func (a *App) CreateWorkspace(
	req ws.WorkspaceCreateRequest,
) (*ws.WorkspaceResponse, error) {
	if a.ctx == nil {
		return nil, errors.New("应用尚未完成启动")
	}

	workspace, err := a.workspaceService.Create(a.ctx, req)
	if err != nil {
		return nil, fmt.Errorf("创建工作空间失败: %w", err)
	}

	return &ws.WorkspaceResponse{
		ID:          workspace.ID,
		Name:        workspace.Name,
		Description: workspace.Description,
		Status:      string(workspace.Status),
		CreatedAt:   workspace.CreatedAt,
		UpdatedAt:   workspace.UpdatedAt,
	}, nil
}
