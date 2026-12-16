package e2e

import (
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/pkg/file"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/stretchr/testify/assert"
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

// POST /assets with a url: the server must not fetch non-public destinations (SSRF)
func TestIntegrationCreateAssetFromURLAPI(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte("internal-only"))
	}))
	defer srv.Close()

	e := StartServer(t, &app.Config{}, true, baseSeeder)

	// loopback
	iAPIAssetCreate(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"url": srv.URL + "/evidence.txt"}).
		Expect().
		Status(http.StatusBadRequest).
		JSON().Object().
		HasValue("error", "URL points to a non-public address")
	assert.Equal(t, int32(0), hits.Load(), "the server fetched a loopback URL")

	// cloud metadata address
	iAPIAssetCreate(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"url": "http://169.254.169.254/latest/meta-data/"}).
		Expect().
		Status(http.StatusBadRequest).
		JSON().Object().
		HasValue("error", "URL points to a non-public address")

	// scheme other than http(s)
	iAPIAssetCreate(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"url": "file:///etc/passwd"}).
		Expect().
		Status(http.StatusBadRequest).
		JSON().Object().
		HasValue("error", "URL scheme must be http or https")

	// the same server, explicitly allowed for this test, is fetched
	remove := file.AllowAddrForTesting(srv.Listener.Addr().(*net.TCPAddr).AddrPort())
	defer remove()
	iAPIAssetCreate(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"url": srv.URL + "/evidence.txt"}).
		Expect().
		Status(http.StatusOK).
		JSON().Object().
		HasValue("name", "evidence.txt")
	assert.Equal(t, int32(1), hits.Load())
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
