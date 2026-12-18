package account

import (
	"context"
	"errors"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/integration"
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
	assert.Equal(t, "Mock WS", w.Name())
	assert.Equal(t, "mock-ws", w.Alias())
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

			got, err := NewMock(memory.NewIntegration()).FindMe(tt.ctx())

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
			got, err := NewMock(memory.NewIntegration()).FindUserBySub(ctx, sub)
			require.NoError(t, err)
			assertMockUser(t, got)
		}
		_, err := NewMock(memory.NewIntegration()).FindUserBySub(ctx, "")
		assert.ErrorIs(t, err, rerror.ErrNotFound)
	})

	t.Run("FindUserByID", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock(memory.NewIntegration()).FindUserByID(ctx, MockUserID)
		require.NoError(t, err)
		assertMockUser(t, got)
		_, err = NewMock(memory.NewIntegration()).FindUserByID(ctx, other)
		assert.ErrorIs(t, err, rerror.ErrNotFound)
	})

	t.Run("FindUsersByIDs", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock(memory.NewIntegration()).FindUsersByIDs(ctx, user.IDList{other, MockUserID})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assertMockUser(t, got[0])
		got, err = NewMock(memory.NewIntegration()).FindUsersByIDs(ctx, user.IDList{other})
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("callers cannot change the fixed user", func(t *testing.T) {
		t.Parallel()
		a, _ := NewMock(memory.NewIntegration()).FindUserByID(ctx, MockUserID)
		b, _ := NewMock(memory.NewIntegration()).FindUserByID(ctx, MockUserID)
		assert.NotSame(t, a, b)
	})
}

func TestMock_WorkspaceReads(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	other := workspace.NewID()

	t.Run("FindWorkspaceByID", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock(memory.NewIntegration()).FindWorkspaceByID(ctx, MockWorkspaceID)
		require.NoError(t, err)
		assertMockWorkspace(t, got)
		assert.Empty(t, got.Integrations())
		_, err = NewMock(memory.NewIntegration()).FindWorkspaceByID(ctx, other)
		assert.ErrorIs(t, err, rerror.ErrNotFound)
	})

	t.Run("FindWorkspaceByIDOrAlias", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock(memory.NewIntegration()).FindWorkspaceByIDOrAlias(ctx, workspace.IDOrAlias(MockWorkspaceID.String()))
		require.NoError(t, err)
		assertMockWorkspace(t, got)
		// The web builds Public API URLs with the alias, and the Public API
		// resolves the workspace through this method.
		got, err = NewMock(memory.NewIntegration()).FindWorkspaceByIDOrAlias(ctx, MockWorkspaceAlias)
		require.NoError(t, err)
		assertMockWorkspace(t, got)
		_, err = NewMock(memory.NewIntegration()).FindWorkspaceByIDOrAlias(ctx, "some-alias")
		assert.ErrorIs(t, err, rerror.ErrNotFound)
	})

	t.Run("FindWorkspacesByIDs", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock(memory.NewIntegration()).FindWorkspacesByIDs(ctx, workspace.IDList{other, MockWorkspaceID})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assertMockWorkspace(t, got[0])
		got, err = NewMock(memory.NewIntegration()).FindWorkspacesByIDs(ctx, workspace.IDList{other})
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("FindWorkspacesByUser", func(t *testing.T) {
		t.Parallel()
		got, err := NewMock(memory.NewIntegration()).FindWorkspacesByUser(ctx, MockUserID)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assertMockWorkspace(t, got[0])
		got, err = NewMock(memory.NewIntegration()).FindWorkspacesByUser(ctx, user.NewID())
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("RemoveIntegrationsFromAllWorkspaces does nothing", func(t *testing.T) {
		t.Parallel()
		assert.NoError(t, NewMock(memory.NewIntegration()).RemoveIntegrationsFromAllWorkspaces(ctx, workspace.IntegrationIDList{id.NewIntegrationID()}))
	})
}

func TestMock_IntegrationsOfTheFixedUserAreOwners(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Arrange: two integrations of the fixed user, with no membership setup, and
	// one of another developer.
	integrations := memory.NewIntegration()
	i1 := integration.New().NewID().Developer(MockUserID).Token("t1").MustBuild()
	i2 := integration.New().NewID().Developer(MockUserID).Token("t2").MustBuild()
	other := integration.New().NewID().Developer(user.NewID()).Token("t3").MustBuild()
	for _, i := range []*integration.Integration{i1, i2, other} {
		require.NoError(t, integrations.Save(ctx, i))
	}
	a := NewMock(integrations)
	member := workspace.IntegrationMember{Role: MockIntegrationRole, Active: true, InvitedBy: MockUserID}
	want := map[workspace.IntegrationID]workspace.IntegrationMember{i1.ID(): member, i2.ID(): member}

	one := func(l workspace.List, err error) (*workspace.Workspace, error) {
		if err != nil || len(l) != 1 {
			return nil, err
		}
		return l[0], nil
	}

	// Every read of the workspace lists them, so webhooks and the integration
	// settings see the same members as the integration operators.
	tests := []struct {
		name string
		read func() (*workspace.Workspace, error)
	}{
		{"FindWorkspaceByID", func() (*workspace.Workspace, error) {
			return a.FindWorkspaceByID(ctx, MockWorkspaceID)
		}},
		{"FindWorkspaceByIDOrAlias", func() (*workspace.Workspace, error) {
			return a.FindWorkspaceByIDOrAlias(ctx, workspace.IDOrAlias(MockWorkspaceID.String()))
		}},
		{"FindWorkspacesByIDs", func() (*workspace.Workspace, error) {
			return one(a.FindWorkspacesByIDs(ctx, workspace.IDList{MockWorkspaceID}))
		}},
		{"FindWorkspacesByUser", func() (*workspace.Workspace, error) {
			return one(a.FindWorkspacesByUser(ctx, MockUserID))
		}},
		{"FindWorkspacesByIntegration", func() (*workspace.Workspace, error) {
			return one(a.FindWorkspacesByIntegration(ctx, i2.ID()))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Act
			got, err := tt.read()

			// Assert
			require.NoError(t, err)
			assertMockWorkspace(t, got)
			assert.Equal(t, want, got.Integrations())
		})
	}

	t.Run("an integration of another developer is in no workspace", func(t *testing.T) {
		t.Parallel()
		for _, iid := range []workspace.IntegrationID{other.ID(), id.NewIntegrationID()} {
			got, err := a.FindWorkspacesByIntegration(ctx, iid)
			require.NoError(t, err)
			assert.Empty(t, got)
		}
	})
}

func TestMock_IntegrationRepoError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	wantErr := errors.New("repo error")
	integrations := memory.NewIntegration()
	memory.SetIntegrationError(integrations, wantErr)
	a := NewMock(integrations)

	_, err := a.FindWorkspaceByID(ctx, MockWorkspaceID)
	assert.Same(t, wantErr, err)
	_, err = a.FindWorkspacesByIntegration(ctx, id.NewIntegrationID())
	assert.Same(t, wantErr, err)
}

func TestMock_UnsupportedOperations(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	a := NewMock(memory.NewIntegration())
	op := &usecase.Operator{}
	wid, iid := MockWorkspaceID, id.NewIntegrationID()
	err1 := func(_ any, err error) error { return err }

	tests := []struct {
		name string
		call func() error
	}{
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
