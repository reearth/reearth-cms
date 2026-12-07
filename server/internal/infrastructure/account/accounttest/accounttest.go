// Package accounttest provides an account port that tests can seed with CMS
// users and workspaces. Only tests import it.
package accounttest

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/account"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/account/accountinfrastructure/accountmemory"
	"github.com/reearth/reearthx/account/accountinfrastructure/accountmongo"
	"github.com/reearth/reearthx/account/accountusecase/accountgateway"
	"github.com/reearth/reearthx/account/accountusecase/accountrepo"
	"go.mongodb.org/mongo-driver/mongo"
)

// Store is the reearthx account port plus helpers to seed and read its database.
type Store struct {
	gateway.Account
	repos *accountrepo.Container
}

// NewMemory returns a Store with an empty in-memory database.
func NewMemory(config account.ReearthxConfig) *Store {
	return newStore(accountmemory.New(), config)
}

// NewMongo returns a Store on the given MongoDB database.
func NewMongo(ctx context.Context, client *mongo.Client, database string, config account.ReearthxConfig) (*Store, error) {
	repos, err := accountmongo.New(ctx, client, database, false, false, nil)
	if err != nil {
		return nil, err
	}
	return newStore(repos, config), nil
}

func newStore(repos *accountrepo.Container, config account.ReearthxConfig) *Store {
	return &Store{
		Account: account.NewReearthx(repos, &accountgateway.Container{Mailer: config.Mailer}, config),
		repos:   repos,
	}
}

// SaveUsers saves users as they are, without the checks of the user usecases.
func (s *Store) SaveUsers(ctx context.Context, users ...*user.User) error {
	for _, u := range users {
		xu, err := account.FromUser(u)
		if err != nil {
			return err
		}
		if err := s.repos.User.Save(ctx, xu); err != nil {
			return err
		}
	}
	return nil
}

// SaveWorkspaces saves workspaces as they are, without the checks of the workspace usecases.
func (s *Store) SaveWorkspaces(ctx context.Context, workspaces ...*workspace.Workspace) error {
	for _, w := range workspaces {
		xw, err := account.FromWorkspace(w)
		if err != nil {
			return err
		}
		if err := s.repos.Workspace.Save(ctx, xw); err != nil {
			return err
		}
	}
	return nil
}

// FindUserByEmail returns the user with the given email.
func (s *Store) FindUserByEmail(ctx context.Context, email string) (*user.User, error) {
	u, err := s.repos.User.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return account.ToUser(u), nil
}
