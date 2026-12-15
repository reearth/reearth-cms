package e2e

import (
	"net/http"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/pkg/id"
)

func iAPIAssetGet(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, assetId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/assets/{assetId}"
	return e.GET(endpoint, workspaceIdOrAlias, projectIdOrAlias, assetId)
}

func iAPIAssetDelete(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, assetId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/assets/{assetId}"
	return e.DELETE(endpoint, workspaceIdOrAlias, projectIdOrAlias, assetId)
}

// GET /assets/{assetId}
func TestIntegrationGetAssetAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIAssetGet(e, wId0, pid, id.NewAssetID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetGet(e, wId0, pid, id.NewAssetID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetGet(e, wId0, pid, id.NewAssetID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	iAPIAssetGet(e, wId0, pid, aid1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", aid1.String()).
		HasValue("projectId", pid).
		HasValue("name", "aaa.jpg").
		HasValue("contentType", "image/jpg").
		HasValue("totalSize", 1000)
}

// DELETE /assets/{assetId}
func TestIntegrationDeleteAssetAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIAssetDelete(e, wId0, pid, aid1).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetDelete(e, wId0, pid, aid1).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIAssetGet(e, wId0, pid, aid1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", aid1.String()).
		HasValue("projectId", pid).
		HasValue("name", "aaa.jpg").
		HasValue("contentType", "image/jpg").
		HasValue("totalSize", 1000)

	iAPIAssetDelete(e, wId0, pid, aid1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", aid1.String())

	iAPIAssetGet(e, wId0, pid, aid1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)
}

// An asset is only served or changed under its own project's path. aid4 belongs to pid2.
func TestIntegrationAssetAPIURLScope(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)
	auth := func(r *httpexpect.Request) *httpexpect.Request {
		return r.WithHeader("authorization", "Bearer "+secret)
	}

	auth(iAPIAssetGet(e, wId0, pid, aid4)).
		Expect().
		Status(http.StatusNotFound)

	auth(iAPIAssetDelete(e, wId0, pid, aid4)).
		Expect().
		Status(http.StatusNotFound)

	// one asset of another project: nothing is deleted
	auth(iAPIAssetBatchDelete(e, wId0, pid)).
		WithJSON(map[string]any{"assetIds": []string{aid1.String(), aid4.String()}}).
		Expect().
		Status(http.StatusNotFound)

	auth(iAPIAssetGet(e, wId0, pid, aid1)).
		Expect().
		Status(http.StatusOK)

	auth(iAPIAssetGet(e, wId0, pid2, aid4)).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", aid4.String())
}
