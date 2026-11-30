package interactor

import (
	"context"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/job"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/account/accountusecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJob_Subscribe_ProjectScope(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uid := accountdomain.NewUserID()
	pid := id.NewProjectID()
	j := job.New().NewID().Type(job.TypeImport).Project(pid).User(uid).MustBuild()

	repos := memory.New()
	require.NoError(t, repos.Job.Save(ctx, j))
	i := NewJob(repos, &gateway.Container{JobPubSub: memory.NewJobPubSub()})

	outsider := &usecase.Operator{
		AcOperator:       &accountusecase.Operator{User: &uid},
		ReadableProjects: id.ProjectIDList{id.NewProjectID()},
	}
	reader := &usecase.Operator{
		AcOperator:       &accountusecase.Operator{User: &uid},
		ReadableProjects: id.ProjectIDList{pid},
	}

	ch, err := i.Subscribe(ctx, j.ID(), outsider)
	assert.ErrorIs(t, err, ErrJobNotFound)
	assert.Nil(t, ch)

	ch, err = i.Subscribe(ctx, j.ID(), reader)
	require.NoError(t, err)
	assert.Equal(t, job.StatusPending, (<-ch).Status())
}
