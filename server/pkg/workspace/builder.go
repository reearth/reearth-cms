package workspace

import "maps"

type Builder struct {
	w *Workspace
}

func New() *Builder {
	return &Builder{w: &Workspace{}}
}

func (b *Builder) Build() (*Workspace, error) {
	if b.w.id.IsNil() {
		return nil, ErrInvalidID
	}
	if b.w.users == nil {
		b.w.users = map[UserID]UserMember{}
	}
	if b.w.integrations == nil {
		b.w.integrations = map[IntegrationID]IntegrationMember{}
	}
	return b.w, nil
}

func (b *Builder) MustBuild() *Workspace {
	w, err := b.Build()
	if err != nil {
		panic(err)
	}
	return w
}

func (b *Builder) ID(id ID) *Builder {
	b.w.id = id
	return b
}

func (b *Builder) NewID() *Builder {
	b.w.id = NewID()
	return b
}

func (b *Builder) Name(name string) *Builder {
	b.w.name = name
	return b
}

func (b *Builder) Alias(alias string) *Builder {
	b.w.alias = alias
	return b
}

func (b *Builder) Personal(personal bool) *Builder {
	b.w.personal = personal
	return b
}

func (b *Builder) Users(users map[UserID]UserMember) *Builder {
	b.w.users = maps.Clone(users)
	return b
}

func (b *Builder) Integrations(integrations map[IntegrationID]IntegrationMember) *Builder {
	b.w.integrations = maps.Clone(integrations)
	return b
}
