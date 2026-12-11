package account_test

import (
	"context"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/account"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/account/accounttest"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/appx"
	"github.com/reearth/reearthx/rerror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"
)

func TestReearthxAccount_RemoveIntegrationsFromAllWorkspaces(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	owner := id.NewUserID()
	i1, i2, other := id.NewIntegrationID(), id.NewIntegrationID(), id.NewIntegrationID()
	member := workspace.IntegrationMember{Role: workspace.RoleWriter, Active: true, InvitedBy: owner}
	users := map[workspace.UserID]workspace.UserMember{owner: {Role: workspace.RoleOwner}}

	both := workspace.New().NewID().Users(users).Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{i1: member, i2: member}).MustBuild()
	// holds only one of the removed integrations, plus one that stays
	partial := workspace.New().NewID().Users(users).Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{i2: member, other: member}).MustBuild()

	s := accounttest.NewMemory(account.ReearthxConfig{})
	require.NoError(t, s.SaveWorkspaces(ctx, both, partial))

	require.NoError(t, s.RemoveIntegrationsFromAllWorkspaces(ctx, id.IntegrationIDList{i1, i2}))

	got, err := s.FindWorkspacesByIDs(ctx, workspace.IDList{both.ID(), partial.ID()})
	require.NoError(t, err)
	require.Len(t, got, 2)
	for _, w := range got {
		assert.False(t, w.HasIntegration(i1))
		assert.False(t, w.HasIntegration(i2))
	}
	assert.True(t, got[1].HasIntegration(other))

	// nothing to remove
	assert.NoError(t, s.RemoveIntegrationsFromAllWorkspaces(ctx, nil))
	assert.NoError(t, s.RemoveIntegrationsFromAllWorkspaces(ctx, id.IntegrationIDList{id.NewIntegrationID()}))
}

func TestReearthxAccount_SearchUsers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	wid := id.NewWorkspaceID()
	alice := user.New().NewID().Name("alice").Email("alice@example.com").Workspace(wid).MustBuild()
	aliceAt := user.New().NewID().Name("alice@example.com fan").Email("fan@example.com").Workspace(wid).MustBuild()
	s := accounttest.NewMemory(account.ReearthxConfig{})
	require.NoError(t, s.SaveUsers(ctx, alice, aliceAt))

	res, err := s.SearchUsers(ctx, "alice@example.com")
	require.NoError(t, err)
	require.Len(t, res, 1, "a keyword with @ matches only the exact email")
	assert.Equal(t, alice.ID(), res[0].ID())
	assert.Equal(t, "alice@example.com", res[0].Email())

	res, err = s.SearchUsers(ctx, "alice")
	require.NoError(t, err)
	assert.Len(t, res, 2)
}

func TestReearthxAccount_FindMe(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	u := user.New().NewID().Name("u").Email("u@example.com").Workspace(id.NewWorkspaceID()).Auths([]string{"auth0"}).MustBuild()
	s := accounttest.NewMemory(account.ReearthxConfig{})
	require.NoError(t, s.SaveUsers(ctx, u))

	tests := []struct {
		name    string
		ctx     context.Context
		wantErr error
	}{
		// a seeded auth provider p gets the sub "p|<user id>"
		{name: "by token sub", ctx: context.WithValue(ctx, adapter.ContextAuthInfo, appx.AuthInfo{Sub: "auth0|" + u.ID().String()})},
		{name: "attached user without token", ctx: adapter.AttachUser(ctx, u)},
		{name: "nobody", ctx: ctx, wantErr: rerror.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := s.FindMe(tt.ctx)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, u.ID(), got.ID())
		})
	}
}

func TestStore_SaveAndFind(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	wid := id.NewWorkspaceID()
	u := user.New().NewID().Name("u").Email("u@example.com").Host("h").Workspace(wid).
		Lang(language.Japanese).Theme(user.ThemeDark).PhotoURL("p").Auths([]string{"auth0"}).MustBuild()
	noEmail := user.New().NewID().Name("n").MustBuild()
	w := workspace.New().ID(wid).Name("ws").Alias("ws-alias").Personal(true).
		Users(map[workspace.UserID]workspace.UserMember{u.ID(): {Role: workspace.RoleOwner, Host: "h"}}).
		Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{
			id.NewIntegrationID(): {Role: workspace.RoleWriter, InvitedBy: u.ID()},
		}).
		MustBuild()

	s := accounttest.NewMemory(account.ReearthxConfig{})
	require.NoError(t, s.SaveUsers(ctx, u, noEmail))
	require.NoError(t, s.SaveWorkspaces(ctx, w))

	gotU, err := s.FindUserByID(ctx, u.ID())
	require.NoError(t, err)
	assert.Equal(t, u, gotU)

	gotU, err = s.FindUserByEmail(ctx, "u@example.com")
	require.NoError(t, err)
	assert.Equal(t, u.ID(), gotU.ID())

	// the reearthx model needs an email, so an empty one is stored as a reserved .invalid address
	gotU, err = s.FindUserByID(ctx, noEmail.ID())
	require.NoError(t, err)
	assert.Equal(t, noEmail.ID().String()+"@example.invalid", gotU.Email())

	gotW, err := s.FindWorkspaceByID(ctx, wid)
	require.NoError(t, err)
	assert.Equal(t, w, gotW)

	_, err = s.FindWorkspaceByID(ctx, id.NewWorkspaceID())
	assert.ErrorIs(t, err, rerror.ErrNotFound)
}

func TestReearthxAccount_FindUserByIDAndSub(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	u := user.New().NewID().Name("u").Email("u@example.com").Workspace(id.NewWorkspaceID()).Auths([]string{"auth0"}).MustBuild()
	s := accounttest.NewMemory(account.ReearthxConfig{})
	require.NoError(t, s.SaveUsers(ctx, u))

	got, err := s.FindUserByID(ctx, u.ID())
	require.NoError(t, err)
	assert.Equal(t, u.ID(), got.ID())

	_, err = s.FindUserByID(ctx, id.NewUserID())
	assert.ErrorIs(t, err, rerror.ErrNotFound)

	// a seeded auth provider p gets the sub "p|<user id>"
	got, err = s.FindUserBySub(ctx, "auth0|"+u.ID().String())
	require.NoError(t, err)
	assert.Equal(t, u.ID(), got.ID())

	// The reearthx memory repo matches a sub by its provider alone, so use an unknown provider.
	_, err = s.FindUserBySub(ctx, "oidc|"+id.NewUserID().String())
	assert.ErrorIs(t, err, rerror.ErrNotFound)
}

func TestReearthxAccount_FindWorkspacesByIntegration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	iid := id.NewIntegrationID()
	member := workspace.New().NewID().Name("member").
		Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{iid: {Role: workspace.RoleReader}}).
		MustBuild()
	other := workspace.New().NewID().Name("other").
		Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{id.NewIntegrationID(): {Role: workspace.RoleReader}}).
		MustBuild()
	s := accounttest.NewMemory(account.ReearthxConfig{})
	require.NoError(t, s.SaveWorkspaces(ctx, member, other))

	got, err := s.FindWorkspacesByIntegration(ctx, iid)
	require.NoError(t, err)
	assert.Equal(t, workspace.IDList{member.ID()}, got.IDs())

	got, err = s.FindWorkspacesByIntegration(ctx, id.NewIntegrationID())
	require.NoError(t, err)
	assert.Empty(t, got)
}
