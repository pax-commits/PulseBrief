package workspace

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"PulseBrief/util"
)

// Service 是工作空间应用服务。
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
	name := strings.TrimSpace(req.Name)

	if name == "" {
		return nil, errors.New("工作空间名称不能为空")
	}

	// 检查名称是否重复。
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

	// 生成 UUID。
	id, err := util.GenerateUUID()
	if err != nil {
		return nil, fmt.Errorf(
			"生成工作空间 ID 失败: %w",
			err,
		)
	}

	now := time.Now()

	entity := &Workspace{
		ID:          id,
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		Status:      StatusDisabled,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repository.Create(
		ctx,
		entity,
	); err != nil {
		return nil, fmt.Errorf(
			"保存工作空间失败: %w",
			err,
		)
	}

	return entity, nil
}
