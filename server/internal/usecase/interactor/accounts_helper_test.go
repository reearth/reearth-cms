package interactor

import (
	"github.com/reearth/reearth-cms/server/internal/infrastructure/account"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/account/accounttest"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
)

// withAccounts sets g.Accounts to an empty in-memory accounts store and
// returns g. A nil g becomes a new container. Seed the store with accounts(g).
func withAccounts(g *gateway.Container) *gateway.Container {
	if g == nil {
		g = &gateway.Container{}
	}
	g.Accounts = accounttest.NewMemory(account.ReearthxConfig{})
	return g
}

// accounts returns the accounts store withAccounts put in g.
func accounts(g *gateway.Container) *accounttest.Store {
	return g.Accounts.(*accounttest.Store)
}
