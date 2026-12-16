package account

import (
	"context"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/appx"
	"github.com/reearth/reearthx/rerror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func assertMockUser(t *testing.T, u *user.User) {
	t.Helper()
	require.NotNil(t, u)
	assert.Equal(t, MockUserID, u.ID())
	assert.Equal(t, "admin", u.Name())
	assert.Equal(t, "admin@cms.reearth.io", u.Email())
	assert.Equal(t, MockWorkspaceID, u.Workspace())
}

func assertMockWorkspace(t *testing.T, w *workspace.Workspace) {
	t.Helper()
	require.NotNil(t, w)
	assert.Equal(t, MockWorkspaceID, w.ID())
	assert.True(t, w.IsPersonal())
	assert.Equal(t, map[workspace.UserID]workspace.UserMember{MockUserID: {Role: workspace.RoleOwner}}, w.Users())
}

func TestMock_FixedIDs(t *testing.T) {
	t.Parallel()

	// CMS data refers to these IDs: changing them loses every OSS user's data.
	assert.Equal(t, "01kcmsadm00000000000000000", MockUserID.String())
	assert.Equal(t, "01kcmswk500000000000000000", MockWorkspaceID.String())
	assert.Equal(t, workspace.RoleOwner, MockIntegrationRole)
}

func TestMock_FindMe(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ctx     func() context.Context
		wantErr error
	}{
		{
			name: "any signed-in user is the fixed user",
			ctx: func() context.Context {
				return context.WithValue(context.Background(), adapter.ContextAuthInfo,
					appx.AuthInfo{Sub: "auth0|someone", Email: "someone@example.com", Name: "someone"})
			},
		},
		{
			name: "debug user header with the fixed user",
			ctx: func() context.Context {
				return adapter.AttachUser(context.Background(), user.New().ID(MockUserID).MustBuild())
			},
		},
		{
			name: "debug user header with another user",
			ctx: func() context.Context {
				return adapter.AttachUser(context.Background(), user.New().NewID().MustBuild())
			},
			wantErr: rerror.ErrNotFound,
		},
		{
			name:    "no user",
			ctx:     context.Background,
			wantErr: rerror.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewMock().FindMe(tt.ctx())

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assertMockUser(t, got)
		})
	}
}

func TestMock_UserReads(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	other := user.NewID()

	t.Run("FindUserBySub returns the fixed user for any sub", func(t *testing.T) {
		t.Parallel()
		for _, sub := range []string{"auth0|a", "oidc|b", "dex|c"} {
			got, err := NewMock().FindUserBySub(ctx, sub)
			require.NoError(t, err)
			assertMockUser(t, got)
		}
		_, err := NewMock().FindUserBySub(ctx, "")
		assert.ErrorIs(t, err, rerror.ErrNotFound)
	})

	t.Run("FindUserByID", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock().FindUserByID(ctx, MockUserID)
		require.NoError(t, err)
		assertMockUser(t, got)
		_, err = NewMock().FindUserByID(ctx, other)
		assert.ErrorIs(t, err, rerror.ErrNotFound)
	})

	t.Run("FindUsersByIDs", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock().FindUsersByIDs(ctx, user.IDList{other, MockUserID})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assertMockUser(t, got[0])
		got, err = NewMock().FindUsersByIDs(ctx, user.IDList{other})
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("SearchUsers", func(t *testing.T) {
		t.Parallel()
		for _, kw := range []string{"admin", "ADM", "Admin@CMS.reearth.io"} {
			got, err := NewMock().SearchUsers(ctx, kw)
			require.NoError(t, err)
			require.Len(t, got, 1, kw)
			assertMockUser(t, got[0])
		}
		for _, kw := range []string{"", "bob", "admin@example.com"} {
			got, err := NewMock().SearchUsers(ctx, kw)
			require.NoError(t, err)
			assert.Empty(t, got, kw)
		}
	})

	t.Run("callers cannot change the fixed user", func(t *testing.T) {
		t.Parallel()
		a, _ := NewMock().FindUserByID(ctx, MockUserID)
		b, _ := NewMock().FindUserByID(ctx, MockUserID)
		assert.NotSame(t, a, b)
	})
}

