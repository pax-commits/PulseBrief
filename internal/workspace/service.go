package workspace

import (
	logger "PulseBrief/internal/common"
	"PulseBrief/internal/pagination"
	"PulseBrief/util"
	"context"
	"errors"
	"fmt"
	"strings"

	"go.uber.org/zap"
)

// Service 是工作空间业务服务。
//
// Service 负责：
//   - 参数校验
//   - 名称重复检查
//   - 创建领域实体
//   - 调用领域对象的方法修改数据
//   - 调用 Repository 持久化
type Service struct {
	repository Repository
}

// NewService 创建工作空间服务。
func NewService(repository Repository) *Service {
	if repository == nil {
		panic("workspace.NewService: repository 不能为空")
	}
	return &Service{
		repository: repository,
	}
}

// Create 创建工作空间。
func (s *Service) Create(ctx context.Context, req WorkspaceCreateRequest) (*Workspace, error) {
	log := logger.FromContext(ctx)
	name := strings.TrimSpace(req.Name)

	if name == "" {
		return nil, errors.New("工作空间名称不能为空")
	}

	exists, err := s.repository.ExistsByName(ctx, name, "")
	if err != nil {
		return nil, fmt.Errorf("检查工作空间名称失败: %w", err)
	}

	if exists {
		return nil, errors.New("工作空间名称已经存在")
	}

	id, err := util.GenerateUUID()
	if err != nil {
		return nil, fmt.Errorf("生成工作空间 ID 失败: %w", err)
	}

	entity, err := NewWorkspace(
		id,
		name,
		req.Description,
		req.WatchConfig,
		req.WorkSchedule,
		req.ReportConfig,
		req.AIConfig,
	)
	if err != nil {
		return nil, fmt.Errorf("创建工作空间对象失败: %w", err)
	}

	if err := s.repository.Create(ctx, entity); err != nil {
		return nil, fmt.Errorf("保存工作空间失败: %w", err)
	}

	log.Info(
		"workspace created",
		zap.String("workspace_id", entity.ID),
		zap.String("workspace_name", entity.Name),
	)

	return entity, nil
}

// Update 更新工作空间。
func (s *Service) Update(ctx context.Context, req WorkspaceUpdateRequest) (*Workspace, error) {
	log := logger.FromContext(ctx)

	id := strings.TrimSpace(req.ID)
	if id == "" {
		return nil, errors.New("工作空间 ID 不能为空")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("工作空间名称不能为空")
	}

	entity, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("查询工作空间失败: %w", err)
	}

	exists, err := s.repository.ExistsByName(ctx, name, id)
	if err != nil {
		return nil, fmt.Errorf("检查工作空间名称失败: %w", err)
	}

	if exists {
		return nil, errors.New("工作空间名称已经存在")
	}

	if err := entity.Rename(name); err != nil {
		return nil, fmt.Errorf("修改工作空间名称失败: %w", err)
	}

	entity.UpdateDescription(req.Description)

	if err := entity.UpdateWatchConfig(req.WatchConfig); err != nil {
		return nil, fmt.Errorf("修改文件监听配置失败: %w", err)
	}

	if err := entity.UpdateWorkSchedule(req.WorkSchedule); err != nil {
		return nil, fmt.Errorf("修改工作时间配置失败: %w", err)
	}

	if err := entity.UpdateReportConfig(req.ReportConfig); err != nil {
		return nil, fmt.Errorf("修改报告配置失败: %w", err)
	}

	if err := entity.UpdateAIConfig(req.AIConfig); err != nil {
		return nil, fmt.Errorf("修改 AI 配置失败: %w", err)
	}

	if err := entity.Validate(); err != nil {
		return nil, fmt.Errorf("工作空间数据校验失败: %w", err)
	}

	if err := s.repository.Update(ctx, entity); err != nil {
		return nil, fmt.Errorf("保存工作空间修改失败: %w", err)
	}

	log.Info(
		"workspace updated",
		zap.String("workspace_id", entity.ID),
		zap.String("workspace_name", entity.Name),
	)

	return entity, nil
}

