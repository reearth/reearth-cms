package account

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/account/auth0"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearthx/account/accountinfrastructure/accountmongo"
	"github.com/reearth/reearthx/account/accountusecase/accountgateway"
	"github.com/reearth/reearthx/account/accountusecase/accountrepo"
	"github.com/reearth/reearthx/mongox"
	"go.mongodb.org/mongo-driver/mongo"
)

// Auth0Config is the Auth0 management API the reearthx user usecase updates
// users through when they change their email or password. A zero value disables it.
type Auth0Config struct {
	Domain       string
	ClientID     string
	ClientSecret string
}

// MongoConfig locates the accounts database.
type MongoConfig struct {
	Client      *mongo.Client
	Database    string
	Transaction bool
	// HostUsers are the user databases of other account hosts, in lookup order.
	HostUsers []HostUsers
}

// HostUsers is the user database of another account host.
type HostUsers struct {
	Host   string
	Client *mongo.Client
}

// New returns the account port backed by the accounts database in MongoDB.
func New(ctx context.Context, mc MongoConfig, auth Auth0Config, config ReearthxConfig) (gateway.Account, error) {
	hostUsers := make([]accountrepo.User, 0, len(mc.HostUsers))
	for _, h := range mc.HostUsers {
		hostUsers = append(hostUsers, accountmongo.NewUserWithHost(mongox.NewClient(mc.Database, h.Client), h.Host))
	}
	repos, err := accountmongo.New(ctx, mc.Client, mc.Database, mc.Transaction, false, hostUsers)
	if err != nil {
		return nil, err
	}
	gateways := &accountgateway.Container{Mailer: config.Mailer}
	if auth.Domain != "" {
		gateways.Authenticator = auth0.New(auth.Domain, auth.ClientID, auth.ClientSecret)
	}
	return NewReearthx(repos, gateways, config), nil
}
