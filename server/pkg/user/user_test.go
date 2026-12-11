package user

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestBuilder(t *testing.T) {
	t.Parallel()

	uid := NewID()
	wid := id.NewWorkspaceID()
	auths := []string{"auth0"}
	u, err := New().ID(uid).Name("n").Email("e@example.com").Host("h").Workspace(wid).
		Lang(language.Japanese).Theme(ThemeDark).PhotoURL("p").Auths(auths).Build()
	assert.NoError(t, err)
	assert.Equal(t, uid, u.ID())
	assert.Equal(t, "n", u.Name())
	assert.Equal(t, "e@example.com", u.Email())
	assert.Equal(t, "h", u.Host())
	assert.Equal(t, wid, u.Workspace())
	assert.Equal(t, language.Japanese, u.Lang())
	assert.Equal(t, ThemeDark, u.Theme())
	assert.Equal(t, "p", u.PhotoURL())
	assert.Equal(t, auths, u.Auths())

	// the builder and the getter copy auths
	auths[0] = "changed"
	u.Auths()[0] = "changed"
	assert.Equal(t, []string{"auth0"}, u.Auths())

	_, err = New().Name("no id").Build()
	assert.ErrorIs(t, err, ErrInvalidID)
	assert.Panics(t, func() { New().MustBuild() })
}

func TestUser_Clone(t *testing.T) {
	t.Parallel()

	assert.Nil(t, (*User)(nil).Clone())
	u := New().NewID().Name("n").Auths([]string{"a"}).MustBuild()
	c := u.Clone()
	assert.Equal(t, u, c)
	assert.NotSame(t, u, c)
}

func TestList(t *testing.T) {
	t.Parallel()

	u1, u2 := New().NewID().MustBuild(), New().NewID().MustBuild()
	l := List{u1, nil, u2}
	assert.Equal(t, IDList{u1.ID(), u2.ID()}, l.IDs())
	assert.Equal(t, l, l.Clone())
	assert.Nil(t, List(nil).Clone())
}

func TestThemeFrom(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want Theme
	}{
		{in: "dark", want: ThemeDark},
		{in: "LIGHT", want: ThemeLight},
		{in: "", want: ThemeDefault},
		{in: "other", want: ThemeDefault},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, ThemeFrom(tt.in))
		})
	}
}
