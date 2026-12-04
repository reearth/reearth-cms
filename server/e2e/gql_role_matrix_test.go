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
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/account/accountdomain/user"
	"github.com/reearth/reearthx/account/accountdomain/workspace"
	"github.com/stretchr/testify/require"
)

// Role matrix tests.
//
// These tests pin down what the CMS GraphQL API allows each workspace role to do
// today, bypassing the web UI. They back the "CMS roles and permissions: what the
// code does today" table. Expectations describe CURRENT behavior: rows marked
// "BUG" assert the behavior we believe is wrong, so they fail (on purpose) once the
// bug is fixed and the expectation must be flipped.
//
// The RBAC (Cerbos) layer is not enabled here (Account_Api.Check_Permission is
// false by default), which matches production as of 2026-12-04.

var (
	rmOwner      = accountdomain.NewUserID()
	rmMaintainer = accountdomain.NewUserID()
	rmWriter     = accountdomain.NewUserID()
	rmReader     = accountdomain.NewUserID()
	rmWorkspace  = accountdomain.NewWorkspaceID()
	rmProject    = project.NewID()
	// rmEmptyProject has no models, so deleting it is not blocked by the
	// "project still has models" rule.
	rmEmptyProject = project.NewID()
)

type rmRole struct {
	name string
	id   accountdomain.UserID
}

var (
	roleOwnerU      = rmRole{"Owner", rmOwner}
	roleMaintainerU = rmRole{"Maintainer", rmMaintainer}
	roleWriterU     = rmRole{"Writer", rmWriter}
	roleReaderU     = rmRole{"Reader", rmReader}
)

func roleMatrixSeeder(ctx context.Context, r *repo.Container, _ *gateway.Container) error {
	users := []struct {
		id    accountdomain.UserID
		name  string
		email string
	}{
		{rmOwner, "rm-owner", "rm-owner@e2e.com"},
		{rmMaintainer, "rm-maintainer", "rm-maintainer@e2e.com"},
		{rmWriter, "rm-writer", "rm-writer@e2e.com"},
		{rmReader, "rm-reader", "rm-reader@e2e.com"},
	}
	for _, u := range users {
		uu := user.New().ID(u.id).
			Name(u.name).
			Email(u.email).
			Workspace(rmWorkspace).
			Metadata(user.NewMetadata()).
			MustBuild()
		if err := r.User.Save(ctx, uu); err != nil {
			return err
		}
	}

	w := workspace.New().ID(rmWorkspace).
		Name("role-matrix").
		Members(map[accountdomain.UserID]workspace.Member{
			rmOwner:      {Role: workspace.RoleOwner, InvitedBy: rmOwner},
			rmMaintainer: {Role: workspace.RoleMaintainer, InvitedBy: rmOwner},
			rmWriter:     {Role: workspace.RoleWriter, InvitedBy: rmOwner},
			rmReader:     {Role: workspace.RoleReader, InvitedBy: rmOwner},
		}).
		Metadata(workspace.NewMetadata()).
		MustBuild()
	if err := r.Workspace.Save(ctx, w); err != nil {
		return err
	}

	p := project.New().
		ID(rmProject).
		Name("role-matrix").
		Description("role-matrix").
		Workspace(rmWorkspace).
		Alias("role-matrix").
		// API keys can only be created on a private project.
		Accessibility(project.NewPrivateAccessibility(*project.NewPublicationSettings(id.ModelIDList{}, false), nil)).
		MustBuild()
	if err := r.Project.Save(ctx, p); err != nil {
		return err
	}

	p2 := project.New().
		ID(rmEmptyProject).
		Name("role-matrix-empty").
		Description("role-matrix-empty").
		Workspace(rmWorkspace).
		Alias("role-matrix-empty").
		MustBuild()
	return r.Project.Save(ctx, p2)
}

