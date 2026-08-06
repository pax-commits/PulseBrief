package bootstrap

import (
	logger "PulseBrief/internal/common"
	"PulseBrief/internal/infrastructure/db"
	transport "PulseBrief/internal/transport/wailsapi"
	"PulseBrief/internal/workspace"
	"context"
	"database/sql"

	"go.uber.org/zap"
)

type App struct {
	ctx context.Context

	sqlDB    *sql.DB
	registry *transport.Registry
}

func NewApp() *App {
	err := logger.Init()
	logger.SetLevel(zap.DebugLevel)

	if err != nil {
		panic(err)
	}
	return &App{
		// Registry 必须在 Bindings 调用前创建。
		registry: transport.NewRegistry(),
	}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	sqlDB, err := db.InitDb(ctx, db.Config{
		Path:         ".\\data\\pulsebrief.db",
		MaxOpenConns: 1,
	})
	if err != nil {
		panic(err)
	}

	if err := db.InitSchema(ctx, sqlDB); err != nil {
		_ = sqlDB.Close()
		panic(err)
	}

	repository := db.NewWorkspaceRepository(sqlDB)
	service := workspace.NewService(repository)

	// Startup 只负责注入运行时依赖。
	a.registry.Init(ctx, service)

	a.sqlDB = sqlDB
}

func (a *App) Bindings() []any {
	if a.registry == nil {
		panic("bootstrap.App: registry 未初始化")
	}
	return a.registry.Bindings()
}

func (a *App) Shutdown(_ context.Context) {
	if a.sqlDB != nil {
		_ = a.sqlDB.Close()
	}
}
