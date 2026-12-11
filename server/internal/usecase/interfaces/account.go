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
	UpdateMeParam   = gateway.UpdateMeParam
)

type User interface {
	FindMe(context.Context) (*user.User, error)
	FetchByIDs(context.Context, user.IDList) (user.List, error)
	Search(context.Context, string) (user.List, error)
	Signup(context.Context, SignupParam) (*user.User, error)
	SignupOIDC(context.Context, SignupOIDCParam) (*user.User, error)
	UpdateMe(context.Context, UpdateMeParam, *usecase.Operator) (*user.User, error)
	RemoveMyAuth(context.Context, string, *usecase.Operator) (*user.User, error)
	DeleteMe(context.Context, user.ID, *usecase.Operator) error
}

type Workspace interface {
	// Fetch and FindByUser return only the workspaces the operator can read.
	Fetch(context.Context, workspace.IDList, *usecase.Operator) (workspace.List, error)
	FindByUser(context.Context, user.ID, *usecase.Operator) (workspace.List, error)
	// FindByIDOrAlias is not filtered: callers check access to what they load with it.
	FindByIDOrAlias(context.Context, workspace.IDOrAlias) (*workspace.Workspace, error)
	Create(context.Context, string, *usecase.Operator) (*workspace.Workspace, error)
	Update(context.Context, workspace.ID, string, *usecase.Operator) (*workspace.Workspace, error)
	Remove(context.Context, workspace.ID, *usecase.Operator) error
	AddUserMembers(context.Context, workspace.ID, map[user.ID]workspace.Role, *usecase.Operator) (*workspace.Workspace, error)
	UpdateUserMember(context.Context, workspace.ID, user.ID, workspace.Role, *usecase.Operator) (*workspace.Workspace, error)
	RemoveUserMembers(context.Context, workspace.ID, user.IDList, *usecase.Operator) (*workspace.Workspace, error)
	AddIntegrationMember(context.Context, workspace.ID, workspace.IntegrationID, workspace.Role, *usecase.Operator) (*workspace.Workspace, error)
	UpdateIntegrationMember(context.Context, workspace.ID, workspace.IntegrationID, workspace.Role, *usecase.Operator) (*workspace.Workspace, error)
	RemoveIntegrationMembers(context.Context, workspace.ID, workspace.IntegrationIDList, *usecase.Operator) (*workspace.Workspace, error)
}
