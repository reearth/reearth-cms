package interactor

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/samber/lo"
)

// User and Workspace delegate to the gateway.Account port, so CMS does not
// depend on how accounts is reached (accounts API or accounts database).

type User struct {
	gateways *gateway.Container
}

func NewUser(g *gateway.Container) interfaces.User {
	return &User{gateways: g}
}

func (i *User) FindMe(ctx context.Context) (*user.User, error) {
	return i.gateways.Accounts.FindMe(ctx)
}

func (i *User) FetchByIDs(ctx context.Context, ids user.IDList) (user.List, error) {
	return i.gateways.Accounts.FindUsersByIDs(ctx, ids)
}

func (i *User) Signup(ctx context.Context, p interfaces.SignupParam) (*user.User, error) {
	return i.gateways.Accounts.Signup(ctx, p)
}

func (i *User) SignupOIDC(ctx context.Context, p interfaces.SignupOIDCParam) (*user.User, error) {
	return i.gateways.Accounts.SignupOIDC(ctx, p)
}

type Workspace struct {
	gateways *gateway.Container
}

func NewWorkspace(g *gateway.Container) interfaces.Workspace {
	return &Workspace{gateways: g}
}

func (i *Workspace) Fetch(ctx context.Context, ids workspace.IDList, op *usecase.Operator) (workspace.List, error) {
	res, err := i.gateways.Accounts.FindWorkspacesByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	return readableWorkspaces(res, op), nil
}

func (i *Workspace) FindByUser(ctx context.Context, uid user.ID, op *usecase.Operator) (workspace.List, error) {
	res, err := i.gateways.Accounts.FindWorkspacesByUser(ctx, uid)
	if err != nil {
		return nil, err
	}
	return readableWorkspaces(res, op), nil
}

func (i *Workspace) FindByIDOrAlias(ctx context.Context, idOrAlias workspace.IDOrAlias) (*workspace.Workspace, error) {
	return i.gateways.Accounts.FindWorkspaceByIDOrAlias(ctx, idOrAlias)
}

func (i *Workspace) AddIntegrationMember(ctx context.Context, id workspace.ID, iid workspace.IntegrationID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error) {
	return i.gateways.Accounts.AddIntegrationMember(ctx, id, iid, role, op)
}

func (i *Workspace) UpdateIntegrationMember(ctx context.Context, id workspace.ID, iid workspace.IntegrationID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error) {
	return i.gateways.Accounts.UpdateIntegrationMember(ctx, id, iid, role, op)
}

func (i *Workspace) RemoveIntegrationMembers(ctx context.Context, id workspace.ID, iids workspace.IntegrationIDList, op *usecase.Operator) (*workspace.Workspace, error) {
	return i.gateways.Accounts.RemoveIntegrationMembers(ctx, id, iids, op)
}

// readableWorkspaces keeps the workspaces op can read, as the reearthx usecase
// did. With no operator nothing is readable.
func readableWorkspaces(ws workspace.List, op *usecase.Operator) workspace.List {
	if op == nil || op.AcOperator == nil {
		return workspace.List{}
	}
	return lo.Filter(ws, func(w *workspace.Workspace, _ int) bool {
		return w != nil && op.AcOperator.IsReadableWorkspace(w.ID())
	})
}
