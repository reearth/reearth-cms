package interactor

import (
	"context"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/job"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/account/accountusecase"
	"github.com/reearth/reearthx/rerror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJob_Subscribe_ProjectScope(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	i, j, ops := newJobScopeFixture(t)

	ch, err := i.Subscribe(ctx, j.ID(), ops["outsider"])
	assert.ErrorIs(t, err, ErrJobNotFound)
	assert.Nil(t, ch)

	ch, err = i.Subscribe(ctx, j.ID(), ops["reader"])
	require.NoError(t, err)
	assert.Equal(t, job.StatusPending, (<-ch).Status())
}

func newJobScopeFixture(t *testing.T) (interfaces.Job, *job.Job, map[string]*usecase.Operator) {
	t.Helper()

	ctx := context.Background()
	uid := accountdomain.NewUserID()
	pid := id.NewProjectID()
	j := job.New().NewID().Type(job.TypeImport).Project(pid).User(uid).MustBuild()

	repos := memory.New()
	require.NoError(t, repos.Job.Save(ctx, j))

	ops := map[string]*usecase.Operator{
		"outsider": {AcOperator: &accountusecase.Operator{User: &uid}, ReadableProjects: id.ProjectIDList{id.NewProjectID()}},
		"reader":   {AcOperator: &accountusecase.Operator{User: &uid}, ReadableProjects: id.ProjectIDList{pid}},
		"writer":   {AcOperator: &accountusecase.Operator{User: &uid}, WritableProjects: id.ProjectIDList{pid}},
	}
	return NewJob(repos, &gateway.Container{JobPubSub: memory.NewJobPubSub()}), j, ops
}

func TestJob_FindByID_ProjectScope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		op      string
		wantErr error
	}{
		{op: "outsider", wantErr: ErrJobNotFound},
		{op: "reader"},
	}

	for _, tt := range tests {
		t.Run(tt.op, func(t *testing.T) {
			t.Parallel()
			i, j, ops := newJobScopeFixture(t)

			got, err := i.FindByID(context.Background(), j.ID(), ops[tt.op])
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, j.ID(), got.ID())
		})
	}
}

func TestJob_FindByProject_ProjectScope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		op      string
		wantErr error
	}{
		{op: "outsider", wantErr: rerror.ErrNotFound},
		{op: "reader"},
	}

	for _, tt := range tests {
		t.Run(tt.op, func(t *testing.T) {
			t.Parallel()
			i, j, ops := newJobScopeFixture(t)

			got, err := i.FindByProject(context.Background(), j.ProjectID(), nil, nil, ops[tt.op])
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, j.ID(), got[0].ID())
		})
	}
}

func TestJob_Cancel_ProjectScope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		op         string
		wantErr    error
		wantStatus job.Status
	}{
		{op: "outsider", wantErr: ErrJobNotFound, wantStatus: job.StatusPending},
		{op: "reader", wantErr: interfaces.ErrOperationDenied, wantStatus: job.StatusPending},
		{op: "writer", wantStatus: job.StatusCancelled},
	}

	for _, tt := range tests {
		t.Run(tt.op, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			i, j, ops := newJobScopeFixture(t)

			got, err := i.Cancel(ctx, j.ID(), ops[tt.op])
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, job.StatusCancelled, got.Status())
			}

			stored, err := i.FindByID(ctx, j.ID(), ops["writer"])
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, stored.Status())
		})
	}
}
