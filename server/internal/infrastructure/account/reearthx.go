package account

import (
	"context"
	"errors"
	"strings"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/account/accountdomain"
	xuser "github.com/reearth/reearthx/account/accountdomain/user"
	xworkspace "github.com/reearth/reearthx/account/accountdomain/workspace"
	"github.com/reearth/reearthx/account/accountusecase"
	xgateway "github.com/reearth/reearthx/account/accountusecase/accountgateway"
	"github.com/reearth/reearthx/account/accountusecase/accountinteractor"
	"github.com/reearth/reearthx/account/accountusecase/accountinterfaces"
	xrepo "github.com/reearth/reearthx/account/accountusecase/accountrepo"
	"github.com/reearth/reearthx/mailer"
	"github.com/reearth/reearthx/rerror"
	"github.com/samber/lo"
)

type ReearthxConfig struct {
	SignupSecret    string
	AuthSrvUIDomain string
	Mailer          mailer.Mailer
}

type reearthxAccount struct {
	repos    *xrepo.Container
	gateways *xgateway.Container
	config   ReearthxConfig
}

// NewReearthx returns the account port backed by the reearthx account usecases
// and repositories.
func NewReearthx(repos *xrepo.Container, gateways *xgateway.Container, config ReearthxConfig) gateway.Account {
	return &reearthxAccount{repos: repos, gateways: gateways, config: config}
}

func (a *reearthxAccount) filtered(op *accountusecase.Operator) *xrepo.Container {
	if op == nil {
		return a.repos
	}
	return a.repos.Filtered(xrepo.WorkspaceFilterFromOperator(op))
}

func (a *reearthxAccount) users(op *accountusecase.Operator) accountinterfaces.User {
	r := a.filtered(op)
	return accountinteractor.NewMultiUser(r, a.gateways, a.config.SignupSecret, a.config.AuthSrvUIDomain, r.Users)
}

func (a *reearthxAccount) workspaces(op *accountusecase.Operator) accountinterfaces.Workspace {
	return accountinteractor.NewWorkspace(a.filtered(op), nil)
}

var (
	userResult      = wrap(ToUser)
	workspaceResult = wrap(toWorkspace)
)

// --- users

func (a *reearthxAccount) FindMe(ctx context.Context) (*user.User, error) {
	if ai := adapter.GetAuthInfo(ctx); ai != nil && ai.Sub != "" {
		u, err := a.FindUserBySub(ctx, ai.Sub)
		if errors.Is(err, rerror.ErrNotFound) {
			// A signed-in user who has not signed up yet.
			return nil, nil
		}
		return u, err
	}
	// No token, e.g. the debug user header: reload the user the auth middleware attached.
	if u := adapter.User(ctx); u != nil {
		return a.FindUserByID(ctx, u.ID())
	}
	return nil, rerror.ErrNotFound
}

func (a *reearthxAccount) FindUserByID(ctx context.Context, uid user.ID) (*user.User, error) {
	return userResult(a.repos.User.FindByID(ctx, xUserID(uid)))
}

func (a *reearthxAccount) FindUserBySub(ctx context.Context, sub string) (*user.User, error) {
	u, err := a.users(nil).FetchBySub(ctx, sub)
	if err != nil {
		return nil, err
	}
	// The reearthx usecase returns no user and no error when no user database has the sub.
	if u == nil {
		return nil, rerror.ErrNotFound
	}
	return ToUser(u), nil
}

func (a *reearthxAccount) FindUsersByIDs(ctx context.Context, ids user.IDList) (user.List, error) {
	return wrap(toUsers)(a.users(nil).FetchByID(ctx, xUserIDs(ids)))
}

func (a *reearthxAccount) SearchUsers(ctx context.Context, keyword string) (user.List, error) {
	res, err := a.users(nil).SearchUser(ctx, keyword)
	if err != nil {
		return nil, err
	}
	if strings.Contains(keyword, "@") {
		res = lo.Filter(res, func(u *xuser.Simple, _ int) bool {
			return u != nil && strings.EqualFold(u.Email, keyword)
		})
	}
	return lo.Map(res, func(u *xuser.Simple, _ int) *user.User { return simpleToUser(u) }), nil
}