// Delete 删除工作空间。
func (s *Service) Delete(ctx context.Context, id string) error {
	log := logger.FromContext(ctx)

	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("工作空间 ID 不能为空")
	}

	if err := s.repository.Delete(ctx, id); err != nil {
		return fmt.Errorf("删除工作空间失败: %w", err)
	}

	log.Info("workspace deleted", zap.String("workspace_id", id))

	return nil
}

// FindByID 根据 ID 查询工作空间。
func (s *Service) FindByID(ctx context.Context, id string) (*Workspace, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("工作空间 ID 不能为空")
	}

	entity, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("查询工作空间失败: %w", err)
	}

	logger.FromContext(ctx).Debug("workspace found", zap.String("workspace_id", id))

	return entity, nil
}

// List 查询全部工作空间。
func (s *Service) List(ctx context.Context) ([]*Workspace, error) {
	items, err := s.repository.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询工作空间列表失败: %w", err)
	}

	logger.FromContext(ctx).Debug("workspace list loaded", zap.Int("count", len(items)))

	return items, nil
}

func (s *Service) ListPage(ctx context.Context, req WorkspaceListRequest) (pagination.Result[WorkspaceListItem], error) {
	params, err := pagination.Normalize(req.Page, req.PageSize, pagination.DefaultConfig())
	if err != nil {
		return pagination.Result[WorkspaceListItem]{}, fmt.Errorf("分页参数错误: %w", err)
	}

	query := WorkspaceListQuery{
		Keyword: strings.TrimSpace(req.Keyword),
		Status:  strings.TrimSpace(req.Status),
		Limit:   params.Limit,
		Offset:  params.Offset,
	}

	items, total, err := s.repository.ListPage(ctx, query)
	if err != nil {
		return pagination.Result[WorkspaceListItem]{}, fmt.Errorf("分页查询工作空间失败: %w", err)
	}

	logger.FromContext(ctx).Debug(
		"workspace page loaded",
		zap.Int("count", len(items)),
		zap.Int64("total", total),
		zap.Int("page", params.Page),
		zap.Int("page_size", params.PageSize),
	)

	return pagination.NewResult(items, total, params), nil
}

// Enable 启用工作空间。
func (s *Service) Enable(ctx context.Context, id string) (*Workspace, error) {
	log := logger.FromContext(ctx)

	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("工作空间 ID 不能为空")
	}

	entity, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("查询工作空间失败: %w", err)
	}

	if entity.IsEnabled() {
		log.Debug("workspace already enabled", zap.String("workspace_id", id))
		return entity, nil
	}

	entity.Enable()

	if err := entity.Validate(); err != nil {
		return nil, fmt.Errorf("启用后的工作空间数据校验失败: %w", err)
	}

	if err := s.repository.Update(ctx, entity); err != nil {
		return nil, fmt.Errorf("保存工作空间启用状态失败: %w", err)
	}

	log.Info("workspace enabled", zap.String("workspace_id", id))

	return entity, nil
}

// Disable 禁用工作空间。
func (s *Service) Disable(ctx context.Context, id string) (*Workspace, error) {
	log := logger.FromContext(ctx)

	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("工作空间 ID 不能为空")
	}

	entity, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("查询工作空间失败: %w", err)
	}

	if !entity.IsEnabled() {
		log.Debug("workspace already disabled", zap.String("workspace_id", id))
		return entity, nil
	}

	entity.Disable()

	if err := entity.Validate(); err != nil {
		return nil, fmt.Errorf("禁用后的工作空间数据校验失败: %w", err)
	}

	if err := s.repository.Update(ctx, entity); err != nil {
		return nil, fmt.Errorf("保存工作空间禁用状态失败: %w", err)
	}

	log.Info("workspace disabled", zap.String("workspace_id", id))

	return entity, nil
}
