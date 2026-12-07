package account

import (
	"fmt"

	"github.com/reearth/reearthx/idx"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/account/accountdomain"
	xuser "github.com/reearth/reearthx/account/accountdomain/user"
	xworkspace "github.com/reearth/reearthx/account/accountdomain/workspace"
	"github.com/reearth/reearthx/account/accountusecase"
	"github.com/samber/lo"
)

// Conversions between the reearthx account model and the CMS model. The IDs
// share their ULIDs, so they convert without parsing.

// convertID re-types an ID as another ID kind with the same ULID.
func convertID[To, From idx.Type](i idx.ID[From]) idx.ID[To] {
	return idx.ID[To](i)
}

// convertIDRef is convertID for a nullable ID.
func convertIDRef[To, From idx.Type](i *idx.ID[From]) *idx.ID[To] {
	if i == nil {
		return nil
	}
	return new(convertID[To](*i))
}

// convertIDList is convertID for a list of IDs. A nil list stays nil.
func convertIDList[To, From idx.Type](l idx.List[From]) idx.List[To] {
	if l == nil {
		return nil
	}
	res := make(idx.List[To], len(l))
	for i, v := range l {
		res[i] = convertID[To](v)
	}
	return res
}

func xUserID(i user.ID) accountdomain.UserID {
	return convertID[accountdomain.User](i)
}

func xUserIDs(l user.IDList) accountdomain.UserIDList {
	return convertIDList[accountdomain.User](l)
}

func xWorkspaceID(i workspace.ID) accountdomain.WorkspaceID {
	return convertID[accountdomain.Workspace](i)
}

func xWorkspaceIDs(l workspace.IDList) accountdomain.WorkspaceIDList {
	return convertIDList[accountdomain.Workspace](l)
}

func xIntegrationID(i workspace.IntegrationID) accountdomain.IntegrationID {
	return convertID[accountdomain.Integration](i)
}

func xIntegrationIDs(l workspace.IntegrationIDList) accountdomain.IntegrationIDList {
	return convertIDList[accountdomain.Integration](l)
}

func xTheme(t *user.Theme) *xuser.Theme {
	if t == nil {
		return nil
	}
	return new(xuser.Theme(*t))
}

// xOperator converts the account side of a CMS operator.
func xOperator(op *usecase.Operator) *accountusecase.Operator {
	if op == nil || op.AcOperator == nil {
		return nil
	}
	o := op.AcOperator
	return &accountusecase.Operator{
		User:                   convertIDRef[accountdomain.User](o.User),
		ReadableWorkspaces:     xWorkspaceIDs(o.ReadableWorkspaces),
		WritableWorkspaces:     xWorkspaceIDs(o.WritableWorkspaces),
		MaintainableWorkspaces: xWorkspaceIDs(o.MaintainableWorkspaces),
		OwningWorkspaces:       xWorkspaceIDs(o.OwningWorkspaces),
	}
}

// ToUser converts a reearthx user to a CMS user.
func ToUser(u *xuser.User) *user.User {
	if u == nil {
		return nil
	}
	b := user.New().
		ID(convertID[id.User](u.ID())).
		Name(u.Name()).
		Email(u.Email()).
		Host(u.Host()).
		Workspace(convertID[id.Workspace](u.Workspace())).
		Auths(lo.Map(u.Auths(), func(a xuser.Auth, _ int) string { return a.Provider }))
	if md := u.Metadata(); md != nil {
		b = b.Lang(md.Lang()).Theme(user.Theme(md.Theme())).PhotoURL(md.PhotoURL())
	}
	return b.MustBuild()
}

func toUsers(l xuser.List) user.List {
	return lo.Map(l, func(u *xuser.User, _ int) *user.User { return ToUser(u) })
}

func simpleToUser(u *xuser.Simple) *user.User {
	if u == nil {
		return nil
	}
	return user.New().
		ID(convertID[id.User](u.ID)).
		Name(u.Name).
		Email(u.Email).
		Host(u.Host).
		MustBuild()
}

