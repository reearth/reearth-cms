package interactor

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/account"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway/gatewaymock"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/asset"
	"github.com/reearth/reearth-cms/server/pkg/event"
	"github.com/reearth/reearth-cms/server/pkg/integration"
	"github.com/reearth/reearth-cms/server/pkg/operator"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/task"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestCommon_createEvent(t *testing.T) {
	now := util.Now()
	defer util.MockNow(now)()
	uID := user.NewID()
	a := asset.New().NewID().Thread(asset.NewThreadID().Ref()).
		Project(project.NewID()).Size(100).CreatedByUser(uID).NewUUID().MustBuild()
	wh := integration.NewWebhookBuilder().NewID().Name("aaa").
		Url(lo.Must(url.Parse("https://example.com"))).Active(true).
		Trigger(integration.WebhookTrigger{event.AssetCreate: true}).MustBuild()
	integration := integration.New().NewID().Developer(uID).Name("xxx").Webhook([]*integration.Webhook{wh}).MustBuild()
	ws := workspace.New().NewID().Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{
		integration.ID(): {Role: workspace.RoleOwner, Active: true, InvitedBy: uID},
	}).MustBuild()

	db := memory.New()
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	mRunner := gatewaymock.NewMockTaskRunner(mockCtrl)
	gw := withAccounts(&gateway.Container{
		TaskRunner: mRunner,
	})

	ctx := context.Background()
	lo.Must0(accounts(gw).SaveWorkspaces(ctx, ws))
	lo.Must0(db.Integration.Save(ctx, integration))
	mRunner.EXPECT().Run(ctx, gomock.Any()).Times(1).Return(nil)

	ev, err := createEvent(ctx, db, gw, Event{
		Workspace: ws.ID(),
		Type:      event.Type(event.AssetCreate),
		Object:    a,
		Operator:  operator.OperatorFromUser(uID),
	})
	assert.NoError(t, err)
	expectedEv := event.New[any]().ID(ev.ID()).Timestamp(now).Type(event.AssetCreate).Operator(operator.OperatorFromUser(uID)).Object(a).MustBuild()
	assert.Equal(t, expectedEv, ev)

	ev, err = createEvent(ctx, db, gw, Event{
		Workspace: ws.ID(),
		Type:      event.Type(event.AssetCreate),
		Object:    a,
		Operator:  operator.Operator{},
	})
	assert.ErrorIs(t, err, event.ErrInvalidID)
	assert.Nil(t, ev)
}

func TestCommon_webhook(t *testing.T) {
	now := time.Now()
	uID := user.NewID()
	a := asset.New().NewID().Thread(asset.NewThreadID().Ref()).NewUUID().
		Project(project.NewID()).Size(100).CreatedByUser(uID).
		MustBuild()
	wh := integration.NewWebhookBuilder().NewID().Name("aaa").
		Url(lo.Must(url.Parse("https://example.com"))).Active(true).
		Trigger(integration.WebhookTrigger{event.AssetCreate: true}).MustBuild()
	integration := integration.New().NewID().Developer(uID).Name("xxx").
		Webhook([]*integration.Webhook{wh}).MustBuild()
	ws := workspace.New().NewID().Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{
		integration.ID(): {Role: workspace.RoleOwner, Active: true, InvitedBy: uID},
	}).MustBuild()
	ev := event.New[any]().NewID().Timestamp(now).Type(event.AssetCreate).
		Operator(operator.OperatorFromUser(uID)).Object(a).MustBuild()

	db := memory.New()
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	mRunner := gatewaymock.NewMockTaskRunner(mockCtrl)
	gw := withAccounts(&gateway.Container{
		TaskRunner: mRunner,
	})

	ctx := context.Background()
	// no workspace
	err := webhook(ctx, db, gw, Event{Workspace: ws.ID()}, ev)
	assert.Error(t, err)

	lo.Must0(accounts(gw).SaveWorkspaces(ctx, ws))
	// no webhook call since no integration
	mRunner.EXPECT().Run(ctx, task.WebhookPayload{
		Webhook: wh,
		Event:   ev,
	}.Payload()).Times(0).Return(nil)
	err = webhook(ctx, db, gw, Event{Workspace: ws.ID()}, ev)
	assert.NoError(t, err)

	lo.Must0(db.Integration.Save(ctx, integration))
	mRunner.EXPECT().Run(ctx, task.WebhookPayload{
		Webhook: wh,
		Event:   ev,
	}.Payload()).Times(1).Return(nil)
	err = webhook(ctx, db, gw, Event{Workspace: ws.ID()}, ev)
	assert.NoError(t, err)
}

// In mock mode the integrations of the fixed user are implicit members of the
// workspace, so their webhooks are sent without any membership setup.
func TestCommon_webhook_MockAccounts(t *testing.T) {
	uID := account.MockUserID
	a := asset.New().NewID().Thread(asset.NewThreadID().Ref()).NewUUID().
		Project(project.NewID()).Size(100).CreatedByUser(uID).
		MustBuild()
	wh := integration.NewWebhookBuilder().NewID().Name("aaa").
		Url(lo.Must(url.Parse("https://example.com"))).Active(true).
		Trigger(integration.WebhookTrigger{event.AssetCreate: true}).MustBuild()
	i := integration.New().NewID().Developer(uID).Name("xxx").
		Webhook([]*integration.Webhook{wh}).MustBuild()
	ev := event.New[any]().NewID().Timestamp(time.Now()).Type(event.AssetCreate).
		Operator(operator.OperatorFromUser(uID)).Object(a).MustBuild()

	ctx := context.Background()
	db := memory.New()
	lo.Must0(db.Integration.Save(ctx, i))
	mockCtrl := gomock.NewController(t)
	mRunner := gatewaymock.NewMockTaskRunner(mockCtrl)
	gw := &gateway.Container{
		Accounts:   account.NewMock(db.Integration),
		TaskRunner: mRunner,
	}
	mRunner.EXPECT().Run(ctx, task.WebhookPayload{
		Webhook: wh,
		Event:   ev,
	}.Payload()).Times(1).Return(nil)

	err := webhook(ctx, db, gw, Event{Workspace: account.MockWorkspaceID}, ev)

	assert.NoError(t, err)
}

func TestNew(t *testing.T) {
	uc := New(nil, nil)
	assert.NotNil(t, uc)
	assert.Equal(t, interfaces.Container{
		Asset:             NewAsset(nil, nil),
		Workspace:         NewWorkspace(nil),
		User:              NewUser(nil),
		Item:              NewItem(nil, nil),
		View:              NewView(nil, nil),
		Project:           NewProject(nil, nil),
		Request:           NewRequest(nil, nil),
		Model:             NewModel(nil, nil),
		Schema:            NewSchema(nil, nil),
		Integration:       NewIntegration(nil, nil),
		Thread:            NewThread(nil, nil),
		Group:             NewGroup(nil, nil),
		WorkspaceSettings: NewWorkspaceSettings(nil, nil),
		Job:               NewJob(nil, nil),
	}, uc)
}
