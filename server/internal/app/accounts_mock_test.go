package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/account"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/integration"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearthx/appx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitAccounts_MockMode(t *testing.T) {
	t.Parallel()

	// Mock mode must not touch the accounts database: a nil Mongo client would
	// panic if it did.
	accounts := initAccounts(context.Background(), nil, false, &Config{Accounts_Mock: true}, memory.NewIntegration())

	u, err := accounts.FindUserBySub(context.Background(), "auth0|anyone")
	require.NoError(t, err)
	assert.Equal(t, account.MockUserID, u.ID())
}

// mockAppCtx is an ApplicationContext in mock mode with a project in the mock
// workspace.
func mockAppCtx(t *testing.T) (*ApplicationContext, id.ProjectID) {
	t.Helper()
	repos := memory.New()
	p := project.New().NewID().Workspace(account.MockWorkspaceID).MustBuild()
	require.NoError(t, repos.Project.Save(context.Background(), p))
	return &ApplicationContext{
		Repos:    repos,
		Gateways: &gateway.Container{Accounts: account.NewMock(repos.Integration)},
	}, p.ID()
}

func TestAttachUserOperator_MockMode(t *testing.T) {
	t.Parallel()

	// Users of different identity providers are all the one fixed user.
	for _, sub := range []string{"auth0|abc", "oidc|def"} {
		t.Run(sub, func(t *testing.T) {
			t.Parallel()

			// Arrange
			appCtx, pid := mockAppCtx(t)
			ctx := context.WithValue(context.Background(), adapter.ContextAuthInfo, appx.AuthInfo{Sub: sub, Token: "t"})
			req := httptest.NewRequest(http.MethodPost, "/api/graphql", nil)

			// Act
			ctx, err := attachUserOperator(ctx, req, appCtx)

			// Assert
			require.NoError(t, err)
			require.NotNil(t, adapter.User(ctx))
			assert.Equal(t, account.MockUserID, adapter.User(ctx).ID())
			op := adapter.Operator(ctx)
			require.NotNil(t, op)
			assert.True(t, op.AcOperator.IsOwningWorkspace(account.MockWorkspaceID))
			assert.Equal(t, id.ProjectIDList{pid}, op.OwningProjects)
		})
	}
}

func TestAttachIntegrationOperator_MockMode(t *testing.T) {
	t.Parallel()

	// Arrange: a new integration of the fixed user, with no membership setup.
	appCtx, pid := mockAppCtx(t)
	i := integration.New().NewID().Name("i").Type(integration.TypePrivate).Token("secret_mock").Developer(account.MockUserID).MustBuild()
	require.NoError(t, appCtx.Repos.Integration.Save(context.Background(), i))
	req := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	req.Header.Set("Authorization", "Bearer secret_mock")

	// Act
	ctx, err := attachIntegrationOperator(context.Background(), req, appCtx)

	// Assert: the integration owns the workspace and its projects.
	require.NoError(t, err)
	op := adapter.Operator(ctx)
	require.NotNil(t, op)
	require.NotNil(t, op.Integration)
	assert.Equal(t, i.ID(), *op.Integration)
	assert.True(t, op.AcOperator.IsOwningWorkspace(account.MockWorkspaceID))
	assert.Equal(t, id.ProjectIDList{pid}, op.OwningProjects)
}

func TestAttachIntegrationOperator_MockMode_OtherDeveloper(t *testing.T) {
	t.Parallel()

	// Arrange: an integration of another developer, e.g. from a CMS that used
	// the accounts database before.
	appCtx, _ := mockAppCtx(t)
	i := integration.New().NewID().Name("i").Type(integration.TypePrivate).Token("secret_other").Developer(id.NewUserID()).MustBuild()
	require.NoError(t, appCtx.Repos.Integration.Save(context.Background(), i))
	req := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	req.Header.Set("Authorization", "Bearer secret_other")

	// Act
	ctx, err := attachIntegrationOperator(context.Background(), req, appCtx)

	// Assert: it is no member of the workspace, so it has no access to it.
	require.NoError(t, err)
	op := adapter.Operator(ctx)
	require.NotNil(t, op)
	assert.False(t, op.AcOperator.IsReadableWorkspace(account.MockWorkspaceID))
	assert.Empty(t, op.OwningProjects)
	assert.Empty(t, op.ReadableProjects)
}
