package user

import (
	"slices"

	"golang.org/x/text/language"
)

// User is the part of an accounts user that CMS uses.
// Email is empty when the account system does not reveal it to the caller.
type User struct {
	id        ID
	name      string
	email     string
	host      string
	workspace WorkspaceID
	lang      language.Tag
	theme     Theme
	photoURL  string
	auths     []string
}

func (u *User) ID() ID {
	return u.id
}

func (u *User) Name() string {
	return u.name
}

func (u *User) Email() string {
	return u.email
}

// Host is the account host the user belongs to; empty for local users.
func (u *User) Host() string {
	return u.host
}

// Workspace is the user's personal workspace.
func (u *User) Workspace() WorkspaceID {
	return u.workspace
}

func (u *User) Lang() language.Tag {
	return u.lang
}

func (u *User) Theme() Theme {
	return u.theme
}

func (u *User) PhotoURL() string {
	return u.photoURL
}

// Auths lists the providers of the user's auth methods.
func (u *User) Auths() []string {
	return slices.Clone(u.auths)
}

func (u *User) Clone() *User {
	if u == nil {
		return nil
	}
	c := *u
	c.auths = slices.Clone(u.auths)
	return &c
}