func TestMock_WorkspaceReads(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	other := workspace.NewID()

	t.Run("FindWorkspaceByID", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock().FindWorkspaceByID(ctx, MockWorkspaceID)
		require.NoError(t, err)
		assertMockWorkspace(t, got)
		assert.Empty(t, got.Integrations())
		_, err = NewMock().FindWorkspaceByID(ctx, other)
		assert.ErrorIs(t, err, rerror.ErrNotFound)
	})

	t.Run("FindWorkspaceByIDOrAlias", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock().FindWorkspaceByIDOrAlias(ctx, workspace.IDOrAlias(MockWorkspaceID.String()))
		require.NoError(t, err)
		assertMockWorkspace(t, got)
		_, err = NewMock().FindWorkspaceByIDOrAlias(ctx, "some-alias")
		assert.ErrorIs(t, err, rerror.ErrNotFound)
	})

	t.Run("FindWorkspacesByIDs", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock().FindWorkspacesByIDs(ctx, workspace.IDList{other, MockWorkspaceID})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assertMockWorkspace(t, got[0])
		got, err = NewMock().FindWorkspacesByIDs(ctx, workspace.IDList{other})
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("FindWorkspacesByUser", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock().FindWorkspacesByUser(ctx, MockUserID)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assertMockWorkspace(t, got[0])
		got, err = NewMock().FindWorkspacesByUser(ctx, user.NewID())
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("every integration is an owner of the workspace", func(t *testing.T) {
		t.Parallel()
		iid := id.NewIntegrationID()
		got, err := NewMock().FindWorkspacesByIntegration(ctx, iid)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assertMockWorkspace(t, got[0])
		assert.Equal(t, map[workspace.IntegrationID]workspace.IntegrationMember{
			iid: {Role: workspace.RoleOwner, Active: true, InvitedBy: MockUserID},
		}, got[0].Integrations())
		assert.Equal(t, workspace.IDList{MockWorkspaceID}, got.FilterByIntegrationRole(iid, workspace.RoleOwner).IDs())
	})

	t.Run("RemoveIntegrationsFromAllWorkspaces does nothing", func(t *testing.T) {
		t.Parallel()
		assert.NoError(t, NewMock().RemoveIntegrationsFromAllWorkspaces(ctx, workspace.IntegrationIDList{id.NewIntegrationID()}))
	})
}

func TestMock_UnsupportedOperations(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	a := NewMock()
	op := &usecase.Operator{}
	wid, uid, iid := MockWorkspaceID, MockUserID, id.NewIntegrationID()
	err1 := func(_ any, err error) error { return err }

	tests := []struct {
		name string
		call func() error
	}{
		{"Signup", func() error { return err1(a.Signup(ctx, gateway.SignupParam{})) }},
		{"SignupOIDC", func() error { return err1(a.SignupOIDC(ctx, gateway.SignupOIDCParam{})) }},
		{"UpdateMe", func() error { return err1(a.UpdateMe(ctx, gateway.UpdateMeParam{}, op)) }},
		{"RemoveMyAuth", func() error { return err1(a.RemoveMyAuth(ctx, "auth0", op)) }},
		{"DeleteMe", func() error { return a.DeleteMe(ctx, uid, op) }},
		{"CreateWorkspace", func() error { return err1(a.CreateWorkspace(ctx, "ws", uid, nil, op)) }},
		{"UpdateWorkspace", func() error { return err1(a.UpdateWorkspace(ctx, wid, "ws", nil, op)) }},
		{"DeleteWorkspace", func() error { return a.DeleteWorkspace(ctx, wid, op) }},
		{"AddUserMembers", func() error {
			return err1(a.AddUserMembers(ctx, wid, map[user.ID]workspace.Role{user.NewID(): workspace.RoleReader}, op))
		}},
		{"UpdateUserMember", func() error { return err1(a.UpdateUserMember(ctx, wid, uid, workspace.RoleReader, op)) }},
		{"RemoveUserMembers", func() error { return err1(a.RemoveUserMembers(ctx, wid, user.IDList{uid}, op)) }},
		{"AddIntegrationMember", func() error {
			return err1(a.AddIntegrationMember(ctx, wid, iid, workspace.RoleReader, op))
		}},
		{"UpdateIntegrationMember", func() error {
			return err1(a.UpdateIntegrationMember(ctx, wid, iid, workspace.RoleReader, op))
		}},
		{"RemoveIntegrationMembers", func() error {
			return err1(a.RemoveIntegrationMembers(ctx, wid, workspace.IntegrationIDList{iid}, op))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.call()
			assert.ErrorIs(t, err, gateway.ErrNotSupportedInMockMode)
			assert.EqualError(t, err, "not supported in mock mode")
		})
	}
}
