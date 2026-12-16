package app

import (
	"context"
	"time"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/account"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/fs"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/gcp"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	mongorepo "github.com/reearth/reearth-cms/server/internal/infrastructure/mongo"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/policy"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearthx/log"
	"github.com/reearth/reearthx/mongox"
	"github.com/spf13/afero"
	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/mongo/otelmongo"
)

func initAccountDB(ctx context.Context, client *mongo.Client, txAvailable bool, conf *Config) gateway.Account {
	accountDatabase := conf.DB_Account
	log.Infof("account database: %s", accountDatabase)

	hostUsers := make([]account.HostUsers, 0, len(conf.DB_Users))
	for _, u := range conf.DB_Users {
		c, err := mongo.Connect(ctx, options.Client().ApplyURI(u.URI).SetMonitor(otelmongo.NewMonitor()))
		if err != nil {
			log.Fatalf("mongo error: %+v\n", err)
		}
		hostUsers = append(hostUsers, account.HostUsers{Host: u.Name, Client: c})
	}

	accounts, err := account.New(ctx, account.MongoConfig{
		Client:      client,
		Database:    accountDatabase,
		Transaction: txAvailable,
		HostUsers:   hostUsers,
	}, account.Auth0Config{
		Domain:       conf.Auth0.Domain,
		ClientID:     conf.Auth0.ClientID,
		ClientSecret: conf.Auth0.ClientSecret,
	}, account.ReearthxConfig{
		SignupSecret:    conf.SignupSecret,
		AuthSrvUIDomain: conf.Host_Web,
	})
	if err != nil {
		log.Fatalf("Failed to init mongo: %+v\n", err)
	}
	return accounts
}

// initAccounts returns the account port that REEARTH_CMS_ACCOUNT_API_ENABLED
// selects: the reearthx implementation on the accounts database when true, and
// the mock (one fixed user and one fixed workspace, no database) when false.
func initAccounts(ctx context.Context, client *mongo.Client, txAvailable bool, conf *Config) gateway.Account {
	if !conf.Account_Api.Enabled {
		log.Infof("accounts: mock mode")
		return account.NewMock()
	}
	log.Infof("accounts: remote mode")
	return initAccountDB(ctx, client, txAvailable, conf)
}

func initCMSDB(ctx context.Context, client *mongo.Client, txAvailable bool, conf *Config) *repo.Container {
	cmsDatabase := conf.DB_CMS
	log.Infof("cms database: %s", cmsDatabase)

	repos, err := mongorepo.New(ctx, client, cmsDatabase, txAvailable)
	if err != nil {
		log.Fatalf("Failed to init mongo: %+v\n", err)
	}

	return repos
}

