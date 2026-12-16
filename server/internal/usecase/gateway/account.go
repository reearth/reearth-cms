package gateway

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/i18n"
	"github.com/reearth/reearthx/rerror"
	"golang.org/x/text/language"
)

// Account is CMS's port to the account system: users and workspaces.
//
// The implementations live in internal/infrastructure/account: NewReearthx uses
// the reearthx account usecases and repositories on the accounts database, and
// NewMock serves one fixed user and one fixed workspace without any database.
//
// The port uses CMS types (pkg/user, pkg/workspace, pkg/id); each implementation
// converts to and from its own model.
//
// Reads are not filtered by any operator. Callers that show results to a user
// filter them with the CMS operator.
type Account interface {
	AccountUsers
	AccountWorkspaces
}

type AccountUsers interface {
	FindMe(ctx context.Context) (*user.User, error)
	FindUserByID(ctx context.Context, id user.ID) (*user.User, error)
	FindUserBySub(ctx context.Context, sub string) (*user.User, error)
	FindUsersByIDs(ctx context.Context, ids user.IDList) (user.List, error)
	SearchUsers(ctx context.Context, keyword string) (user.List, error)

	Signup(ctx context.Context, p SignupParam) (*user.User, error)
	SignupOIDC(ctx context.Context, p SignupOIDCParam) (*user.User, error)
	UpdateMe(ctx context.Context, p UpdateMeParam, op *usecase.Operator) (*user.User, error)
	RemoveMyAuth(ctx context.Context, provider string, op *usecase.Operator) (*user.User, error)
	DeleteMe(ctx context.Context, id user.ID, op *usecase.Operator) error
}

type AccountWorkspaces interface {
	FindWorkspacesByIDs(ctx context.Context, ids workspace.IDList) (workspace.List, error)
	FindWorkspaceByID(ctx context.Context, id workspace.ID) (*workspace.Workspace, error)
	FindWorkspaceByIDOrAlias(ctx context.Context, idOrAlias workspace.IDOrAlias) (*workspace.Workspace, error)
	FindWorkspacesByUser(ctx context.Context, uid user.ID) (workspace.List, error)
	FindWorkspacesByIntegration(ctx context.Context, iid workspace.IntegrationID) (workspace.List, error)

	CreateWorkspace(ctx context.Context, name string, owner user.ID, alias *string, op *usecase.Operator) (*workspace.Workspace, error)
	UpdateWorkspace(ctx context.Context, id workspace.ID, name string, alias *string, op *usecase.Operator) (*workspace.Workspace, error)
	DeleteWorkspace(ctx context.Context, id workspace.ID, op *usecase.Operator) error
	AddUserMembers(ctx context.Context, id workspace.ID, users map[user.ID]workspace.Role, op *usecase.Operator) (*workspace.Workspace, error)
	UpdateUserMember(ctx context.Context, id workspace.ID, uid user.ID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error)
	RemoveUserMembers(ctx context.Context, id workspace.ID, uids user.IDList, op *usecase.Operator) (*workspace.Workspace, error)
	AddIntegrationMember(ctx context.Context, id workspace.ID, iid workspace.IntegrationID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error)
	UpdateIntegrationMember(ctx context.Context, id workspace.ID, iid workspace.IntegrationID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error)
	RemoveIntegrationMembers(ctx context.Context, id workspace.ID, iids workspace.IntegrationIDList, op *usecase.Operator) (*workspace.Workspace, error)

	RemoveIntegrationsFromAllWorkspaces(ctx context.Context, iids workspace.IntegrationIDList) error
}

type SignupParam struct {
	Email       string
	Name        string
	Password    string
	Secret      *string
	Lang        *language.Tag
	Theme       *user.Theme
	UserID      *user.ID
	WorkspaceID *workspace.ID
}

type SignupOIDCParam struct {
	Sub         string
	Email       string
	Name        string
	Secret      *string
	Lang        *language.Tag
	UserID      *user.ID
	WorkspaceID *workspace.ID
}

type UpdateMeParam struct {
	Name                 *string
	Email                *string
	Lang                 *language.Tag
	Theme                *user.Theme
	Password             *string
	PasswordConfirmation *string
}

// ErrNotSupportedInMockMode is returned by the mock Account for operations that
// change users, workspaces or memberships: in mock mode CMS has one fixed user
// and one fixed workspace.
var ErrNotSupportedInMockMode error = rerror.NewE(i18n.T("not supported in mock mode"))
