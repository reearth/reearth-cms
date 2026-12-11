package request

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/stretchr/testify/assert"
)

func TestList_CloseAll(t *testing.T) {
	item, _ := NewItem(id.NewItemID(), new(version.New().String()))

	req1 := New().
		NewID().
		Workspace(id.NewWorkspaceID()).
		Project(id.NewProjectID()).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(ItemList{item}).
		Title("foo").
		MustBuild()

	req2 := New().
		NewID().
		Workspace(id.NewWorkspaceID()).
		Project(id.NewProjectID()).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(ItemList{item}).
		Title("hoge").
		MustBuild()

	list := List{req1, req2}
	list.UpdateStatus(StateClosed)
	for _, request := range list {
		assert.Equal(t, StateClosed, request.State())
	}
}

func TestList_Workspaces(t *testing.T) {
	wid1 := id.NewWorkspaceID()
	wid2 := id.NewWorkspaceID()

	tests := []struct {
		name string
		list List
		want id.WorkspaceIDList
	}{
		{
			name: "nil list",
			list: nil,
			want: id.WorkspaceIDList{},
		},
		{
			name: "empty list",
			list: List{},
			want: id.WorkspaceIDList{},
		},
		{
			name: "single workspace deduplicated",
			list: List{&Request{workspace: wid1}, &Request{workspace: wid1}},
			want: id.WorkspaceIDList{wid1},
		},
		{
			name: "multiple workspaces deduplicated",
			list: List{&Request{workspace: wid1}, &Request{workspace: wid1}, &Request{workspace: wid2}},
			want: id.WorkspaceIDList{wid1, wid2},
		},
		{
			name: "nil entries are skipped",
			list: List{nil, &Request{workspace: wid1}, nil, &Request{workspace: wid2}},
			want: id.WorkspaceIDList{wid1, wid2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, tc.list.Workspaces())
		})
	}
}

func TestList_Clone(t *testing.T) {
	item, _ := NewItemWithVersion(id.NewItemID(), version.New().OrRef())
	r := New().NewID().Workspace(id.NewWorkspaceID()).Project(id.NewProjectID()).
		CreatedBy(id.NewUserID()).Items(ItemList{item}).Title("title").MustBuild()

	tests := []struct {
		name string
		list List
	}{
		{name: "must clone a list", list: List{r, nil}},
		{name: "must clone an empty list", list: List{}},
		{name: "must keep a nil list nil", list: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.list, tc.list.Clone())
			if tc.list != nil {
				for i := range tc.list {
					assert.Equal(t, tc.list[i], tc.list.Clone()[i])
					if tc.list[i] != nil {
						assert.NotSame(t, tc.list[i], tc.list.Clone()[i])
					}
				}
			}

		})
	}
}
