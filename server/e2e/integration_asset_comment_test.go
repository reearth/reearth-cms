package e2e

import (
	"net/http"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/integrationapi"
)

func iAPIAssetCommentList(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, assetId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/assets/{assetId}/comments"
	return e.GET(endpoint, workspaceIdOrAlias, projectIdOrAlias, assetId)
}

func iAPIAssetCommentCreate(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, assetId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/assets/{assetId}/comments"
	return e.POST(endpoint, workspaceIdOrAlias, projectIdOrAlias, assetId)
}

func iAPIAssetCommentUpdate(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, assetId any, commentId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/assets/{assetId}/comments/{commentId}"
	return e.PATCH(endpoint, workspaceIdOrAlias, projectIdOrAlias, assetId, commentId)
}

func iAPIAssetCommentDelete(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, assetId any, commentId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/assets/{assetId}/comments/{commentId}"
	return e.DELETE(endpoint, workspaceIdOrAlias, projectIdOrAlias, assetId, commentId)
}

// GET|/assets/{assetId}/comments
func TestIntegrationGetAssetCommentAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIAssetCommentList(e, wId0, pid, id.NewAssetID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentList(e, wId0, pid, id.NewAssetID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentList(e, wId0, pid, id.NewAssetID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentList(e, wId0, pid, id.NewAssetID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	r := iAPIAssetCommentList(e, wId0, pid, aid1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	r.Keys().ContainsAny("comments")
	c := r.Value("comments").Array().Value(0).Object()
	c.Value("id").IsEqual(icId.String())
	c.Value("authorId").IsEqual(uId.String())
	c.Value("authorType").IsEqual(integrationapi.User)
	c.Value("content").IsEqual("test comment")
}

// POST|/assets/{assetId}/comments
func TestIntegrationCreateAssetCommentAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIAssetCommentCreate(e, wId0, pid, id.NewAssetID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentCreate(e, wId0, pid, id.NewAssetID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentCreate(e, wId0, pid, id.NewAssetID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentCreate(e, wId0, pid, id.NewAssetID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	c := iAPIAssetCommentCreate(e, wId0, pid, aid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"content": "test",
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	c.Value("authorId").IsEqual(iId)
	c.Value("authorType").IsEqual(integrationapi.Integration)
	c.Value("content").IsEqual("test")

	// asset with no thread
	iAPIAssetCommentCreate(e, wId0, pid, aid3).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"content": "test2",
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().Value("content").IsEqual("test2")
}

// PATCH|/assets/{assetId}/comments/{commentId}
func TestIntegrationUpdateAssetCommentAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIAssetCommentUpdate(e, wId0, pid, id.NewAssetID(), id.NewCommentID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentUpdate(e, wId0, pid, id.NewAssetID(), id.NewCommentID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentUpdate(e, wId0, pid, id.NewAssetID(), id.NewCommentID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentUpdate(e, wId0, pid, id.NewAssetID(), id.NewCommentID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	r := iAPIAssetCommentUpdate(e, wId0, pid, aid1, icId).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"content": "updated content",
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r.Keys().
		ContainsAll("id", "authorId", "authorType", "content", "createdAt")

	r.Value("id").IsEqual(icId.String())
	r.Value("authorId").IsEqual(uId)
	r.Value("authorType").IsEqual(integrationapi.User)
	r.Value("content").IsEqual("updated content")

	// asset with no thread: there is no comment to update
	iAPIAssetCommentUpdate(e, wId0, pid, aid3, id.NewCommentID()).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"content": "updated content"}).
		Expect().
		Status(http.StatusBadRequest).
		JSON().
		IsEqual(map[string]any{"error": "invalid params"})
}

// DELETE|/assets/{assetId}/comments/{commentId}
func TestIntegrationDeleteAssetCommentAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIAssetCommentDelete(e, wId0, pid, id.NewAssetID(), id.NewCommentID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetCommentDelete(e, wId0, pid, aid1, icId).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().Keys().
		ContainsAll("id")

	iAPIAssetCommentList(e, wId0, pid, aid1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("comments").Array().IsEmpty()

	// asset with no thread: there is no comment to delete
	iAPIAssetCommentDelete(e, wId0, pid, aid3, id.NewCommentID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusBadRequest).
		JSON().
		IsEqual(map[string]any{"error": "invalid params"})
}

// Asset comments are only served or changed under the asset's own project. aid4 belongs to pid2.
func TestIntegrationAssetCommentAPIURLScope(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)
	auth := func(r *httpexpect.Request) *httpexpect.Request {
		return r.WithHeader("authorization", "Bearer "+secret)
	}

	auth(iAPIAssetCommentList(e, wId0, pid, aid4)).
		Expect().
		Status(http.StatusNotFound)

	auth(iAPIAssetCommentCreate(e, wId0, pid, aid4)).
		WithJSON(map[string]any{"content": "test"}).
		Expect().
		Status(http.StatusNotFound)

	auth(iAPIAssetCommentUpdate(e, wId0, pid, aid4, id.NewCommentID())).
		WithJSON(map[string]any{"content": "test"}).
		Expect().
		Status(http.StatusNotFound)

	auth(iAPIAssetCommentDelete(e, wId0, pid, aid4, id.NewCommentID())).
		Expect().
		Status(http.StatusNotFound)

	// no thread was created for the asset under the wrong path
	auth(iAPIAssetCommentList(e, wId0, pid2, aid4)).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("comments").IsNull()
}
