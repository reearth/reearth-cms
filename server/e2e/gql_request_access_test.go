package e2e

import (
	"context"
	"net/http"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/account"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/account/accountdomain/user"
	"github.com/reearth/reearthx/account/accountdomain/workspace"
	"github.com/reearth/reearthx/idx"
)

var (
	uWriter  = accountdomain.NewUserID()
	uReader  = accountdomain.NewUserID()
	uOutside = accountdomain.NewUserID()
	wOutside = accountdomain.NewWorkspaceID()
)

func requestAccessSeeder(ctx context.Context, r *repo.Container, g *gateway.Container) error {
	if err := baseSeederUser(ctx, r, g); err != nil {
		return err
	}

	writer := user.New().ID(uWriter).Name("writer").Email("writer@e2e.com").Workspace(wId).MustBuild()
	reader := user.New().ID(uReader).Name("reader").Email("reader@e2e.com").Workspace(wId).MustBuild()
	outside := user.New().ID(uOutside).Name("outside").Email("outside@e2e.com").Workspace(wOutside).MustBuild()
	for _, u := range (user.List{writer, reader, outside}) {
		if err := r.User.Save(ctx, u); err != nil {
			return err
		}
	}
	users, err := r.User.FindByIDs(ctx, accountdomain.UserIDList{uId1, uId2, uId3, uId4, uWriter, uReader, uOutside})
	if err != nil {
		return err
	}
	g.Accounts = account.NewInMemory2(users)

	w := workspace.New().ID(wId).
		Name("e2e").
		Alias("test-workspace").
		Members(map[idx.ID[accountdomain.User]]workspace.Member{
			uId1:    {Role: workspace.RoleOwner, InvitedBy: uId1},
			uId4:    {Role: workspace.RoleMaintainer, InvitedBy: uId1},
			uWriter: {Role: workspace.RoleWriter, InvitedBy: uId1},
			uReader: {Role: workspace.RoleReader, InvitedBy: uId1},
		}).
		Integrations(map[idx.ID[accountdomain.Integration]]workspace.Member{
			iId1: {Role: workspace.RoleOwner, InvitedBy: uId1},
		}).
		Metadata(workspace.NewMetadata()).
		MustBuild()
	if err := r.Workspace.Save(ctx, w); err != nil {
		return err
	}

	wo := workspace.New().ID(wOutside).
		Name("outside").
		Members(map[idx.ID[accountdomain.User]]workspace.Member{
			uOutside: {Role: workspace.RoleOwner, InvitedBy: uOutside},
		}).
		Metadata(workspace.NewMetadata()).
		MustBuild()
	return r.Workspace.Save(ctx, wo)
}

func gqlAs(e *httpexpect.Expect, userID accountdomain.UserID, query string, variables map[string]any) *httpexpect.Object {
	return e.POST("/api/graphql").
		WithHeader("Origin", "https://example.com").
		WithHeader("X-Reearth-Debug-User", userID.String()).
		WithHeader("Content-Type", "application/json").
		WithJSON(GraphQLRequest{Query: query, Variables: variables}).
		Expect().
		Status(http.StatusOK).
		JSON().Object()
}

const (
	requestNodeQuery     = `query($id: ID!) { node(id: $id, type: REQUEST) { id ... on Request { title state } } }`
	createRequestAsQuery = `mutation($projectId: ID!, $title: String!, $reviewersId: [ID!], $items: [RequestItemInput!]!) {
		createRequest(input: {projectId: $projectId, title: $title, state: WAITING, reviewersId: $reviewersId, items: $items}) { request { id } }
	}`
	updateRequestTitleQuery = `mutation($requestId: ID!, $title: String) {
		updateRequest(input: {requestId: $requestId, title: $title, state: WAITING}) { request { id title } }
	}`
	deleteRequestQuery = `mutation($projectId: ID!, $requestsId: [ID!]!) {
		deleteRequest(input: {projectId: $projectId, requestsId: $requestsId}) { requests }
	}`
	createRequestThreadQuery = `mutation($workspaceId: ID!, $resourceId: ID!) {
		createThreadWithComment(input: {workspaceId: $workspaceId, resourceId: $resourceId, resourceType: REQUEST, content: "comment"}) { thread { id } }
	}`
	requestThreadQuery = `query($id: ID!) { node(id: $id, type: REQUEST) { ... on Request { threadId } } }`
	requestsCountQuery = `query($projectId: ID!) { requests(projectId: $projectId, pagination: {first: 100}) { totalCount } }`
)

func createRequestWithItem(e *httpexpect.Expect, userID accountdomain.UserID, pID, key string) string {
	return createRequestAs(e, userID, pID, key).Path("$.data.createRequest.request.id").String().Raw()
}

func createRequestAs(e *httpexpect.Expect, userID accountdomain.UserID, pID, key string) *httpexpect.Object {
	mID, _ := createModel(e, pID, key, key, key)
	fID, _ := createField(e, mID, "text", "text", "text",
		false, false, false, false, "Text",
		map[string]any{"text": map[string]any{}})
	sID, _, _ := getModel(e, mID)
	iID, i := createItem(e, mID, sID, nil, []map[string]any{
		{"schemaFieldId": fID, "value": "test", "type": "Text"},
	})
	ver := i.Path("$.data.createItem.item.version").Raw().(string)

	return gqlAs(e, userID, createRequestAsQuery, map[string]any{
		"projectId":   pID,
		"title":       key,
		"reviewersId": []string{uId1.String()},
		"items":       []any{map[string]any{"itemId": iID, "version": ver}},
	})
}

func requestNode(e *httpexpect.Expect, userID accountdomain.UserID, rID string) *httpexpect.Value {
	return gqlAs(e, userID, requestNodeQuery, map[string]any{"id": rID}).Path("$.data.node")
}

