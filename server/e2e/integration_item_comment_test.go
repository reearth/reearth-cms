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
	"github.com/reearth/reearth-cms/server/pkg/integrationapi"
	"github.com/reearth/reearth-cms/server/pkg/item"
)

var itmNoThread = id.NewItemID()

// baseSeederWithNoThreadItem adds an item of mId1 that has no thread.
func baseSeederWithNoThreadItem(ctx context.Context, r *repo.Container, g *gateway.Container) error {
	if err := baseSeeder(ctx, r, g); err != nil {
		return err
	}
	itm := item.New().ID(itmNoThread).Schema(sid1).Model(mId1).Project(pid).User(uId).MustBuild()
	return r.Item.Save(ctx, itm)
}

func iAPIItemCommentList(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, modelIdOrKey any, itemId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/{itemId}/comments"
	return e.GET(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey, itemId)
}

func iAPIItemCommentCreate(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, modelIdOrKey any, itemId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/{itemId}/comments"
	return e.POST(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey, itemId)
}

func iAPIItemCommentUpdate(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, modelIdOrKey any, itemId any, commentId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/{itemId}/comments/{commentId}"
	return e.PATCH(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey, itemId, commentId)
}

func iAPIItemCommentDelete(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, modelIdOrKey any, itemId any, commentId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/{itemId}/comments/{commentId}"
	return e.DELETE(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey, itemId, commentId)
}

// Get|/items/{itemId}/comments
func TestIntegrationItemCommentListAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIItemCommentList(e, wId0, pid, mId1, id.NewItemID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentList(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentList(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentList(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 5).
		Expect().
		Status(http.StatusNotFound)

	r := iAPIItemCommentList(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 5).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	r.Keys().ContainsAll("comments")
	c := r.Value("comments").Array().Value(0).Object()
	c.Value("id").IsEqual(icId.String())
	c.Value("authorId").IsEqual(uId.String())
	c.Value("authorType").IsEqual(integrationapi.User)
	c.Value("content").IsEqual("test comment")
}

// Post|/items/{itemId}/comments
func TestIntegrationCreateItemCommentAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederWithNoThreadItem)

	iAPIItemCommentCreate(e, wId0, pid, mId1, id.NewItemID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentCreate(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentCreate(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentCreate(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	c := iAPIItemCommentCreate(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"content": "test",
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	// c.Value("id").Equal(icId.String())
	c.Value("authorId").IsEqual(iId)
	c.Value("authorType").IsEqual(integrationapi.Integration)
	c.Value("content").IsEqual("test")

	// item with no thread
	iAPIItemCommentCreate(e, wId0, pid, mId1, itmNoThread).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"content": "test2",
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().Value("content").IsEqual("test2")
}

// Patch|/items/{itemId}/comments/{commentId}
func TestIntegrationUpdateItemCommentAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederWithNoThreadItem)

	iAPIItemCommentUpdate(e, wId0, pid, mId1, id.NewItemID(), id.NewCommentID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentUpdate(e, wId0, pid, mId1, id.NewItemID(), id.NewCommentID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentUpdate(e, wId0, pid, mId1, id.NewItemID(), id.NewCommentID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentUpdate(e, wId0, pid, mId1, id.NewItemID(), id.NewCommentID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	r := iAPIItemCommentUpdate(e, wId0, pid, mId1, itmId1, icId).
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

	// item with no thread: there is no comment to update
	iAPIItemCommentUpdate(e, wId0, pid, mId1, itmNoThread, id.NewCommentID()).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"content": "updated content"}).
		Expect().
		Status(http.StatusBadRequest).
		JSON().
		IsEqual(map[string]any{"error": "invalid params"})
}

// Delete|/items/{itemId}/comments/{commentId}
func TestIntegrationDeleteItemCommentAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederWithNoThreadItem)

	iAPIItemCommentDelete(e, wId0, pid, mId1, id.NewItemID(), id.NewCommentID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCommentDelete(e, wId0, pid, mId1, itmId1, icId).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().Keys().
		ContainsAll("id")

	iAPIItemCommentList(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("comments").Array().IsEmpty()

	// item with no thread: there is no comment to delete
	iAPIItemCommentDelete(e, wId0, pid, mId1, itmNoThread, id.NewCommentID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusBadRequest).
		JSON().
		IsEqual(map[string]any{"error": "invalid params"})
}

// Item comments are only served or changed under the item's own model. itmId1 belongs to mId1.
func TestIntegrationItemCommentAPIURLScope(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)
	auth := func(r *httpexpect.Request) *httpexpect.Request {
		return r.WithHeader("authorization", "Bearer "+secret)
	}

	auth(iAPIItemCommentList(e, wId0, pid, mId2, itmId1)).
		Expect().
		Status(http.StatusNotFound)

	auth(iAPIItemCommentCreate(e, wId0, pid, mId2, itmId1)).
		WithJSON(map[string]any{"content": "test"}).
		Expect().
		Status(http.StatusNotFound)

	auth(iAPIItemCommentUpdate(e, wId0, pid, mId2, itmId1, id.NewCommentID())).
		WithJSON(map[string]any{"content": "test"}).
		Expect().
		Status(http.StatusNotFound)

	auth(iAPIItemCommentDelete(e, wId0, pid, mId2, itmId1, id.NewCommentID())).
		Expect().
		Status(http.StatusNotFound)

	// the comment was not added under the wrong path: itmId1 still has only its seeded comment
	auth(iAPIItemCommentList(e, wId0, pid, mId1, itmId1)).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("comments").Array().Length().IsEqual(1)
}
