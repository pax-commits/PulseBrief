package workspace

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"PulseBrief/util"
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
func (s *Service) Create(
	ctx context.Context,
	req WorkspaceCreateRequest,
) (*Workspace, error) {
	name := strings.TrimSpace(req.Name)

	if name == "" {
		return nil, errors.New("工作空间名称不能为空")
	}

	exists, err := s.repository.ExistsByName(
		ctx,
		name,
		"",
	)
	if err != nil {
		return nil, fmt.Errorf(
			"检查工作空间名称失败: %w",
			err,
		)
	}

	if exists {
		return nil, errors.New("工作空间名称已经存在")
	}

	id, err := util.GenerateUUID()
	if err != nil {
		return nil, fmt.Errorf(
			"生成工作空间 ID 失败: %w",
			err,
		)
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
		return nil, fmt.Errorf(
			"创建工作空间对象失败: %w",
			err,
		)
	}

	if err := s.repository.Create(ctx, entity); err != nil {
		return nil, fmt.Errorf(
			"保存工作空间失败: %w",
			err,
		)
	}

	return entity, nil
}

// Update 更新工作空间。
func (s *Service) Update(
	ctx context.Context,
	req WorkspaceUpdateRequest,
) (*Workspace, error) {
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
		return nil, fmt.Errorf(
			"查询工作空间失败: %w",
			err,
		)
	}

	// 排除当前 Workspace，检查其他 Workspace 是否使用了相同名称。
	exists, err := s.repository.ExistsByName(
		ctx,
		name,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"检查工作空间名称失败: %w",
			err,
		)
	}

	if exists {
		return nil, errors.New("工作空间名称已经存在")
	}

	if err := entity.Rename(name); err != nil {
		return nil, fmt.Errorf(
			"修改工作空间名称失败: %w",
			err,
		)
	}

	entity.UpdateDescription(req.Description)

	if err := entity.UpdateWatchConfig(req.WatchConfig); err != nil {
		return nil, fmt.Errorf(
			"修改文件监听配置失败: %w",
			err,
		)
	}

	if err := entity.UpdateWorkSchedule(req.WorkSchedule); err != nil {
		return nil, fmt.Errorf(
			"修改工作时间配置失败: %w",
			err,
		)
	}

	if err := entity.UpdateReportConfig(req.ReportConfig); err != nil {
		return nil, fmt.Errorf(
			"修改报告配置失败: %w",
			err,
		)
	}

	if err := entity.UpdateAIConfig(req.AIConfig); err != nil {
		return nil, fmt.Errorf(
			"修改 AI 配置失败: %w",
			err,
		)
	}

	if err := entity.Validate(); err != nil {
		return nil, fmt.Errorf(
			"工作空间数据校验失败: %w",
			err,
		)
	}

	if err := s.repository.Update(ctx, entity); err != nil {
		return nil, fmt.Errorf(
			"保存工作空间修改失败: %w",
			err,
		)
	}

	return entity, nil
}

// Delete 删除工作空间。
func (s *Service) Delete(
	ctx context.Context,
	id string,
) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("工作空间 ID 不能为空")
	}

	if err := s.repository.Delete(ctx, id); err != nil {
		return fmt.Errorf(
			"删除工作空间失败: %w",
			err,
		)
	}

	return nil
}

// FindByID 根据 ID 查询工作空间。
func (s *Service) FindByID(
	ctx context.Context,
	id string,
) (*Workspace, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("工作空间 ID 不能为空")
	}

	entity, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf(
			"查询工作空间失败: %w",
			err,
		)
	}

	return entity, nil
}

// List 查询全部工作空间。
func (s *Service) List(
	ctx context.Context,
) ([]*Workspace, error) {
	items, err := s.repository.List(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"查询工作空间列表失败: %w",
			err,
		)
	}

	return items, nil
}

// Enable 启用工作空间。
func (s *Service) Enable(
	ctx context.Context,
	id string,
) (*Workspace, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("工作空间 ID 不能为空")
	}

	entity, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf(
			"查询工作空间失败: %w",
			err,
		)
	}

	// 已启用则直接返回，不重复更新数据库。
	if entity.IsEnabled() {
		return entity, nil
	}

	entity.Enable()

	if err := entity.Validate(); err != nil {
		return nil, fmt.Errorf(
			"启用后的工作空间数据校验失败: %w",
			err,
		)
	}

	if err := s.repository.Update(ctx, entity); err != nil {
		return nil, fmt.Errorf(
			"保存工作空间启用状态失败: %w",
			err,
		)
	}

	return entity, nil
}

// Disable 禁用工作空间。
func (s *Service) Disable(
	ctx context.Context,
	id string,
) (*Workspace, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("工作空间 ID 不能为空")
	}

	entity, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf(
			"查询工作空间失败: %w",
			err,
		)
	}

	// 已禁用则直接返回，不重复更新数据库。
	if !entity.IsEnabled() {
		return entity, nil
	}

	entity.Disable()

	if err := entity.Validate(); err != nil {
		return nil, fmt.Errorf(
			"禁用后的工作空间数据校验失败: %w",
			err,
		)
	}

	if err := s.repository.Update(ctx, entity); err != nil {
		return nil, fmt.Errorf(
			"保存工作空间禁用状态失败: %w",
			err,
		)
	}

	return entity, nil
}