// rmGQL sends a GraphQL request as the given user and returns the raw response object.
func rmGQL(e *httpexpect.Expect, as accountdomain.UserID, query string, vars map[string]any) *httpexpect.Object {
	return e.POST("/api/graphql").
		WithHeader("Origin", "https://example.com").
		WithHeader("X-Reearth-Debug-User", as.String()).
		WithHeader("Content-Type", "application/json").
		WithJSON(GraphQLRequest{Query: query, Variables: vars}).
		Expect().
		Status(http.StatusOK).
		JSON().Object()
}

// rmMust runs a setup request as Owner and fails the test if it returns errors.
func rmMust(t *testing.T, e *httpexpect.Expect, query string, vars map[string]any) map[string]any {
	t.Helper()
	raw := rmGQL(e, rmOwner, query, vars).Raw()
	require.Nil(t, raw["errors"], "setup request failed: %v", raw["errors"])
	return raw["data"].(map[string]any)
}

func rmGet(m map[string]any, path ...string) string {
	var cur any = m
	for _, p := range path {
		cur = cur.(map[string]any)[p]
	}
	return cur.(string)
}

// rmFixture holds the objects an action needs. Everything is created by the Owner.
type rmFixture struct {
	modelID, schemaID, itemID string
	threadID, commentID       string
	requestID                 string
	apiKeyID                  string
}

func rmSetup(t *testing.T, e *httpexpect.Expect) rmFixture {
	t.Helper()
	var f rmFixture

	d := rmMust(t, e, `mutation($projectId: ID!) {
  createModel(input: {projectId: $projectId, name: "m", description: "m", key: "rm-model"}) {
    model { id schemaId }
  }
}`, map[string]any{"projectId": rmProject.String()})
	f.modelID = rmGet(d, "createModel", "model", "id")
	f.schemaID = rmGet(d, "createModel", "model", "schemaId")

	d = rmMust(t, e, `mutation($modelId: ID!, $schemaId: ID!) {
  createItem(input: {modelId: $modelId, schemaId: $schemaId, fields: []}) { item { id } }
}`, map[string]any{"modelId": f.modelID, "schemaId": f.schemaID})
	f.itemID = rmGet(d, "createItem", "item", "id")

	d = rmMust(t, e, `mutation($workspaceId: ID!, $resourceId: ID!) {
  createThreadWithComment(input: {workspaceId: $workspaceId, resourceId: $resourceId, resourceType: ITEM, content: "owner comment"}) {
    thread { id }
    comment { id }
  }
}`, map[string]any{"workspaceId": rmWorkspace.String(), "resourceId": f.itemID})
	f.threadID = rmGet(d, "createThreadWithComment", "thread", "id")
	f.commentID = rmGet(d, "createThreadWithComment", "comment", "id")

	// state is left out on purpose: it is optional, and leaving it out used to
	// crash createRequest and updateRequest (nil input.State in resolver_request.go).
	d = rmMust(t, e, `mutation($projectId: ID!, $itemId: ID!, $reviewers: [ID!]) {
  createRequest(input: {projectId: $projectId, title: "owner request", reviewersId: $reviewers, items: [{itemId: $itemId}]}) {
    request { id }
  }
}`, map[string]any{"projectId": rmProject.String(), "itemId": f.itemID, "reviewers": []string{rmOwner.String()}})
	f.requestID = rmGet(d, "createRequest", "request", "id")

	d = rmMust(t, e, `mutation($projectId: ID!) {
  createAPIKey(input: {projectId: $projectId, name: "k", description: "k", publication: {publicModels: [], publicAssets: false}}) {
    apiKey { id }
  }
}`, map[string]any{"projectId": rmProject.String()})
	f.apiKeyID = rmGet(d, "createAPIKey", "apiKey", "id")

	return f
}

type rmAction struct {
	// row is the action's name in the reality table.
	row   string
	query string
	vars  func(f rmFixture) map[string]any
	// allowed lists the roles that the server lets through today.
	allowed map[string]bool
	note    string
}

