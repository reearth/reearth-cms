package id

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAsset_Type(t *testing.T) {

	as := Asset{}
	assert.Equal(t, "asset", as.Type())

	co := Comment{}
	assert.Equal(t, "comment", co.Type())

	ev := Event{}
	assert.Equal(t, "event", ev.Type())

	fi := Field{}
	assert.Equal(t, "field", fi.Type())

	in := Integration{}
	assert.Equal(t, "integration", in.Type())

	it := Item{}
	assert.Equal(t, "item", it.Type())

	mo := Model{}
	assert.Equal(t, "model", mo.Type())

	pr := Project{}
	assert.Equal(t, "project", pr.Type())

	re := Request{}
	assert.Equal(t, "request", re.Type())

	sc := Schema{}
	assert.Equal(t, "schema", sc.Type())

	ta := Task{}
	assert.Equal(t, "task", ta.Type())

	th := Thread{}
	assert.Equal(t, "thread", th.Type())

	us := User{}
	assert.Equal(t, "user", us.Type())

	we := Webhook{}
	assert.Equal(t, "webhook", we.Type())

	wo := Workspace{}
	assert.Equal(t, "workspace", wo.Type())

	r := Resource{}
	assert.Equal(t, "resource", r.Type())

	v := View{}
	assert.Equal(t, "view", v.Type())

	tag := Tag{}
	assert.Equal(t, "tag", tag.Type())

	g := Group{}
	assert.Equal(t, "group", g.Type())

	ig := ItemGroup{}
	assert.Equal(t, "item_group", ig.Type())
}

func TestWorkspaceIDOrAlias(t *testing.T) {
	t.Parallel()

	wid := NewWorkspaceID()
	tests := []struct {
		name      string
		in        WorkspaceIDOrAlias
		wantID    *WorkspaceID
		wantAlias *string
	}{
		{name: "id", in: WorkspaceIDOrAlias(wid.String()), wantID: &wid},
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
