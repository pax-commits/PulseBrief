package workspace

import "context"

type Repository interface {
	Create(ctx context.Context, obj *Workspace) error

	Update(ctx context.Context, obj *Workspace) error

	Delete(ctx context.Context, id string) error

	FindByID(ctx context.Context, id string) (*Workspace, error)

	List(ctx context.Context) ([]*Workspace, error)

	ListPage(ctx context.Context, query WorkspaceListQuery) ([]WorkspaceListItem, int64, error)

	ExistsByName(ctx context.Context, name string, excludeID string) (bool, error)
}
