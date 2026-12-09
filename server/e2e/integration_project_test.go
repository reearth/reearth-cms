package e2e

import (
	"context"
	"net/http"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/group"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearthx/account/accountdomain"
)

func iAPIProjectFilter(e *httpexpect.Expect, workspaceId accountdomain.WorkspaceID) *httpexpect.Request {
	endpoint := "/api/{workspaceId}/projects"
	return e.GET(endpoint, workspaceId)
}

func iAPIProjectCreate(e *httpexpect.Expect, workspaceId accountdomain.WorkspaceID) *httpexpect.Request {
	endpoint := "/api/{workspaceId}/projects"
	return e.POST(endpoint, workspaceId)
}

func iAPIProjectGet(e *httpexpect.Expect, workspaceId accountdomain.WorkspaceID, projectId id.ProjectID) *httpexpect.Request {
	endpoint := "/api/{workspaceId}/projects/{projectId}"
	return e.GET(endpoint, workspaceId, projectId)
}

func iAPIProjectUpdate(e *httpexpect.Expect, workspaceId accountdomain.WorkspaceID, projectId id.ProjectID) *httpexpect.Request {
	endpoint := "/api/{workspaceId}/projects/{projectId}"
	return e.PATCH(endpoint, workspaceId, projectId)
}

func iAPIProjectDelete(e *httpexpect.Expect, workspaceId accountdomain.WorkspaceID, projectId id.ProjectID) *httpexpect.Request {
	endpoint := "/api/{workspaceId}/projects/{projectId}"
	return e.DELETE(endpoint, workspaceId, projectId)
}

// GET /{workspaceId}}/projects
func TestIntegrationProjectFilterAPI(t *testing.T) {

	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIProjectFilter(e, accountdomain.NewWorkspaceID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIProjectFilter(e, accountdomain.NewWorkspaceID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIProjectFilter(e, accountdomain.NewWorkspaceID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIProjectFilter(e, accountdomain.NewWorkspaceID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	res := iAPIProjectFilter(e, wId0).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.HasValue("page", 1).
		HasValue("perPage", 50).
		HasValue("totalCount", 2).
		Path("$.projects[:].id").Array().IsEqual([]string{pid2.String(), pid.String()})

	res.Path("$.projects[:].workspaceId").Array().IsEqual([]string{wId0.String(), wId0.String()})
}

// POST /{workspaceId}/projects
func TestIntegrationProjectCreateAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	// Unauthorized
	iAPIProjectCreate(e, accountdomain.NewWorkspaceID()).
		WithJSON(map[string]any{"name": "Unauthorized Project"}).
		Expect().
		Status(http.StatusUnauthorized)

	// Valid creation
	res := iAPIProjectCreate(e, wId0).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"name":         "Test Project",
			"description":  "This is a test project",
			"alias":        "test-project-alias",
			"requestRoles": []string{"READER", "WRITER"},
		}).
		Expect().
		Status(http.StatusCreated).
		JSON().
		Object()

	res.HasValue("name", "Test Project").
		HasValue("description", "This is a test project").
		HasValue("alias", "test-project-alias").
		HasValue("requestRoles", []string{"READER", "WRITER"}).
		HasValue("workspaceId", wId0.String()).
		Keys().ContainsAll("id", "createdAt")
}

// POST /{workspaceId}/projects without alias
func TestIntegrationProjectCreateAPI_GeneratedAlias(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	// two projects in the same workspace, so the second one hits the unique alias index
	for _, name := range []string{"No Alias 1", "No Alias 2"} {
		res := iAPIProjectCreate(e, wId0).
			WithHeader("authorization", "Bearer "+secret).
			WithJSON(map[string]any{"name": name}).
			Expect().
			Status(http.StatusCreated).
			JSON().
			Object()

		pId := res.Value("id").String().Raw()
		res.HasValue("name", name).
			HasValue("alias", "p-"+pId)
	}

	// an empty alias is treated as omitted
	res := iAPIProjectCreate(e, wId0).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"name": "Empty Alias", "alias": ""}).
		Expect().
		Status(http.StatusCreated).
		JSON().
		Object()

	res.HasValue("alias", "p-"+res.Value("id").String().Raw())
}

// GET /{workspaceId}/projects/{projectId}
func TestIntegrationProjectGetAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	// Unauthorized
	iAPIProjectGet(e, wId0, pid).
		Expect().
		Status(http.StatusUnauthorized)

	// Authorized fetch
	res := iAPIProjectGet(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.HasValue("id", pid.String()).
		HasValue("workspaceId", wId0.String())
}

