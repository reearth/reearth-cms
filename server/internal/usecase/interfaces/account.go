package interfaces

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
)

type (
	SignupParam     = gateway.SignupParam
	SignupOIDCParam = gateway.SignupOIDCParam
)

type User interface {
	FindMe(context.Context) (*user.User, error)
	FetchByIDs(context.Context, user.IDList) (user.List, error)
	Signup(context.Context, SignupParam) (*user.User, error)
	SignupOIDC(context.Context, SignupOIDCParam) (*user.User, error)
}

type Workspace interface {
	// Fetch and FindByUser return only the workspaces the operator can read.
	Fetch(context.Context, workspace.IDList, *usecase.Operator) (workspace.List, error)
	FindByUser(context.Context, user.ID, *usecase.Operator) (workspace.List, error)
	// FindByIDOrAlias is not filtered: callers check access to what they load with it.
	FindByIDOrAlias(context.Context, workspace.IDOrAlias) (*workspace.Workspace, error)
	AddIntegrationMember(context.Context, workspace.ID, workspace.IntegrationID, workspace.Role, *usecase.Operator) (*workspace.Workspace, error)
	UpdateIntegrationMember(context.Context, workspace.ID, workspace.IntegrationID, workspace.Role, *usecase.Operator) (*workspace.Workspace, error)
	RemoveIntegrationMembers(context.Context, workspace.ID, workspace.IntegrationIDList, *usecase.Operator) (*workspace.Workspace, error)
}
