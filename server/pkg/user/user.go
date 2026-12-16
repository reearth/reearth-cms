package user

import (
	"golang.org/x/text/language"
)

// User is the part of an accounts user that CMS uses.
// Email is empty when the account system does not reveal it to the caller.
type User struct {
	id        ID
	name      string
	email     string
	workspace WorkspaceID
	lang      language.Tag
	theme     Theme
	photoURL  string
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

func (u *User) Clone() *User {
	if u == nil {
		return nil
	}
	c := *u
	return &c
}
