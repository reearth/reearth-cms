package app

import (
	"context"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/account"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/account/accounttest"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/stretchr/testify/require"
)

// appCtxWithRepos returns an ApplicationContext over repos whose accounts
// gateway is an in-memory accounts store holding workspaces.
func appCtxWithRepos(t *testing.T, repos *repo.Container, workspaces ...*workspace.Workspace) *ApplicationContext {
	t.Helper()
	accounts := accounttest.NewMemory(account.ReearthxConfig{})
	require.NoError(t, accounts.SaveWorkspaces(context.Background(), workspaces...))
	return &ApplicationContext{
		Repos:    repos,
		Gateways: &gateway.Container{Accounts: accounts},
	}
}
