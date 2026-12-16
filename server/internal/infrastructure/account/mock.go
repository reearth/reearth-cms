package account

import (
	"context"
	"strings"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/rerror"
)

// The fixed user and workspace of mock mode. CMS data (projects, items,
// comments, requests) refers to these IDs, so they must never change.
var (
	MockUserID      = user.MustID("01kcmsadm00000000000000000")
	MockWorkspaceID = workspace.MustID("01kcmswk500000000000000000")
)

const (
	MockUserName        = "admin"
	MockUserEmail       = "admin@cms.reearth.io"
	MockIntegrationRole = workspace.RoleOwner
)

type mockAccount struct{}

// NewMock returns the account port of mock mode, for CMS OSS: one fixed user
// and one fixed workspace, without any database.
//
// Every signed-in user is the fixed user, whatever the token says, and owns the
// workspace. Every integration is a member of the workspace with
// MockIntegrationRole. Operations that would change users, workspaces or
// memberships return gateway.ErrNotSupportedInMockMode.
func NewMock() gateway.Account {
	return mockAccount{}
}

// The user and workspace are built on every call so that callers can never
// change what the next caller gets.

func mockUser() *user.User {
	return user.New().
		ID(MockUserID).
		Name(MockUserName).
		Email(MockUserEmail).
		Workspace(MockWorkspaceID).
		MustBuild()
}

func mockWorkspace() *workspace.Workspace {
	return mockWorkspaceWith(nil)
}

func mockWorkspaceWith(integrations map[workspace.IntegrationID]workspace.IntegrationMember) *workspace.Workspace {
	return workspace.New().
		ID(MockWorkspaceID).
		Name(MockUserName).
		Personal(true).
		Users(map[workspace.UserID]workspace.UserMember{MockUserID: {Role: workspace.RoleOwner}}).
		Integrations(integrations).
		MustBuild()
}

// --- users

func (mockAccount) FindMe(ctx context.Context) (*user.User, error) {
	if ai := adapter.GetAuthInfo(ctx); ai != nil && ai.Sub != "" {
		return mockUser(), nil
	}
	// No token, e.g. the debug user header: the auth middleware attached the user.
	if u := adapter.User(ctx); u != nil && u.ID() == MockUserID {
		return mockUser(), nil
	}
	return nil, rerror.ErrNotFound
}

func (mockAccount) FindUserByID(_ context.Context, id user.ID) (*user.User, error) {
	if id != MockUserID {
		return nil, rerror.ErrNotFound
	}
	return mockUser(), nil
}

func (mockAccount) FindUserBySub(_ context.Context, sub string) (*user.User, error) {
	if sub == "" {
		return nil, rerror.ErrNotFound
	}
	return mockUser(), nil
}

func (mockAccount) FindUsersByIDs(_ context.Context, ids user.IDList) (user.List, error) {
	if !ids.Has(MockUserID) {
		return user.List{}, nil
	}
	return user.List{mockUser()}, nil
}

func (mockAccount) SearchUsers(_ context.Context, keyword string) (user.List, error) {
	if keyword == "" ||
		!strings.EqualFold(keyword, MockUserEmail) && !strings.Contains(MockUserName, strings.ToLower(keyword)) {
		return user.List{}, nil
	}
	return user.List{mockUser()}, nil
}

func (mockAccount) Signup(context.Context, gateway.SignupParam) (*user.User, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) SignupOIDC(context.Context, gateway.SignupOIDCParam) (*user.User, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) UpdateMe(context.Context, gateway.UpdateMeParam, *usecase.Operator) (*user.User, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) RemoveMyAuth(context.Context, string, *usecase.Operator) (*user.User, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) DeleteMe(context.Context, user.ID, *usecase.Operator) error {
	return gateway.ErrNotSupportedInMockMode
}

// --- workspaces

func (mockAccount) FindWorkspacesByIDs(_ context.Context, ids workspace.IDList) (workspace.List, error) {
	if !ids.Has(MockWorkspaceID) {
		return workspace.List{}, nil
	}
	return workspace.List{mockWorkspace()}, nil
}

func (mockAccount) FindWorkspaceByID(_ context.Context, id workspace.ID) (*workspace.Workspace, error) {
	if id != MockWorkspaceID {
		return nil, rerror.ErrNotFound
	}
	return mockWorkspace(), nil
}

func (mockAccount) FindWorkspaceByIDOrAlias(_ context.Context, idOrAlias workspace.IDOrAlias) (*workspace.Workspace, error) {
	if string(idOrAlias) != MockWorkspaceID.String() {
		return nil, rerror.ErrNotFound
	}
	return mockWorkspace(), nil
}

func (mockAccount) FindWorkspacesByUser(_ context.Context, uid user.ID) (workspace.List, error) {
	if uid != MockUserID {
		return workspace.List{}, nil
	}
	return workspace.List{mockWorkspace()}, nil
}

// FindWorkspacesByIntegration returns the workspace with the integration as a
// member: every integration of this CMS is one, so it needs no membership setup.
func (mockAccount) FindWorkspacesByIntegration(_ context.Context, iid workspace.IntegrationID) (workspace.List, error) {
	return workspace.List{mockWorkspaceWith(map[workspace.IntegrationID]workspace.IntegrationMember{
		iid: {Role: MockIntegrationRole, Active: true, InvitedBy: MockUserID},
	})}, nil
}

func (mockAccount) CreateWorkspace(context.Context, string, user.ID, *string, *usecase.Operator) (*workspace.Workspace, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) UpdateWorkspace(context.Context, workspace.ID, string, *string, *usecase.Operator) (*workspace.Workspace, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) DeleteWorkspace(context.Context, workspace.ID, *usecase.Operator) error {
	return gateway.ErrNotSupportedInMockMode
}

func (mockAccount) AddUserMembers(context.Context, workspace.ID, map[user.ID]workspace.Role, *usecase.Operator) (*workspace.Workspace, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) UpdateUserMember(context.Context, workspace.ID, user.ID, workspace.Role, *usecase.Operator) (*workspace.Workspace, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) RemoveUserMembers(context.Context, workspace.ID, user.IDList, *usecase.Operator) (*workspace.Workspace, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) AddIntegrationMember(context.Context, workspace.ID, workspace.IntegrationID, workspace.Role, *usecase.Operator) (*workspace.Workspace, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) UpdateIntegrationMember(context.Context, workspace.ID, workspace.IntegrationID, workspace.Role, *usecase.Operator) (*workspace.Workspace, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

func (mockAccount) RemoveIntegrationMembers(context.Context, workspace.ID, workspace.IntegrationIDList, *usecase.Operator) (*workspace.Workspace, error) {
	return nil, gateway.ErrNotSupportedInMockMode
}

// RemoveIntegrationsFromAllWorkspaces does nothing: integration membership is
// implicit, so deleting an integration ends it.
func (mockAccount) RemoveIntegrationsFromAllWorkspaces(context.Context, workspace.IntegrationIDList) error {
	return nil
}