func TestRequestAccessByOperator(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, requestAccessSeeder)

	pA, _ := createProject(e, wId.String(), "a", "a", "request-access-a")
	pC, _ := createProject(e, wId.String(), "c", "c", "request-access-c")
	rA := createRequestWithItem(e, uId1, pA, "request-a")
	rC := createRequestWithItem(e, uId1, pC, "request-c")
	rW := createRequestWithItem(e, uWriter, pA, "request-w")

	requestNode(e, uOutside, rA).IsNull()
	requestNode(e, uId1, rA).Object().HasValue("id", rA)

	gqlAs(e, uOutside, createRequestThreadQuery, map[string]any{"workspaceId": wOutside.String(), "resourceId": rA}).
		Value("errors").Array().NotEmpty()
	gqlAs(e, uId1, requestThreadQuery, map[string]any{"id": rA}).Path("$.data.node.threadId").IsNull()

	gqlAs(e, uReader, requestsCountQuery, map[string]any{"projectId": pA}).
		Path("$.data.requests.totalCount").IsEqual(2)
	createRequestAs(e, uReader, pA, "request-r").Value("errors").Array().NotEmpty()
	gqlAs(e, uReader, requestsCountQuery, map[string]any{"projectId": pA}).
		Path("$.data.requests.totalCount").IsEqual(2)

	for _, u := range []accountdomain.UserID{uOutside, uWriter, uReader} {
		gqlAs(e, u, updateRequestTitleQuery, map[string]any{"requestId": rA, "title": "changed"}).
			Value("errors").Array().NotEmpty()
	}
	requestNode(e, uId1, rA).Object().HasValue("title", "request-a")

	gqlAs(e, uWriter, updateRequestTitleQuery, map[string]any{"requestId": rW, "title": "changed by creator"}).
		Path("$.data.updateRequest.request.title").IsEqual("changed by creator")
	gqlAs(e, uId4, updateRequestTitleQuery, map[string]any{"requestId": rW, "title": "changed by maintainer"}).
		Path("$.data.updateRequest.request.title").IsEqual("changed by maintainer")

	for _, u := range []accountdomain.UserID{uOutside, uReader} {
		gqlAs(e, u, deleteRequestQuery, map[string]any{"projectId": pA, "requestsId": []string{rA}}).
			Value("errors").Array().NotEmpty()
	}
	gqlAs(e, uId1, deleteRequestQuery, map[string]any{"projectId": pA, "requestsId": []string{rC}}).
		Value("errors").Array().NotEmpty()
	requestNode(e, uId1, rA).Object().HasValue("state", "WAITING")
	requestNode(e, uId1, rC).Object().HasValue("state", "WAITING")
}

func TestWorkspaceSettingsAccessByOperator(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, requestAccessSeeder)

	tiles := map[string]any{"resources": []map[string]any{}, "enabled": false}
	terrains := map[string]any{"resources": []map[string]any{}, "enabled": false}
	updateWorkspaceSettings(e, wId.String(), tiles, terrains).
		Path("$.data.updateWorkspaceSettings.workspaceSettings.id").IsEqual(wId.String())

	query := `query($id: ID!) { node(id: $id, type: WorkspaceSettings) { id } }`
	gqlAs(e, uOutside, query, map[string]any{"id": wId.String()}).Path("$.data.node").IsNull()
	gqlAs(e, uReader, query, map[string]any{"id": wId.String()}).Path("$.data.node.id").IsEqual(wId.String())

	nodesQuery := `query($ids: [ID!]!) { nodes(id: $ids, type: WorkspaceSettings) { id } }`
	gqlAs(e, uOutside, nodesQuery, map[string]any{"ids": []string{wId.String()}}).Path("$.errors").Array().NotEmpty()
	gqlAs(e, uReader, nodesQuery, map[string]any{"ids": []string{wId.String(), wOutside.String()}}).Path("$.errors").Array().NotEmpty()
	gqlAs(e, uReader, nodesQuery, map[string]any{"ids": []string{wId.String()}}).Path("$.data.nodes[0].id").IsEqual(wId.String())
}

const (
	createRequestNoStateQuery = `mutation($projectId: ID!, $title: String!, $items: [RequestItemInput!]!) {
		createRequest(input: {projectId: $projectId, title: $title, items: $items}) { request { id state } }
	}`
	updateRequestNoStateQuery = `mutation($requestId: ID!, $title: String) {
		updateRequest(input: {requestId: $requestId, title: $title}) { request { id title state } }
	}`
)

// state is optional in createRequest and updateRequest. Leaving it out used to
// crash the resolver with "internal system error".
func TestRequestWithoutState(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, requestAccessSeeder)

	pID, _ := createProject(e, wId.String(), "no-state", "no-state", "request-no-state")
	mID, _ := createModel(e, pID, "no-state", "no-state", "no-state")
	sID, _, _ := getModel(e, mID)
	iID, _ := createItem(e, mID, sID, nil, []map[string]any{})

	created := gqlAs(e, uId1, createRequestNoStateQuery, map[string]any{
		"projectId": pID,
		"title":     "no state",
		"items":     []any{map[string]any{"itemId": iID}},
	})
	created.NotContainsKey("errors")
	created.Path("$.data.createRequest.request.state").String().IsEqual("WAITING")
	rID := created.Path("$.data.createRequest.request.id").String().Raw()

	updated := gqlAs(e, uId1, updateRequestNoStateQuery, map[string]any{
		"requestId": rID,
		"title":     "edited",
	})
	updated.NotContainsKey("errors")
	updated.Path("$.data.updateRequest.request.title").String().IsEqual("edited")
	updated.Path("$.data.updateRequest.request.state").String().IsEqual("WAITING")
}
