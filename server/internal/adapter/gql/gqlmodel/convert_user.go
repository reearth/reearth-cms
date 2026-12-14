package gqlmodel

import (
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/samber/lo"
)

func ToUser(u *user.User) *User {
	if u == nil {
		return nil
	}

	return &User{
		ID:   IDFrom(u.ID()),
		Name: u.Name(),
		Host: lo.EmptyableToPtr(u.Host()),
	}
}

func ToMe(u *user.User) *Me {
	if u == nil {
		return nil
	}

	return &Me{
		ID:                IDFrom(u.ID()),
		Name:              u.Name(),
		Email:             u.Email(),
		Lang:              u.Lang(),
		Host:              lo.EmptyableToPtr(u.Host()),
		Theme:             Theme(u.Theme()),
		MyWorkspaceID:     IDFrom(u.Workspace()),
		Auths:             u.Auths(),
		ProfilePictureURL: new(u.PhotoURL()),
	}
}

func ToTheme(t *Theme) *user.Theme {
	if t == nil {
		return nil
	}

	th := user.ThemeDefault
	switch *t {
	case ThemeDark:
		th = user.ThemeDark
	case ThemeLight:
		th = user.ThemeLight
	}
	return &th
}

func ToWorkspace(t *workspace.Workspace) *Workspace {
	if t == nil {
		return nil
	}

	usersMap := t.Users()
	integrationsMap := t.Integrations()
	members := make([]WorkspaceMember, 0, len(usersMap)+len(integrationsMap))
	for u, m := range usersMap {
		members = append(members, &WorkspaceUserMember{
			UserID: IDFrom(u),
			Role:   ToRole(m.Role),
			Host:   lo.EmptyableToPtr(m.Host),
		})
	}
	for i, m := range integrationsMap {
		members = append(members, &WorkspaceIntegrationMember{
			IntegrationID: IDFrom(i),
			Role:          ToRole(m.Role),
			Active:        m.Active,
			InvitedByID:   IDFrom(m.InvitedBy),
			InvitedBy:     nil,
			Integration:   nil,
		})
	}

	return &Workspace{
		ID:       IDFrom(t.ID()),
		Name:     t.Name(),
		Alias:    new(t.Alias()),
		Personal: t.IsPersonal(),
		Members:  members,
	}
}

func FromRole(r Role) workspace.Role {
	switch r {
	case RoleReader:
		return workspace.RoleReader
	case RoleWriter:
		return workspace.RoleWriter
	case RoleMaintainer:
		return workspace.RoleMaintainer
	case RoleOwner:
		return workspace.RoleOwner
	}
	return workspace.Role("")
}

// FromRoles keeps nil as nil: a nil list means the field was not sent, and an
// empty list would clear the roles it is assigned to.
func FromRoles(rs []Role) []workspace.Role {
	if rs == nil {
		return nil
	}
	return lo.Map(rs, func(r Role, _ int) workspace.Role { return FromRole(r) })
}

func ToRole(r workspace.Role) Role {
	switch r {
	case workspace.RoleReader:
		return RoleReader
	case workspace.RoleWriter:
		return RoleWriter
	case workspace.RoleMaintainer:
		return RoleMaintainer
	case workspace.RoleOwner:
		return RoleOwner
	}
	return Role("")
}
