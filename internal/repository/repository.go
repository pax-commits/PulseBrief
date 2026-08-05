package repository

import "context"

// Repository 定义通用的数据持久化操作。
//
// T 表示实体类型，例如：
//
//	*workspace.Workspace
//
// ID 表示实体主键类型，例如：
//
//	string
//	int64
type Repository[T any, ID comparable] interface {
	// Create 保存一个新的实体。
	Create(ctx context.Context, obj T) error

	// Update 保存实体的最新状态。
	Update(ctx context.Context, obj T) error

	// Delete 根据 ID 删除实体。
	Delete(ctx context.Context, id ID) error

	// FindByID 根据 ID 查询实体。
	FindByID(ctx context.Context, id ID) (T, error)

	// List 查询全部实体。
	List(ctx context.Context) ([]T, error)
}