// PATCH /{workspaceId}/projects/{projectId}
func TestIntegrationProjectUpdateAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	// Unauthorized
	iAPIProjectUpdate(e, wId0, pid).
		WithJSON(map[string]any{
			"name": "Updated Name",
		}).
		Expect().
		Status(http.StatusUnauthorized)

	// Authorized update public scope
	res := iAPIProjectUpdate(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"name":          "Updated Project Name",
			"description":   "Updated Description",
			"alias":         "updated-alias",
			"accessibility": map[string]any{"visibility": "PUBLIC", "publication": nil},
			"requestRoles":  []string{"OWNER", "READER"},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.HasValue("name", "Updated Project Name").
		HasValue("description", "Updated Description").
		HasValue("alias", "updated-alias").
		HasValue("accessibility", map[string]any{"visibility": "PUBLIC", "apiKeys": nil}).
		HasValue("requestRoles", []string{"OWNER", "READER"}).
		HasValue("workspaceId", wId0.String()).
		Keys().ContainsAll("id", "createdAt", "updatedAt")

	// Authorized update limited scope
	res = iAPIProjectUpdate(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"name":          "Updated Project Name 2",
			"description":   "Updated Description 2",
			"alias":         "updated-alias-2",
			"accessibility": map[string]any{"visibility": "PRIVATE", "publication": nil},
			"requestRoles":  []string{"WRITER"},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.HasValue("name", "Updated Project Name 2").
		HasValue("description", "Updated Description 2").
		HasValue("alias", "updated-alias-2").
		HasValue("requestRoles", []string{"WRITER"}).
		HasValue("workspaceId", wId0.String()).
		HasValue("accessibility", map[string]any{"visibility": "PRIVATE", "apiKeys": []any{}}).
		Keys().ContainsAll("id", "createdAt", "updatedAt")
}

// DELETE /{workspaceId}/projects/{projectId}
func TestIntegrationProjectDeleteAPI(t *testing.T) {
	emptyPid := id.NewProjectID()
	groupOnlyPid := id.NewProjectID()
	seeder := func(ctx context.Context, r *repo.Container, g *gateway.Container) error {
		if err := baseSeeder(ctx, r, g); err != nil {
			return err
		}
		if err := r.Project.Save(ctx, project.New().ID(emptyPid).Name("empty").Workspace(wId0).Alias("empty-project").MustBuild()); err != nil {
			return err
		}
		if err := r.Project.Save(ctx, project.New().ID(groupOnlyPid).Name("group only").Workspace(wId0).Alias("group-only-project").MustBuild()); err != nil {
			return err
		}
		return r.Group.Save(ctx, group.New().NewID().Name("g").Project(groupOnlyPid).Key(id.RandomKey()).Schema(id.NewSchemaID()).MustBuild())
	}
	e := StartServer(t, &app.Config{}, true, seeder)

	// Unauthorized
	iAPIProjectDelete(e, wId0, emptyPid).
		Expect().
		Status(http.StatusUnauthorized)

	tests := []struct {
		name          string
		projectID     id.ProjectID
		wantStatus    int
		wantError     string
		wantGetStatus int
	}{
		{
			name:          "project with models is not deleted",
			projectID:     pid,
			wantStatus:    http.StatusBadRequest,
			wantError:     "can't delete a project as it still has models",
			wantGetStatus: http.StatusOK,
		},
		{
			name:          "project with only groups is not deleted",
			projectID:     groupOnlyPid,
			wantStatus:    http.StatusBadRequest,
			wantError:     "can't delete a project as it still has groups",
			wantGetStatus: http.StatusOK,
		},
		{
			name:          "empty project is deleted",
			projectID:     emptyPid,
			wantStatus:    http.StatusOK,
			wantGetStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := iAPIProjectDelete(e, wId0, tc.projectID).
				WithHeader("authorization", "Bearer "+secret).
				Expect().
				Status(tc.wantStatus)
			if tc.wantError != "" {
				res.JSON().Object().HasValue("error", tc.wantError)
			}

			iAPIProjectGet(e, wId0, tc.projectID).
				WithHeader("authorization", "Bearer "+secret).
				Expect().
				Status(tc.wantGetStatus)
		})
	}
}
