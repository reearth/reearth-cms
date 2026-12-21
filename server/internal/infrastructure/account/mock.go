package account

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/rerror"
)

var (
	MockUserID      = user.MustID("01kcmsadm00000000000000000")
	MockWorkspaceID = workspace.MustID("01kcmswk500000000000000000")
)

const (
	MockUserName        = "admin"
	MockUserEmail       = "admin@cms.reearth.io"
	MockWorkspaceName   = "Mock WS"
	MockWorkspaceAlias  = "mock-ws"
	MockIntegrationRole = workspace.RoleOwner
)

type mockAccount struct {
	integrations repo.Integration
}

// NewMock returns the account port of mock mode, for CMS OSS: one fixed user
// and one fixed workspace.
//
// Every signed-in user is the fixed user, whatever the token says, and owns the
// workspace. Every integration the fixed user develops (the ones its
// integration settings list) is a member of the workspace with
// MockIntegrationRole.
//
// Operations that would change users, workspaces or memberships return
// gateway.ErrNotSupportedInMockMode.
func NewMock(integrations repo.Integration) gateway.Account {
	return mockAccount{integrations: integrations}
}

func mockUser() *user.User {
	return user.New().
		ID(MockUserID).
		Name(MockUserName).
		Email(MockUserEmail).
		Workspace(MockWorkspaceID).
		MustBuild()
}

func (a mockAccount) mockWorkspace(ctx context.Context) (*workspace.Workspace, error) {
	list, err := a.integrations.FindByUser(ctx, MockUserID)
	if err != nil {
		return nil, err
	}

	integrations := make(map[workspace.IntegrationID]workspace.IntegrationMember, len(list))
	for _, i := range list {
		integrations[i.ID()] = workspace.IntegrationMember{Role: MockIntegrationRole, Active: true, InvitedBy: MockUserID}
	}

	return workspace.New().
		ID(MockWorkspaceID).
		Name(MockWorkspaceName).
		Alias(MockWorkspaceAlias).
		Personal(true).
		Users(map[workspace.UserID]workspace.UserMember{MockUserID: {Role: workspace.RoleOwner}}).
		Integrations(integrations).
		MustBuild(), nil
}

func (a mockAccount) mockWorkspaceList(ctx context.Context) (workspace.List, error) {
	w, err := a.mockWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return workspace.List{w}, nil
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

// --- workspaces

func (a mockAccount) FindWorkspacesByIDs(ctx context.Context, ids workspace.IDList) (workspace.List, error) {
	if !ids.Has(MockWorkspaceID) {
		return workspace.List{}, nil
	}
	return a.mockWorkspaceList(ctx)
}

func (a mockAccount) FindWorkspaceByID(ctx context.Context, id workspace.ID) (*workspace.Workspace, error) {
	if id != MockWorkspaceID {
		return nil, rerror.ErrNotFound
	}
	return a.mockWorkspace(ctx)
}

func (a mockAccount) FindWorkspaceByIDOrAlias(ctx context.Context, idOrAlias workspace.IDOrAlias) (*workspace.Workspace, error) {
	if s := string(idOrAlias); s != MockWorkspaceID.String() && s != MockWorkspaceAlias {
		return nil, rerror.ErrNotFound
	}
	return a.mockWorkspace(ctx)
}

func (a mockAccount) FindWorkspacesByUser(ctx context.Context, uid user.ID) (workspace.List, error) {
	if uid != MockUserID {
		return workspace.List{}, nil
	}
	return a.mockWorkspaceList(ctx)
}

func (a mockAccount) FindWorkspacesByIntegration(ctx context.Context, iid workspace.IntegrationID) (workspace.List, error) {
	w, err := a.mockWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	if !w.HasIntegration(iid) {
		return workspace.List{}, nil
	}
	return workspace.List{w}, nil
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
