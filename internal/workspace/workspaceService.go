package workspace

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrWorkspaceNotFound 表示指定的工作空间不存在。
var ErrWorkspaceNotFound = errors.New("workspace not found")

// ErrWorkspaceNameConflict 表示工作空间名称已经被使用。
var ErrWorkspaceNameConflict = errors.New("workspace name already exists")

// IDGenerator 用于生成工作空间唯一 ID。
//
// Service 不关心具体使用 UUID、雪花算法还是其他 ID 生成方式。
type IDGenerator interface {
	NewID() string
}

// RuntimeManager 用于同步工作空间运行状态。
//
// 当工作空间配置发生变化、启用、禁用或删除时，
// Service 通过该接口通知文件监听器和调度器重新加载配置。
type RuntimeManager interface {
	// Reload 重新加载指定工作空间的运行配置。
	Reload(ctx context.Context, workspace *Workspace) error

	// Stop 停止指定工作空间的文件监听和定时任务。
	Stop(ctx context.Context, workspaceID string) error
}

// Service 负责工作空间相关的应用业务。
//
// 它主要完成以下工作：
//   - 接收应用层请求；
//   - 查询和修改 Workspace 领域对象；
//   - 调用 Repository 保存数据；
//   - 通知运行时组件重新加载配置。
type Service struct {
	repository     Repository
	idGenerator    IDGenerator
	runtimeManager RuntimeManager
	now            func() time.Time
}

// NewService 创建工作空间应用服务。
//
// repository 和 idGenerator 是必需依赖。
// runtimeManager 可以为 nil，表示当前环境不需要启动文件监听和调度任务。
func NewService(
	repository Repository,
	idGenerator IDGenerator,
	runtimeManager RuntimeManager,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New("workspace repository is nil")
	}

	if idGenerator == nil {
		return nil, errors.New("workspace id generator is nil")
	}

	return &Service{
		repository:     repository,
		idGenerator:    idGenerator,
		runtimeManager: runtimeManager,
		now:            time.Now,
	}, nil
}

// CreateWorkspaceCommand 表示创建工作空间需要的参数。
type CreateWorkspaceCommand struct {
	Name         string
	Description  string
	WatchConfig  WatchConfig
	WorkSchedule WorkSchedule
	ReportConfig ReportConfig
	AIConfig     AIConfigReference
}

// CreateWorkspace 创建一个新的工作空间。
//
// 处理流程：
//  1. 校验工作空间名称是否重复；
//  2. 生成工作空间 ID；
//  3. 创建并校验 Workspace 领域对象；
//  4. 保存到 Repository；
//  5. 如果工作空间处于启用状态，通知运行时加载配置。
func (s *Service) CreateWorkspace(
	ctx context.Context,
	command CreateWorkspaceCommand,
) (*Workspace, error) {
	name := strings.TrimSpace(command.Name)
	if name == "" {
		return nil, errors.New("workspace name is empty")
	}

	exists, err := s.repository.ExistsByName(ctx, name, "")
	if err != nil {
		return nil, fmt.Errorf("check workspace name: %w", err)
	}
	if exists {
		return nil, fmt.Errorf(
			"%w: %s",
			ErrWorkspaceNameConflict,
			name,
		)
	}

	now := s.now()

	workspace := &Workspace{
		ID:           s.idGenerator.NewID(),
		Name:         name,
		Description:  strings.TrimSpace(command.Description),
		Status:       StatusEnabled,
		WatchConfig:  command.WatchConfig,
		WorkSchedule: command.WorkSchedule,
		ReportConfig: command.ReportConfig,
		AIConfig:     command.AIConfig,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := workspace.Validate(); err != nil {
		return nil, fmt.Errorf("validate workspace: %w", err)
	}

	if err := s.repository.Create(ctx, workspace); err != nil {
		return nil, fmt.Errorf("create workspace: %w", err)
	}

	if err := s.reloadRuntime(ctx, workspace); err != nil {
		return nil, err
	}

	return workspace, nil
}

// GetWorkspace 根据 ID 查询工作空间。
//
// 如果工作空间不存在，返回 ErrWorkspaceNotFound。
func (s *Service) GetWorkspace(
	ctx context.Context,
	id string,
) (*Workspace, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("workspace id is empty")
	}

	workspace, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find workspace %q: %w", id, err)
	}
	if workspace == nil {
		return nil, fmt.Errorf(
			"%w: %s",
			ErrWorkspaceNotFound,
			id,
		)
	}

	return workspace, nil
}

// ListWorkspaces 查询全部工作空间。
//
// Service 目前只负责返回查询结果。
// 分页、状态筛选和名称搜索可以后续通过查询对象扩展。
func (s *Service) ListWorkspaces(
	ctx context.Context,
) ([]*Workspace, error) {
	workspaces, err := s.repository.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}

	if workspaces == nil {
		return []*Workspace{}, nil
	}

	return workspaces, nil
}

// RenameWorkspace 修改工作空间名称。
//
// 修改前会检查新名称是否与其他工作空间重名。
func (s *Service) RenameWorkspace(
	ctx context.Context,
	id string,
	newName string,
) error {
	workspace, err := s.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}

	newName = strings.TrimSpace(newName)
	if newName == "" {
		return errors.New("workspace name is empty")
	}

	exists, err := s.repository.ExistsByName(
		ctx,
		newName,
		workspace.ID,
	)
	if err != nil {
		return fmt.Errorf("check workspace name: %w", err)
	}
	if exists {
		return fmt.Errorf(
			"%w: %s",
			ErrWorkspaceNameConflict,
			newName,
		)
	}

	if err := workspace.Rename(newName); err != nil {
		return err
	}

	return s.saveAndReload(ctx, workspace)
}

