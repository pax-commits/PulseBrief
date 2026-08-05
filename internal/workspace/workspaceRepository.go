package workspace

import "context"

type WorkspaceRepository struct {
}

func (w WorkspaceRepository) Create(ctx context.Context, obj *Workspace) error {
	//TODO implement me
	panic("implement me")
}

func (w WorkspaceRepository) Update(ctx context.Context, obj *Workspace) error {
	//TODO implement me
	panic("implement me")
}

func (w WorkspaceRepository) Delete(ctx context.Context, id string) error {
	//TODO implement me
	panic("implement me")
}

func (w WorkspaceRepository) FindByID(ctx context.Context, id string) (*Workspace, error) {
	//TODO implement me
	panic("implement me")
}

func (w WorkspaceRepository) List(ctx context.Context) ([]*Workspace, error) {
	//TODO implement me
	panic("implement me")
}

func (w WorkspaceRepository) ExistsByName(ctx context.Context, name string, excludeID string) (bool, error) {
	//TODO implement me
	panic("implement me")
}
