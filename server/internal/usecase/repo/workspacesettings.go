package repo

import (
	"context"

	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/workspacesettings"
)

type WorkspaceSettings interface {
	Filtered(filter WorkspaceFilter) WorkspaceSettings
	FindByID(context.Context, id.WorkspaceID) (*workspacesettings.WorkspaceSettings, error)
	FindByIDs(context.Context, id.WorkspaceIDList) (workspacesettings.List, error)
	Save(context.Context, *workspacesettings.WorkspaceSettings) error
	Remove(context.Context, id.WorkspaceID) error
}
