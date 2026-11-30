package e2e

import (
	"context"
	"net/http"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/job"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/account/accountdomain/user"
	"github.com/reearth/reearthx/account/accountdomain/workspace"
)

func gqlAs(e *httpexpect.Expect, u accountdomain.UserID, query string, vars map[string]any) *httpexpect.Object {
	return e.POST("/api/graphql").
		WithHeader("Origin", "https://example.com").
		WithHeader("X-Reearth-Debug-User", u.String()).
		WithJSON(GraphQLRequest{Query: query, Variables: vars}).
		Expect().
		Status(http.StatusOK).
		JSON().Object()
}

func TestGQLJob_ProjectScope(t *testing.T) {
	pid := id.NewProjectID()
	jid := id.NewJobID()
	outsider := accountdomain.NewUserID()
	outsiderWs := accountdomain.NewWorkspaceID()
	writer := accountdomain.NewUserID()
	jobWs := accountdomain.NewWorkspaceID()
	e := StartServer(t, &app.Config{}, false, func(ctx context.Context, r *repo.Container, g *gateway.Container) error {
		if err := baseSeederWorkspace(ctx, r, g); err != nil {
			return err
		}
		if err := r.User.Save(ctx, user.New().ID(outsider).Name("outsider").Email("outsider@e2e.com").Workspace(outsiderWs).MustBuild()); err != nil {
			return err
		}
		if err := r.Workspace.Save(ctx, workspace.New().ID(outsiderWs).Name("outsider").Members(map[accountdomain.UserID]workspace.Member{
			outsider: {Role: workspace.RoleOwner, InvitedBy: outsider},
		}).MustBuild()); err != nil {
			return err
		}
		if err := r.User.Save(ctx, user.New().ID(writer).Name("writer").Email("writer@e2e.com").Workspace(jobWs).MustBuild()); err != nil {
			return err
		}
		if err := r.Workspace.Save(ctx, workspace.New().ID(jobWs).Name("job-scope").Members(map[accountdomain.UserID]workspace.Member{
			uId1:   {Role: workspace.RoleOwner, InvitedBy: uId1},
			uId3:   {Role: workspace.RoleReader, InvitedBy: uId1},
			writer: {Role: workspace.RoleWriter, InvitedBy: uId1},
		}).MustBuild()); err != nil {
			return err
		}
		p := project.New().ID(pid).Name("p").Workspace(jobWs).Alias("job-scope").MustBuild()
		if err := r.Project.Save(ctx, p); err != nil {
			return err
		}
		return r.Job.Save(ctx, job.New().ID(jid).Type(job.TypeImport).Project(pid).User(uId1).MustBuild())
	})

	const jobQuery = `query($jobId: ID!) { job(jobId: $jobId) { id status } }`
	const jobsQuery = `query($projectId: ID!) { jobs(projectId: $projectId) { id } }`
	const cancelMutation = `mutation($jobId: ID!) { cancelJob(jobId: $jobId) { id status } }`
	jobVars := map[string]any{"jobId": jid.String()}
	projectVars := map[string]any{"projectId": pid.String()}

	reader, owner := uId3, uId1

	res := gqlAs(e, outsider, jobQuery, jobVars)
	res.Value("errors").Array().Value(0).Object().Value("message").IsEqual("job not found")
	res.Path("$.data.job").IsNull()

	res = gqlAs(e, outsider, jobsQuery, projectVars)
	res.Value("errors").Array().Value(0).Object().Value("message").IsEqual("not found")
	res.Value("data").IsNull()

	res = gqlAs(e, outsider, cancelMutation, jobVars)
	res.Value("errors").Array().Value(0).Object().Value("message").IsEqual("job not found")
	res.Path("$.data.cancelJob").IsNull()

	res = gqlAs(e, reader, jobQuery, jobVars)
	res.Path("$.data.job.status").IsEqual("PENDING")

	res = gqlAs(e, reader, jobsQuery, projectVars)
	res.Path("$.data.jobs").Array().Length().IsEqual(1)

	res = gqlAs(e, reader, cancelMutation, jobVars)
	res.Value("errors").Array().Value(0).Object().Value("message").IsEqual("operation denied")
	res.Path("$.data.cancelJob").IsNull()

	gqlAs(e, owner, jobQuery, jobVars).Path("$.data.job.status").IsEqual("PENDING")

	gqlAs(e, writer, cancelMutation, jobVars).Path("$.data.cancelJob.status").IsEqual("CANCELLED")

	gqlAs(e, owner, jobQuery, jobVars).Path("$.data.job.status").IsEqual("CANCELLED")
}