func (a *reearthxAccount) Signup(ctx context.Context, p gateway.SignupParam) (*user.User, error) {
	return userResult(a.users(nil).Signup(ctx, accountinterfaces.SignupParam{
		Email:       p.Email,
		Name:        p.Name,
		Password:    p.Password,
		Secret:      p.Secret,
		Lang:        p.Lang,
		Theme:       xTheme(p.Theme),
		UserID:      convertIDRef[accountdomain.User](p.UserID),
		WorkspaceID: convertIDRef[accountdomain.Workspace](p.WorkspaceID),
	}))
}

func (a *reearthxAccount) SignupOIDC(ctx context.Context, p gateway.SignupOIDCParam) (*user.User, error) {
	return userResult(a.users(nil).SignupOIDC(ctx, accountinterfaces.SignupOIDCParam{
		Sub:    p.Sub,
		Email:  p.Email,
		Name:   p.Name,
		Secret: p.Secret,
		User: accountinterfaces.SignupUserParam{
			UserID:      convertIDRef[accountdomain.User](p.UserID),
			Lang:        p.Lang,
			WorkspaceID: convertIDRef[accountdomain.Workspace](p.WorkspaceID),
		},
	}))
}

func (a *reearthxAccount) UpdateMe(ctx context.Context, p gateway.UpdateMeParam, op *usecase.Operator) (*user.User, error) {
	aop := xOperator(op)
	return userResult(a.users(aop).UpdateMe(ctx, accountinterfaces.UpdateMeParam{
		Name:                 p.Name,
		Email:                p.Email,
		Lang:                 p.Lang,
		Theme:                xTheme(p.Theme),
		Password:             p.Password,
		PasswordConfirmation: p.PasswordConfirmation,
	}, aop))
}

func (a *reearthxAccount) RemoveMyAuth(ctx context.Context, provider string, op *usecase.Operator) (*user.User, error) {
	aop := xOperator(op)
	return userResult(a.users(aop).RemoveMyAuth(ctx, provider, aop))
}

func (a *reearthxAccount) DeleteMe(ctx context.Context, uid user.ID, op *usecase.Operator) error {
	aop := xOperator(op)
	return a.users(aop).DeleteMe(ctx, xUserID(uid), aop)
}

// --- workspaces

func (a *reearthxAccount) FindWorkspacesByIDs(ctx context.Context, ids workspace.IDList) (workspace.List, error) {
	return wrap(toWorkspaces)(a.repos.Workspace.FindByIDs(ctx, xWorkspaceIDs(ids)))
}

func (a *reearthxAccount) FindWorkspaceByID(ctx context.Context, wid workspace.ID) (*workspace.Workspace, error) {
	return workspaceResult(a.repos.Workspace.FindByID(ctx, xWorkspaceID(wid)))
}

func (a *reearthxAccount) FindWorkspaceByIDOrAlias(ctx context.Context, idOrAlias workspace.IDOrAlias) (*workspace.Workspace, error) {
	return workspaceResult(a.repos.Workspace.FindByIDOrAlias(ctx, xworkspace.IDOrAlias(idOrAlias)))
}

func (a *reearthxAccount) FindWorkspacesByUser(ctx context.Context, uid user.ID) (workspace.List, error) {
	return wrap(toWorkspaces)(a.repos.Workspace.FindByUser(ctx, xUserID(uid)))
}

func (a *reearthxAccount) FindWorkspacesByIntegration(ctx context.Context, iid workspace.IntegrationID) (workspace.List, error) {
	ws, err := a.repos.Workspace.FindByIntegration(ctx, xIntegrationID(iid))
	// The reearthx memory repo returns ErrNotFound for no workspaces; the Mongo repo returns an empty list.
	if errors.Is(err, rerror.ErrNotFound) {
		return workspace.List{}, nil
	}
	if err != nil {
		return nil, err
	}
	return toWorkspaces(ws), nil
}