// UpdateDescription 修改工作空间描述。
//
// 描述允许为空。修改成功后会保存工作空间，
// 但通常不需要重新启动文件监听任务。
func (s *Service) UpdateDescription(
	ctx context.Context,
	id string,
	description string,
) error {
	workspace, err := s.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}

	workspace.UpdateDescription(description)

	if err := s.repository.Update(ctx, workspace); err != nil {
		return fmt.Errorf(
			"update workspace description: %w",
			err,
		)
	}

	return nil
}

// UpdateWatchConfig 修改工作空间文件监听配置。
//
// 修改成功后会通知运行时重新创建文件扫描任务。
func (s *Service) UpdateWatchConfig(
	ctx context.Context,
	id string,
	config WatchConfig,
) error {
	workspace, err := s.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}

	if err := workspace.UpdateWatchConfig(config); err != nil {
		return err
	}

	return s.saveAndReload(ctx, workspace)
}

// UpdateWorkSchedule 修改工作空间的工作时间配置。
//
// 修改成功后会通知调度器重新计算扫描和报告任务时间。
func (s *Service) UpdateWorkSchedule(
	ctx context.Context,
	id string,
	schedule WorkSchedule,
) error {
	workspace, err := s.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}

	if err := workspace.UpdateWorkSchedule(schedule); err != nil {
		return err
	}

	return s.saveAndReload(ctx, workspace)
}

// UpdateReportConfig 修改日报和周报生成配置。
//
// 修改成功后会通知调度器重新计算日报和周报任务。
func (s *Service) UpdateReportConfig(
	ctx context.Context,
	id string,
	config ReportConfig,
) error {
	workspace, err := s.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}

	if err := workspace.UpdateReportConfig(config); err != nil {
		return err
	}

	return s.saveAndReload(ctx, workspace)
}

// UpdateAIConfig 修改工作空间使用的 AI 配置引用。
//
// 这里只修改 AI 配置 ID、模型和提示词模板等引用信息，
// 不应在 Workspace 中直接保存 API Key。
func (s *Service) UpdateAIConfig(
	ctx context.Context,
	id string,
	config AIConfigReference,
) error {
	workspace, err := s.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}

	if err := workspace.UpdateAIConfig(config); err != nil {
		return err
	}

	return s.saveAndReload(ctx, workspace)
}

// EnableWorkspace 启用工作空间。
//
// 启用后会启动或重新加载该工作空间对应的文件监听任务、
// 阶段总结任务、日报任务和周报任务。
func (s *Service) EnableWorkspace(
	ctx context.Context,
	id string,
) error {
	workspace, err := s.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}

	if workspace.IsEnabled() {
		return nil
	}

	workspace.Enable()

	return s.saveAndReload(ctx, workspace)
}

// DisableWorkspace 禁用工作空间。
//
// 禁用后会停止该工作空间对应的文件监听和报告调度任务，
// 但不会删除工作空间配置和历史报告。
func (s *Service) DisableWorkspace(
	ctx context.Context,
	id string,
) error {
	workspace, err := s.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}

	if !workspace.IsEnabled() {
		return nil
	}

	workspace.Disable()

	if err := s.repository.Update(ctx, workspace); err != nil {
		return fmt.Errorf("disable workspace: %w", err)
	}

	if s.runtimeManager != nil {
		if err := s.runtimeManager.Stop(ctx, workspace.ID); err != nil {
			return fmt.Errorf(
				"stop workspace runtime %q: %w",
				workspace.ID,
				err,
			)
		}
	}

	return nil
}

// DeleteWorkspace 删除工作空间。
//
// 删除之前会先停止对应的文件监听和定时任务。
// 是否同时删除阶段总结、日报和周报历史数据，
// 应由上层通过专门的删除策略决定。
func (s *Service) DeleteWorkspace(
	ctx context.Context,
	id string,
) error {
	workspace, err := s.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}

	if s.runtimeManager != nil {
		if err := s.runtimeManager.Stop(ctx, workspace.ID); err != nil {
			return fmt.Errorf(
				"stop workspace before deleting: %w",
				err,
			)
		}
	}

	if err := s.repository.Delete(ctx, workspace.ID); err != nil {
		return fmt.Errorf(
			"delete workspace %q: %w",
			workspace.ID,
			err,
		)
	}

	return nil
}

// saveAndReload 保存工作空间，并通知运行时重新加载配置。
//
// 该方法用于减少修改监听配置、工作时间、报告配置等操作中的
// 重复代码。
func (s *Service) saveAndReload(
	ctx context.Context,
	workspace *Workspace,
) error {
	if err := workspace.Validate(); err != nil {
		return fmt.Errorf("validate workspace: %w", err)
	}

	if err := s.repository.Update(ctx, workspace); err != nil {
		return fmt.Errorf(
			"update workspace %q: %w",
			workspace.ID,
			err,
		)
	}

	return s.reloadRuntime(ctx, workspace)
}

// reloadRuntime 根据工作空间状态同步运行时任务。
//
// 工作空间启用时执行 Reload；禁用时执行 Stop。
// 如果未配置 RuntimeManager，则只保存数据，不处理运行时任务。
func (s *Service) reloadRuntime(
	ctx context.Context,
	workspace *Workspace,
) error {
	if s.runtimeManager == nil {
		return nil
	}

	if workspace.IsEnabled() {
		if err := s.runtimeManager.Reload(ctx, workspace); err != nil {
			return fmt.Errorf(
				"reload workspace runtime %q: %w",
				workspace.ID,
				err,
			)
		}

		return nil
	}

	if err := s.runtimeManager.Stop(ctx, workspace.ID); err != nil {
		return fmt.Errorf(
			"stop workspace runtime %q: %w",
			workspace.ID,
			err,
		)
	}

	return nil
}
