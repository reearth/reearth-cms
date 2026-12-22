package gateway

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/i18n"
	"github.com/reearth/reearthx/rerror"
)

var ErrNotSupportedInMockMode error = rerror.NewE(i18n.T("not supported in mock mode"))

type Account interface {
	AccountUsers
	AccountWorkspaces
}

type AccountUsers interface {
	FindMe(ctx context.Context) (*user.User, error)
	FindUserByID(ctx context.Context, id user.ID) (*user.User, error)
	FindUserBySub(ctx context.Context, sub string) (*user.User, error)
	FindUsersByIDs(ctx context.Context, ids user.IDList) (user.List, error)
}

type AccountWorkspaces interface {
	FindWorkspacesByIDs(ctx context.Context, ids workspace.IDList) (workspace.List, error)
	FindWorkspaceByID(ctx context.Context, id workspace.ID) (*workspace.Workspace, error)
	FindWorkspaceByIDOrAlias(ctx context.Context, idOrAlias workspace.IDOrAlias) (*workspace.Workspace, error)
	FindWorkspacesByUser(ctx context.Context, uid user.ID) (workspace.List, error)
	FindWorkspacesByIntegration(ctx context.Context, iid workspace.IntegrationID) (workspace.List, error)

	AddIntegrationMember(ctx context.Context, id workspace.ID, iid workspace.IntegrationID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error)
	UpdateIntegrationMember(ctx context.Context, id workspace.ID, iid workspace.IntegrationID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error)
	RemoveIntegrationMembers(ctx context.Context, id workspace.ID, iids workspace.IntegrationIDList, op *usecase.Operator) (*workspace.Workspace, error)

	RemoveIntegrationsFromAllWorkspaces(ctx context.Context, iids workspace.IntegrationIDList) error
}