func InitReposAndGateways(ctx context.Context, conf *Config) (*repo.Container, *gateway.Container) {
	gateways := &gateway.Container{}

	// Mongo
	monitor := otelmongo.NewMonitor()
	if conf.Dev {
		monitor = combineMonitors(monitor, NewLogMonitor())
	}
	co := options.Client().
		ApplyURI(conf.DB).
		SetConnectTimeout(time.Second * 10).
		SetMonitor(monitor)
	client, err := mongo.Connect(ctx, co)
	if err != nil {
		log.Fatalf("repo initialization error: %+v\n", err)
	}

	txAvailable := mongox.IsTransactionAvailable(conf.DB)

	gateways.Accounts = initAccounts(ctx, client, txAvailable, conf)
	cmsRepos := initCMSDB(ctx, client, txAvailable, conf)

	// File
	var fileRepo gateway.File
	privateBase := conf.Host
	if conf.GCS.BucketName != "" {
		log.Infof("file: GCS storage is used: %s", conf.GCS.BucketName)
		if conf.Asset_Public {
			fileRepo, err = gcp.NewFile(conf.GCS.BucketName, conf.AssetBaseURL, conf.GCS.PublicationCacheControl, conf.AssetUploadURLReplacement)
		} else {
			fileRepo, err = gcp.NewFileWithACL(conf.GCS.BucketName, conf.AssetBaseURL, privateBase, conf.GCS.PublicationCacheControl, conf.AssetUploadURLReplacement)
		}
		if err != nil {
			log.Fatalf("file: failed to init GCS storage: %s\n", err.Error())
		}
	} else {
		log.Infof("file: local storage is used")
		datafs := afero.NewBasePathFs(afero.NewOsFs(), "data")
		if conf.Asset_Public {
			fileRepo, err = fs.NewFile(datafs, conf.Host, conf.AssetUploadURLReplacement)
		} else {
			fileRepo, err = fs.NewFileWithACL(datafs, conf.AssetBaseURL, privateBase, conf.AssetUploadURLReplacement)
		}
	}
	if err != nil {
		log.Fatalf("file: init error: %+v", err)
	}
	gateways.File = fileRepo

	// CloudTasks
	if conf.Task.GCPProject != "" {
		conf.Task.GCSHost = conf.Host
		conf.Task.GCSBucket = conf.GCS.BucketName
		conf.Task.GCSPublic = conf.Asset_Public
		taskRunner, err := gcp.NewTaskRunner(ctx, &conf.Task)
		if err != nil {
			log.Fatalf("task runner: gcp init error: %+v", err)
		}
		gateways.TaskRunner = taskRunner
		log.Infof("task runner: GCP is used")
	} else {
		log.Infof("task runner: not used")
	}

	// Policy Checker - configurable via environment
	var policyChecker gateway.PolicyChecker
	switch conf.Policy_Checker.Type {
	case "http":
		if conf.Policy_Checker.Endpoint == "" {
			log.Fatalf("policy checker HTTP endpoint is required")
		}
		policyChecker = policy.NewHTTPPolicyChecker(
			conf.Policy_Checker.Endpoint,
			conf.Policy_Checker.Token,
			conf.Policy_Checker.Timeout,
		)
		log.Infof("policy checker: using HTTP checker with endpoint: %s", conf.Policy_Checker.Endpoint)
	case "permissive":
		fallthrough
	default:
		policyChecker = policy.NewPermissiveChecker()
		log.Infof("policy checker: using permissive checker (OSS mode)")
	}
	gateways.PolicyChecker = policyChecker

	if conf.Account_Api.Enabled && conf.Account_Api.Host != "" && conf.Account_Api.Check_Permission {
		timeout := conf.Account_Api.Timeout
		if timeout == 0 {
			timeout = 30 // Default 30 seconds
		}
		gateways.Authorization = account.NewAuthorization(conf.Account_Api.Host, timeout, NewDynamicAuthTransport())
		log.Infof("accounts api: permission checks via %s (timeout: %ds)", conf.Account_Api.Host, timeout)
	}

	// Job PubSub - In-memory pub/sub for job progress notifications
	gateways.JobPubSub = memory.NewJobPubSub()
	log.Infof("job pubsub: in-memory pub/sub initialized")

	return cmsRepos, gateways
}

func NewLogMonitor() *event.CommandMonitor {
	return &event.CommandMonitor{
		Started: func(_ context.Context, evt *event.CommandStartedEvent) {
			log.Debugf(evt.Command.String())
		},
		Succeeded: nil,
		Failed:    nil,
	}
}

func combineMonitors(a, b *event.CommandMonitor) *event.CommandMonitor {
	return &event.CommandMonitor{
		Started: func(ctx context.Context, evt *event.CommandStartedEvent) {
			if a.Started != nil {
				a.Started(ctx, evt)
			}
			if b.Started != nil {
				b.Started(ctx, evt)
			}
		},
		Succeeded: func(ctx context.Context, evt *event.CommandSucceededEvent) {
			if a.Succeeded != nil {
				a.Succeeded(ctx, evt)
			}
			if b.Succeeded != nil {
				b.Succeeded(ctx, evt)
			}
		},
		Failed: func(ctx context.Context, evt *event.CommandFailedEvent) {
			if a.Failed != nil {
				a.Failed(ctx, evt)
			}
			if b.Failed != nil {
				b.Failed(ctx, evt)
			}
		},
	}
}
