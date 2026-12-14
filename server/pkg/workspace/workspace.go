package workspace

import (
	"maps"
	"slices"
)

// UserMember is a user's membership in a workspace.
type UserMember struct {
	Role Role
	// Host is the account host of the member; empty for local users.
	Host string
}

// IntegrationMember is an integration's membership in a workspace.
type IntegrationMember struct {
	Role      Role
	Active    bool
	InvitedBy UserID
}

// Workspace is the part of an accounts workspace that CMS uses.
type Workspace struct {
	id           ID
	name         string
	alias        string
	personal     bool
	users        map[UserID]UserMember
	integrations map[IntegrationID]IntegrationMember
}

func (w *Workspace) ID() ID {
	return w.id
}

func (w *Workspace) Name() string {
	return w.name
}

func (w *Workspace) Alias() string {
	return w.alias
}

func (w *Workspace) IsPersonal() bool {
	return w.personal
}

// Users returns a copy of the user members.
func (w *Workspace) Users() map[UserID]UserMember {
	return maps.Clone(w.users)
}

// Integrations returns a copy of the integration members.
func (w *Workspace) Integrations() map[IntegrationID]IntegrationMember {
	return maps.Clone(w.integrations)
}

func (w *Workspace) User(u UserID) (UserMember, bool) {
	m, ok := w.users[u]
	return m, ok
}

func (w *Workspace) Integration(i IntegrationID) (IntegrationMember, bool) {
	m, ok := w.integrations[i]
	return m, ok
}

func (w *Workspace) HasUser(u UserID) bool {
	_, ok := w.users[u]
	return ok
}

func (w *Workspace) HasIntegration(i IntegrationID) bool {
	_, ok := w.integrations[i]
	return ok
}

// UserIDs returns the user members' IDs, sorted.
func (w *Workspace) UserIDs() []UserID {
	return slices.SortedFunc(maps.Keys(w.users), func(a, b UserID) int { return a.Compare(b) })
}

// IntegrationIDs returns the integration members' IDs, sorted.
func (w *Workspace) IntegrationIDs() IntegrationIDList {
	return slices.SortedFunc(maps.Keys(w.integrations), func(a, b IntegrationID) int { return a.Compare(b) })
}

func (w *Workspace) IsOwnerOrMaintainer(u UserID) bool {
	m, ok := w.users[u]
	return ok && (m.Role == RoleOwner || m.Role == RoleMaintainer)
}

func (w *Workspace) Clone() *Workspace {
	if w == nil {
		return nil
	}
	c := *w
	c.users = maps.Clone(w.users)
	c.integrations = maps.Clone(w.integrations)
	return &c
}
