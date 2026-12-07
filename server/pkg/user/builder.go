package user

import (
	"slices"

	"golang.org/x/text/language"
)

type Builder struct {
	u *User
}

func New() *Builder {
	return &Builder{u: &User{}}
}

func (b *Builder) Build() (*User, error) {
	if b.u.id.IsNil() {
		return nil, ErrInvalidID
	}
	return b.u, nil
}

func (b *Builder) MustBuild() *User {
	u, err := b.Build()
	if err != nil {
		panic(err)
	}
	return u
}

func (b *Builder) ID(id ID) *Builder {
	b.u.id = id
	return b
}

func (b *Builder) NewID() *Builder {
	b.u.id = NewID()
	return b
}

func (b *Builder) Name(name string) *Builder {
	b.u.name = name
	return b
}

func (b *Builder) Email(email string) *Builder {
	b.u.email = email
	return b
}

func (b *Builder) Host(host string) *Builder {
	b.u.host = host
	return b
}

func (b *Builder) Workspace(w WorkspaceID) *Builder {
	b.u.workspace = w
	return b
}

func (b *Builder) Lang(l language.Tag) *Builder {
	b.u.lang = l
	return b
}

func (b *Builder) Theme(t Theme) *Builder {
	b.u.theme = t
	return b
}

func (b *Builder) PhotoURL(url string) *Builder {
	b.u.photoURL = url
	return b
}

func (b *Builder) Auths(providers []string) *Builder {
	b.u.auths = slices.Clone(providers)
	return b
}
