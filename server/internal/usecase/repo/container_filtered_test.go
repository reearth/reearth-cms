package repo_test

import (
	"context"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/request"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/rerror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContainer_Filtered_Request(t *testing.T) {
	ctx := context.Background()
	readable := id.NewProjectID()
	other := id.NewProjectID()

	db := memory.New()
	newRequest := func(pid id.ProjectID) *request.Request {
		ri, _ := request.NewItemWithVersion(id.NewItemID(), version.New().OrRef())
		r := request.New().
			NewID().
			Workspace(accountdomain.NewWorkspaceID()).
			Project(pid).
			CreatedBy(accountdomain.NewUserID()).
			Thread(id.NewThreadID().Ref()).
			Items(request.ItemList{ri}).
			Title("t").
			MustBuild()
		require.NoError(t, db.Request.Save(ctx, r))
		return r
	}
	inReadable := newRequest(readable)
	inOther := newRequest(other)

	filtered := db.Filtered(repo.WorkspaceFilter{}, repo.ProjectFilter{Readable: project.IDList{readable}})

	got, err := filtered.Request.FindByID(ctx, inReadable.ID())
	require.NoError(t, err)
	assert.Equal(t, inReadable.ID(), got.ID())

	_, err = filtered.Request.FindByID(ctx, inOther.ID())
	assert.ErrorIs(t, err, rerror.ErrNotFound)
}
