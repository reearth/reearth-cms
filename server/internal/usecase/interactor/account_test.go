package interactor

import (
	"context"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkspace_FetchAndFindByUser_FilterByOperator(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	uid := id.NewUserID()
	members := map[id.UserID]workspace.UserMember{uid: {Role: workspace.RoleReader}}
	readable := workspace.New().NewID().Users(members).MustBuild()
	hidden := workspace.New().NewID().Users(members).MustBuild()

	g := withAccounts(nil)
	require.NoError(t, accounts(g).SaveWorkspaces(ctx, readable, hidden))
	uc := NewWorkspace(g)

	op := &usecase.Operator{AcOperator: &usecase.AccountOperator{
		User:               &uid,
		ReadableWorkspaces: id.WorkspaceIDList{readable.ID()},
	}}

	tests := []struct {
		name string
		op   *usecase.Operator
		want workspace.IDList
	}{
		{name: "operator", op: op, want: workspace.IDList{readable.ID()}},
		{name: "no operator", op: nil, want: workspace.IDList{}},
		{name: "operator without account operator", op: &usecase.Operator{}, want: workspace.IDList{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := uc.Fetch(ctx, workspace.IDList{readable.ID(), hidden.ID()}, tt.op)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.IDs())

			got, err = uc.FindByUser(ctx, uid, tt.op)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.IDs())
		})
	}
}