func rmAllow(roles ...rmRole) map[string]bool {
	m := map[string]bool{}
	for _, r := range roles {
		m[r.name] = true
	}
	return m
}

var rmActions = []rmAction{
	// ---- Server looser than UI (suspected bugs) ----
	{
		row:   "Rename a project",
		query: `mutation($projectId: ID!) { updateProject(input: {projectId: $projectId, name: "renamed"}) { project { id } } }`,
		vars:  func(f rmFixture) map[string]any { return map[string]any{"projectId": rmProject.String()} },
		// UI and Notion say Admin and up.
		allowed: rmAllow(roleOwnerU, roleMaintainerU, roleWriterU),
		note:    "BUG: Writer can rename through the API; UI hides it",
	},
	{
		row:   "Edit someone else's comment",
		query: `mutation($threadId: ID!, $commentId: ID!) { updateComment(input: {threadId: $threadId, commentId: $commentId, content: "edited"}) { comment { id } } }`,
		vars: func(f rmFixture) map[string]any {
			return map[string]any{"threadId": f.threadID, "commentId": f.commentID}
		},
		allowed: rmAllow(roleOwnerU, roleMaintainerU, roleWriterU),
		note:    "BUG: Writer can edit the Owner's comment; UI limits Writers to their own",
	},
	{
		row:   "Delete someone else's comment",
		query: `mutation($threadId: ID!, $commentId: ID!) { deleteComment(input: {threadId: $threadId, commentId: $commentId}) { thread { id } } }`,
		vars: func(f rmFixture) map[string]any {
			return map[string]any{"threadId": f.threadID, "commentId": f.commentID}
		},
		allowed: rmAllow(roleOwnerU, roleMaintainerU, roleWriterU),
		note:    "BUG: Writer can delete the Owner's comment",
	},
	{
		row:   "Update someone else's request",
		query: `mutation($requestId: ID!) { updateRequest(input: {requestId: $requestId, title: "edited"}) { request { id } } }`,
		vars:  func(f rmFixture) map[string]any { return map[string]any{"requestId": f.requestID} },
		// Only the creator (the Owner here) or a Maintainer may update a request,
		// and only with write access to the workspace (fixed in #2138).
		allowed: rmAllow(roleOwnerU, roleMaintainerU),
	},

	// ---- UI looser than server ----
	{
		row:     "Change project visibility",
		query:   `mutation($projectId: ID!) { updateProject(input: {projectId: $projectId, accessibility: {visibility: PRIVATE}}) { project { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"projectId": rmProject.String()} },
		allowed: rmAllow(roleOwnerU, roleMaintainerU),
	},
	{
		row:     "Turn Public API on or off (publication settings)",
		query:   `mutation($projectId: ID!) { updateProject(input: {projectId: $projectId, accessibility: {publication: {publicModels: [], publicAssets: true}}}) { project { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"projectId": rmProject.String()} },
		allowed: rmAllow(roleOwnerU, roleMaintainerU),
	},
	{
		row:     "Create an API key",
		query:   `mutation($projectId: ID!) { createAPIKey(input: {projectId: $projectId, name: "x", description: "x", publication: {publicModels: [], publicAssets: false}}) { apiKey { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"projectId": rmProject.String()} },
		allowed: rmAllow(roleOwnerU, roleMaintainerU),
	},
	{
		row:     "Create a Group",
		query:   `mutation($projectId: ID!) { createGroup(input: {projectId: $projectId, name: "g", key: "rm-group"}) { group { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"projectId": rmProject.String()} },
		allowed: rmAllow(roleOwnerU, roleMaintainerU),
	},

	// ---- Medium-confidence rows ----
	{
		row:   "Edit an API key",
		query: `mutation($projectId: ID!, $id: ID!) { updateAPIKey(input: {projectId: $projectId, id: $id, name: "renamed"}) { apiKey { id } } }`,
		vars: func(f rmFixture) map[string]any {
			return map[string]any{"projectId": rmProject.String(), "id": f.apiKeyID}
		},
		allowed: rmAllow(roleOwnerU, roleMaintainerU),
	},
	{
		row:   "Regenerate an API key",
		query: `mutation($projectId: ID!, $id: ID!) { regenerateAPIKey(input: {projectId: $projectId, id: $id}) { apiKey { id } } }`,
		vars: func(f rmFixture) map[string]any {
			return map[string]any{"projectId": rmProject.String(), "id": f.apiKeyID}
		},
		allowed: rmAllow(roleOwnerU),
		note:    "Operator says Owner only; UI and RBAC say Admin",
	},
	{
		row:   "Delete an API key",
		query: `mutation($projectId: ID!, $id: ID!) { deleteAPIKey(input: {projectId: $projectId, id: $id}) { apiKeyId } }`,
		vars: func(f rmFixture) map[string]any {
			return map[string]any{"projectId": rmProject.String(), "id": f.apiKeyID}
		},
		allowed: rmAllow(roleOwnerU, roleMaintainerU),
	},
	{
		row:   "Create a View",
		query: `mutation($projectId: ID!, $modelId: ID!) { createView(input: {projectId: $projectId, modelId: $modelId, name: "v"}) { view { id } } }`,
		vars: func(f rmFixture) map[string]any {
			return map[string]any{"projectId": rmProject.String(), "modelId": f.modelID}
		},
		allowed: rmAllow(roleOwnerU, roleMaintainerU),
	},

	// ---- Controls: rows we expect Writers to be able to do ----
	{
		row:     "Delete a project",
		query:   `mutation($projectId: ID!) { deleteProject(input: {projectId: $projectId}) { projectId } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"projectId": rmEmptyProject.String()} },
		allowed: rmAllow(roleOwnerU, roleMaintainerU, roleWriterU),
	},
	{
		row:     "Create a model",
		query:   `mutation($projectId: ID!) { createModel(input: {projectId: $projectId, name: "m2", description: "m2", key: "rm-model-2"}) { model { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"projectId": rmProject.String()} },
		allowed: rmAllow(roleOwnerU, roleMaintainerU, roleWriterU),
	},
}

func TestRoleMatrix(t *testing.T) {
	roles := []rmRole{roleOwnerU, roleMaintainerU, roleWriterU, roleReaderU}

	for _, a := range rmActions {
		for _, r := range roles {
			want := a.allowed[r.name]
			t.Run(a.row+"/"+r.name, func(t *testing.T) {
				// A fresh server per case, so one case cannot change another's state.
				e := StartServer(t, &app.Config{}, true, roleMatrixSeeder)
				f := rmSetup(t, e)

				raw := rmGQL(e, r.id, a.query, a.vars(f)).Raw()
				got := rmOutcome(raw)

				// One greppable line per case: grep MATRIX in the output for the full table.
				t.Logf("MATRIX | %s | %s | got=%s | want=%s | %s",
					a.row, r.name, got, rmWord(want), rmMatch(got == rmWord(want)))

				if got != rmWord(want) {
					t.Errorf("%s as %s: got %s, want %s (errors: %v) %s",
						a.row, r.name, got, rmWord(want), raw["errors"], a.note)
				}
			})
		}
	}
}

// rmOutcome is "allowed" when the request has no errors, "denied" when it fails
// with a permission error, and "error" for any other failure (a broken test setup
// or a server bug), so those are never mistaken for a permission check.
func rmOutcome(raw map[string]any) string {
	errs, _ := raw["errors"].([]any)
	if len(errs) == 0 {
		return "allowed"
	}
	for _, e := range errs {
		m, _ := e.(map[string]any)
		msg, _ := m["message"].(string)
		if msg != "operation denied" && msg != "invalid operator" {
			return "error"
		}
	}
	return "denied"
}

func rmWord(allowed bool) string {
	if allowed {
		return "allowed"
	}
	return "denied"
}

func rmMatch(ok bool) string {
	if ok {
		return "OK"
	}
	return "MISMATCH"
}