func (a *reearthxAccount) CreateWorkspace(ctx context.Context, name string, owner user.ID, alias *string, op *usecase.Operator) (*workspace.Workspace, error) {
	aop := xOperator(op)
	return workspaceResult(a.workspaces(aop).Create(ctx, name, xUserID(owner), alias, aop))
}

func (a *reearthxAccount) UpdateWorkspace(ctx context.Context, wid workspace.ID, name string, alias *string, op *usecase.Operator) (*workspace.Workspace, error) {
	aop := xOperator(op)
	return workspaceResult(a.workspaces(aop).Update(ctx, xWorkspaceID(wid), name, alias, aop))
}

func (a *reearthxAccount) DeleteWorkspace(ctx context.Context, wid workspace.ID, op *usecase.Operator) error {
	aop := xOperator(op)
	return a.workspaces(aop).Remove(ctx, xWorkspaceID(wid), aop)
}

func (a *reearthxAccount) AddUserMembers(ctx context.Context, wid workspace.ID, users map[user.ID]workspace.Role, op *usecase.Operator) (*workspace.Workspace, error) {
	aop := xOperator(op)
	xusers := make(map[accountdomain.UserID]xworkspace.Role, len(users))
	for uid, role := range users {
		xusers[xUserID(uid)] = xworkspace.Role(role)
	}
	return workspaceResult(a.workspaces(aop).AddUserMember(ctx, xWorkspaceID(wid), xusers, aop))
}

func (a *reearthxAccount) UpdateUserMember(ctx context.Context, wid workspace.ID, uid user.ID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error) {
	aop := xOperator(op)
	return workspaceResult(a.workspaces(aop).UpdateUserMember(ctx, xWorkspaceID(wid), xUserID(uid), xworkspace.Role(role), aop))
}

func (a *reearthxAccount) RemoveUserMembers(ctx context.Context, wid workspace.ID, uids user.IDList, op *usecase.Operator) (*workspace.Workspace, error) {
	aop := xOperator(op)
	return workspaceResult(a.workspaces(aop).RemoveMultipleUserMembers(ctx, xWorkspaceID(wid), xUserIDs(uids), aop))
}

func (a *reearthxAccount) AddIntegrationMember(ctx context.Context, wid workspace.ID, iid workspace.IntegrationID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error) {
	aop := xOperator(op)
	return workspaceResult(a.workspaces(aop).AddIntegrationMember(ctx, xWorkspaceID(wid), xIntegrationID(iid), xworkspace.Role(role), aop))
}

func (a *reearthxAccount) UpdateIntegrationMember(ctx context.Context, wid workspace.ID, iid workspace.IntegrationID, role workspace.Role, op *usecase.Operator) (*workspace.Workspace, error) {
	aop := xOperator(op)
	return workspaceResult(a.workspaces(aop).UpdateIntegration(ctx, xWorkspaceID(wid), xIntegrationID(iid), xworkspace.Role(role), aop))
}

func (a *reearthxAccount) RemoveIntegrationMembers(ctx context.Context, wid workspace.ID, iids workspace.IntegrationIDList, op *usecase.Operator) (*workspace.Workspace, error) {
	aop := xOperator(op)
	// The single-integration usecase keeps its own error messages.
	if len(iids) == 1 {
		return workspaceResult(a.workspaces(aop).RemoveIntegration(ctx, xWorkspaceID(wid), xIntegrationID(iids[0]), aop))
	}
	return workspaceResult(a.workspaces(aop).RemoveIntegrations(ctx, xWorkspaceID(wid), xIntegrationIDs(iids), aop))
}

func (a *reearthxAccount) RemoveIntegrationsFromAllWorkspaces(ctx context.Context, iids workspace.IntegrationIDList) error {
	if len(iids) == 0 {
		return nil
	}
	xiids := xIntegrationIDs(iids)
	ws, err := a.repos.Workspace.FindByIntegrations(ctx, xiids)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return nil
		}
		return err
	}
	for _, w := range ws {
		for _, iid := range xiids {
			if !w.Members().HasIntegration(iid) {
				continue
			}
			if err := w.Members().DeleteIntegration(iid); err != nil {
				return err
			}
		}
	}
	return a.repos.Workspace.SaveAll(ctx, ws)
}