func toWorkspace(w *xworkspace.Workspace) *workspace.Workspace {
	if w == nil {
		return nil
	}
	users := map[workspace.UserID]workspace.UserMember{}
	for uid, m := range w.Members().Users() {
		users[convertID[id.User](uid)] = workspace.UserMember{Role: workspace.Role(m.Role), Host: m.Host}
	}
	integrations := map[workspace.IntegrationID]workspace.IntegrationMember{}
	for iid, m := range w.Members().Integrations() {
		integrations[convertID[id.Integration](iid)] = workspace.IntegrationMember{
			Role:      workspace.Role(m.Role),
			Active:    !m.Disabled,
			InvitedBy: convertID[id.User](m.InvitedBy),
		}
	}
	return workspace.New().
		ID(convertID[id.Workspace](w.ID())).
		Name(w.Name()).
		Alias(w.Alias()).
		Personal(w.IsPersonal()).
		Users(users).
		Integrations(integrations).
		MustBuild()
}

func toWorkspaces(l xworkspace.List) workspace.List {
	return lo.Map(l, func(w *xworkspace.Workspace, _ int) *workspace.Workspace { return toWorkspace(w) })
}

// FromUser converts a CMS user for the reearthx repositories. The reearthx
// model needs an email and auth subs, which the CMS user may not carry: an
// empty email becomes a reserved .invalid address, and each auth provider p
// gets the sub "p|<user id>".
func FromUser(u *user.User) (*xuser.User, error) {
	if u == nil {
		return nil, nil
	}
	email := u.Email()
	if email == "" {
		email = fmt.Sprintf("%s@example.invalid", u.ID())
	}
	md := xuser.NewMetadata()
	md.SetLang(u.Lang())
	md.SetTheme(xuser.Theme(u.Theme()))
	md.SetPhotoURL(u.PhotoURL())
	b := xuser.New().
		ID(xUserID(u.ID())).
		Name(u.Name()).
		Email(email).
		Auths(lo.Map(u.Auths(), func(p string, _ int) xuser.Auth {
			return xuser.Auth{Provider: p, Sub: p + "|" + u.ID().String()}
		})).
		Metadata(md)
	if !u.Workspace().IsEmpty() {
		b = b.Workspace(xWorkspaceID(u.Workspace()))
	}
	res, err := b.Build()
	if err != nil {
		return nil, err
	}
	if h := u.Host(); h != "" {
		res = res.WithHost(h)
	}
	return res, nil
}

// FromWorkspace converts a CMS workspace for the reearthx repositories.
func FromWorkspace(w *workspace.Workspace) (*xworkspace.Workspace, error) {
	if w == nil {
		return nil, nil
	}
	users := map[accountdomain.UserID]xworkspace.Member{}
	for uid, m := range w.Users() {
		users[xUserID(uid)] = xworkspace.Member{Role: xworkspace.Role(m.Role), Host: m.Host}
	}
	integrations := map[accountdomain.IntegrationID]xworkspace.Member{}
	for iid, m := range w.Integrations() {
		integrations[xIntegrationID(iid)] = xworkspace.Member{
			Role:      xworkspace.Role(m.Role),
			Disabled:  !m.Active,
			InvitedBy: xUserID(m.InvitedBy),
		}
	}
	return xworkspace.New().
		ID(xWorkspaceID(w.ID())).
		Name(w.Name()).
		Alias(w.Alias()).
		Personal(w.IsPersonal()).
		Members(users).
		Integrations(integrations).
		Build()
}

// wrap converts the result of a reearthx call that returns one value.
func wrap[X, C any](conv func(X) C) func(X, error) (C, error) {
	return func(x X, err error) (C, error) {
		if err != nil {
			var zero C
			return zero, err
		}
		return conv(x), nil
	}
}
