package workspace

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/stretchr/testify/assert"
)

func testWorkspace() (*Workspace, UserID, UserID, IntegrationID) {
	owner, reader := id.NewUserID(), id.NewUserID()
	iid := id.NewIntegrationID()
	w := New().NewID().Name("ws").Alias("alias").Personal(true).
		Users(map[UserID]UserMember{owner: {Role: RoleOwner}, reader: {Role: RoleReader, Host: "h"}}).
		Integrations(map[IntegrationID]IntegrationMember{iid: {Role: RoleWriter, Active: true, InvitedBy: owner}}).
		MustBuild()
	return w, owner, reader, iid
}

func TestBuilder(t *testing.T) {
	t.Parallel()

	w, owner, reader, iid := testWorkspace()
	assert.Equal(t, "ws", w.Name())
	assert.Equal(t, "alias", w.Alias())
	assert.True(t, w.IsPersonal())
	assert.Len(t, w.Users(), 2)
	assert.Equal(t, UserMember{Role: RoleReader, Host: "h"}, w.Users()[reader])
	assert.Equal(t, IntegrationMember{Role: RoleWriter, Active: true, InvitedBy: owner}, w.Integrations()[iid])

	// the getters return copies
	w.Users()[id.NewUserID()] = UserMember{}
	assert.Len(t, w.Users(), 2)

	empty, err := New().NewID().Build()
	assert.NoError(t, err)
	assert.NotNil(t, empty.Users())
	assert.NotNil(t, empty.Integrations())

	_, err = New().Build()
	assert.ErrorIs(t, err, ErrInvalidID)
}

func TestWorkspace_Members(t *testing.T) {
	t.Parallel()

	w, owner, reader, iid := testWorkspace()
	stranger := id.NewUserID()

	assert.True(t, w.HasUser(owner))
	assert.False(t, w.HasUser(stranger))
	assert.True(t, w.HasIntegration(iid))
	assert.False(t, w.HasIntegration(id.NewIntegrationID()))

	m, ok := w.User(reader)
	assert.True(t, ok)
	assert.Equal(t, RoleReader, m.Role)
	_, ok = w.Integration(id.NewIntegrationID())
	assert.False(t, ok)

	assert.True(t, w.IsOwnerOrMaintainer(owner))
	assert.False(t, w.IsOwnerOrMaintainer(reader))
	assert.False(t, w.IsOwnerOrMaintainer(stranger))

	assert.Equal(t, IntegrationIDList{iid}, w.IntegrationIDs())
	assert.ElementsMatch(t, []UserID{owner, reader}, w.UserIDs())
}

func TestWorkspace_Clone(t *testing.T) {
	t.Parallel()

	assert.Nil(t, (*Workspace)(nil).Clone())
	w, _, _, _ := testWorkspace()
	c := w.Clone()
	assert.Equal(t, w, c)
	assert.NotSame(t, w, c)
}

func TestList(t *testing.T) {
	t.Parallel()

	w1, owner, reader, iid := testWorkspace()
	w2 := New().NewID().Users(map[UserID]UserMember{reader: {Role: RoleOwner}}).MustBuild()
	l := List{w1, nil, w2}

	assert.Equal(t, IDList{w1.ID(), w2.ID()}, l.IDs())
	assert.Equal(t, List{w1}, l.FilterByUserRole(owner, RoleOwner))
	assert.Equal(t, List{w2}, l.FilterByUserRole(reader, RoleOwner))
	assert.Equal(t, List{w1}, l.FilterByUserRole(reader, RoleReader))
	assert.Empty(t, l.FilterByUserRole(owner, RoleReader))
	assert.Equal(t, List{w1}, l.FilterByIntegrationRole(iid, RoleWriter))
	assert.Empty(t, l.FilterByIntegrationRole(iid, RoleOwner))
	assert.Equal(t, l, l.Clone())
	assert.Nil(t, List(nil).Clone())
}

func TestIDOrAlias(t *testing.T) {
	t.Parallel()

	wid := NewID()
	tests := []struct {
		name      string
		in        IDOrAlias
		wantID    *ID
		wantAlias *string
	}{
		{name: "id", in: IDOrAlias(wid.String()), wantID: &wid},
		{name: "alias", in: "my-workspace", wantAlias: new("my-workspace")},
		{name: "empty", in: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.wantID, tt.in.ID())
			assert.Equal(t, tt.wantAlias, tt.in.Alias())
		})
	}
}

func TestRole_Valid(t *testing.T) {
	t.Parallel()

	for _, r := range []Role{RoleOwner, RoleMaintainer, RoleWriter, RoleReader} {
		assert.True(t, r.Valid())
	}
	assert.False(t, Role("").Valid())
	assert.False(t, Role("admin").Valid())
}
