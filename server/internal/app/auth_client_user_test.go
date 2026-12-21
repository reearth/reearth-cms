package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/account/accounttest"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/appx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttachUserOperator(t *testing.T) {
	t.Parallel()

	wid := workspace.NewID()
	u := user.New().NewID().Name("u").Email("u@example.com").Workspace(wid).
		Auths([]string{"auth0"}).MustBuild()
	ws := workspace.New().ID(wid).Name("ws").Personal(true).
		Users(map[workspace.UserID]workspace.UserMember{u.ID(): {Role: workspace.RoleOwner}}).MustBuild()

	tests := []struct {
		name     string
		sub      string
		wantUser bool
	}{
		// a seeded auth provider p gets the sub "p|<user id>"
		{name: "signed-up user gets an operator", sub: "auth0|" + u.ID().String(), wantUser: true},
		// A valid token whose sub has no account yet (the user still has to
		// sign up) is a request without a user, not an error.
		{name: "token of a user who has not signed up", sub: "oidc|not-signed-up"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			appCtx := appCtxWithRepos(t, memory.New(), ws)
			require.NoError(t, appCtx.Gateways.Accounts.(*accounttest.Store).SaveUsers(context.Background(), u))
			ctx := context.WithValue(context.Background(), adapter.ContextAuthInfo, appx.AuthInfo{Sub: tt.sub, Token: "t"})
			req := httptest.NewRequest(http.MethodPost, "/api/graphql", nil)

			// Act
			ctx, err := attachUserOperator(ctx, req, appCtx)

			// Assert
			require.NoError(t, err)
			if !tt.wantUser {
				assert.Nil(t, adapter.User(ctx))
				assert.Nil(t, adapter.Operator(ctx))
				return
			}
			require.NotNil(t, adapter.User(ctx))
			assert.Equal(t, u.ID(), adapter.User(ctx).ID())
			require.NotNil(t, adapter.Operator(ctx))
			assert.True(t, adapter.Operator(ctx).AcOperator.IsOwningWorkspace(wid))
		})
	}
}
