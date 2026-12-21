package e2e

import (
	"context"
	"net/http"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func iAPIFieldCreate(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, schemaId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/schemata/{schemaId}/fields"
	return e.POST(endpoint, workspaceIdOrAlias, projectIdOrAlias, schemaId)
}

func iAPIFieldUpdate(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, schemaId any, fieldIdOrKey any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/schemata/{schemaId}/fields/{fieldIdOrKey}"
	return e.PATCH(endpoint, workspaceIdOrAlias, projectIdOrAlias, schemaId, fieldIdOrKey)
}

func iAPIFieldDelete(e *httpexpect.Expect, workspaceIdOrAlias any, projectIdOrAlias any, schemaId any, fieldIdOrKey any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/schemata/{schemaId}/fields/{fieldIdOrKey}"
	return e.DELETE(endpoint, workspaceIdOrAlias, projectIdOrAlias, schemaId, fieldIdOrKey)
}

// GET /projects/{projectIdOrAlias}/schemata
func TestIntegrationSchemaFilterAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIModelFilter(e, wId0, id.NewProjectID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIModelFilter(e, wId0, id.NewProjectID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIModelFilter(e, wId0, id.NewProjectID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIModelFilter(e, wId0, id.NewProjectID()).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 0).
		WithQuery("perPage", 5).
		WithQuery("sort", "createdAt").
		WithQuery("dir", "asc").
		Expect().
		Status(http.StatusNotFound)

	assertRes := func(t *testing.T, res *httpexpect.Response) {
		t.Helper()

		models := res.Status(http.StatusOK).
			JSON().
			Object().
			HasValue("page", 1).
			HasValue("perPage", 10).
			HasValue("totalCount", 7).
			Value("models").
			Array()
		models.Length().IsEqual(7)

		obj0 := models.Value(0).Object()
		obj0.
			HasValue("id", mId0.String()).
			HasValue("name", "m0").
			HasValue("description", "m0 desc").
			HasValue("key", ikey0.String()).
			HasValue("projectId", pid).
			HasValue("schemaId", sid0)

		obj1 := models.Value(1).Object()
		obj1.
			HasValue("id", mId1.String()).
			HasValue("name", "m1").
			HasValue("description", "m1 desc").
			HasValue("key", ikey1.String()).
			HasValue("projectId", pid).
			HasValue("schemaId", sid1)

		obj1.Value("createdAt").NotNull()
		obj1.Value("updatedAt").NotNull()
		obj1.Value("lastModified").NotNull()

		obj2 := models.Value(2).Object()
		obj2.
			HasValue("id", mId2.String()).
			HasValue("name", "m2").
			HasValue("description", "m2 desc").
			HasValue("key", ikey2.String()).
			HasValue("projectId", pid).
			HasValue("schemaId", sid2)

		obj2.Value("createdAt").NotNull()
		obj2.Value("updatedAt").NotNull()
		obj2.Value("lastModified").NotNull()
	}

	assertRes(t, iAPIModelFilter(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 10).
		WithQuery("sort", "createdAt").
		WithQuery("dir", "asc").
		Expect())

	assertRes(t, iAPIModelFilter(e, wId0, palias).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 10).
		WithQuery("sort", "createdAt").
		WithQuery("dir", "asc").
		Expect())

	res := iAPIModelFilter(e, wId0, palias).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 10).
		WithQuery("keyword", "m1").
		WithQuery("sort", "createdAt").
		WithQuery("dir", "asc").
		Expect()

	models := res.Status(http.StatusOK).
		JSON().
		Object().
		HasValue("page", 1).
		HasValue("perPage", 10).
		HasValue("totalCount", 1).
		Value("models").
		Array()
	models.Length().IsEqual(1)

	obj1 := models.Value(0).Object()
	obj1.
		HasValue("id", mId1.String()).
		HasValue("name", "m1").
		HasValue("description", "m1 desc").
		HasValue("key", ikey1.String()).
		HasValue("projectId", pid).
		HasValue("schemaId", sid1)

	obj1.Value("createdAt").NotNull()
	obj1.Value("updatedAt").NotNull()
	obj1.Value("lastModified").NotNull()
}

// GET /projects/{projectIdOrAlias}/schemata with sorting
func TestIntegrationSchemaFilterSorting(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	// createdAt and ascending
	res := iAPIModelFilter(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 10).
		WithQuery("sort", "createdAt").
		WithQuery("dir", "asc").
		Expect()
	res.Status(http.StatusOK)
	models := res.JSON().
		Object().
		Value("models").
		Array()

	models.Value(0).Object().Value("id").String().IsEqual(mId0.String())
	models.Value(1).Object().Value("id").String().IsEqual(mId1.String())
	models.Value(2).Object().Value("id").String().IsEqual(mId2.String())
	models.Value(3).Object().Value("id").String().IsEqual(mId3.String())
	models.Value(4).Object().Value("id").String().IsEqual(mId4.String())
	models.Value(5).Object().Value("id").String().IsEqual(mId5.String())
	models.Value(6).Object().Value("id").String().IsEqual(dvmId.String())
	// createdAt and descending
	res = iAPIModelFilter(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 10).
		WithQuery("sort", "createdAt").
		WithQuery("dir", "desc").
		Expect()
	res.Status(http.StatusOK)
	models = res.JSON().
		Object().
		Value("models").
		Array()

	models.Value(0).Object().Value("id").String().IsEqual(dvmId.String())
	models.Value(1).Object().Value("id").String().IsEqual(mId5.String())
	models.Value(2).Object().Value("id").String().IsEqual(mId4.String())
	models.Value(3).Object().Value("id").String().IsEqual(mId3.String())
	models.Value(4).Object().Value("id").String().IsEqual(mId2.String())
	models.Value(5).Object().Value("id").String().IsEqual(mId1.String())
	models.Value(6).Object().Value("id").String().IsEqual(mId0.String())
	// updatedAt and ascending
	res = iAPIModelFilter(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 10).
		WithQuery("sort", "updatedAt").
		WithQuery("dir", "asc").
		Expect()
	res.Status(http.StatusOK)
	models = res.JSON().
		Object().
		Value("models").
		Array()
	models.Value(0).Object().Value("id").String().IsEqual(mId0.String())
	models.Value(1).Object().Value("id").String().IsEqual(mId1.String())
	models.Value(2).Object().Value("id").String().IsEqual(mId2.String())
	models.Value(3).Object().Value("id").String().IsEqual(mId3.String())
	models.Value(4).Object().Value("id").String().IsEqual(mId4.String())
	models.Value(5).Object().Value("id").String().IsEqual(mId5.String())
	models.Value(6).Object().Value("id").String().IsEqual(dvmId.String())

	// updatedAt and descending
	res = iAPIModelFilter(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 10).
		WithQuery("sort", "updatedAt").
		WithQuery("dir", "desc").
		Expect()
	res.Status(http.StatusOK)
	models = res.JSON().
		Object().
		Value("models").
		Array()
	models.Value(0).Object().Value("id").String().IsEqual(dvmId.String())
	models.Value(1).Object().Value("id").String().IsEqual(mId5.String())
	models.Value(2).Object().Value("id").String().IsEqual(mId4.String())
	models.Value(3).Object().Value("id").String().IsEqual(mId3.String())
	models.Value(4).Object().Value("id").String().IsEqual(mId2.String())
	models.Value(5).Object().Value("id").String().IsEqual(mId1.String())
	models.Value(6).Object().Value("id").String().IsEqual(mId0.String())

	// if no sort is provided default to createdAt and descending
	res = iAPIModelFilter(e, wId0, pid).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 10).
		Expect()
	res.Status(http.StatusOK)
	models = res.JSON().
		Object().
		Value("models").
		Array()
	models.Value(0).Object().Value("id").String().IsEqual(dvmId.String())
	models.Value(1).Object().Value("id").String().IsEqual(mId5.String())
	models.Value(2).Object().Value("id").String().IsEqual(mId4.String())
	models.Value(3).Object().Value("id").String().IsEqual(mId3.String())
	models.Value(4).Object().Value("id").String().IsEqual(mId2.String())
	models.Value(5).Object().Value("id").String().IsEqual(mId1.String())
	models.Value(6).Object().Value("id").String().IsEqual(mId0.String())
}

// POST /api/models/{modelId}/fields
func TestIntegrationFieldCreateAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIFieldCreate(e, wId0, pid, id.NewSchemaID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIFieldCreate(e, wId0, pid, id.NewSchemaID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIFieldCreate(e, wId0, pid, id.NewSchemaID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIFieldCreate(e, wId0, pid, id.NewSchemaID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	// key cannot be used
	iAPIFieldCreate(e, wId0, pid, ikey1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusBadRequest)

	// an unknown field type is rejected
	iAPIFieldCreate(e, wId0, pid, sid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"key": "unknown", "type": "unknown", "multiple": false, "required": false}).
		Expect().
		Status(http.StatusBadRequest).
		JSON().
		IsEqual(map[string]any{"error": "invalid type property"})

	// region text
	res := iAPIFieldCreate(e, wId0, pid, sid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"key":      "テスト",
			"type":     "text",
			"multiple": false,
			"required": false,
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.ContainsKey("id")

	res = iAPIModelGet(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.ContainsSubset(map[string]any{
		"name":        "m1",
		"id":          mId1.String(),
		"description": "m1 desc",
		"key":         ikey1.String(),
		"projectId":   pid,
		"schemaId":    sid1,
	})

	res.Value("createdAt").NotNull()
	res.Value("updatedAt").NotNull()
	res.Value("lastModified").NotNull()
	resf := res.Value("schema").Object().Value("fields").Array()
	resf.Length().IsEqual(3)
	resf.Value(2).Object().ContainsSubset(map[string]any{
		// "id":    "", // generated
		"key":      "テスト",
		"type":     "text",
		"required": false,
	})
	// endregion

	//region bool
	res = iAPIFieldCreate(e, wId0, pid, sid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"key":      "fKey1",
			"type":     "bool",
			"multiple": false,
			"required": false,
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.ContainsKey("id")

	res = iAPIModelGet(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.HasValue("id", mId1.String()).
		HasValue("name", "m1").
		HasValue("description", "m1 desc").
		HasValue("key", ikey1.String()).
		HasValue("projectId", pid).
		HasValue("schemaId", sid1)

	res.Value("createdAt").NotNull()
	res.Value("updatedAt").NotNull()
	res.Value("lastModified").NotNull()
	resf = res.Value("schema").Object().Value("fields").Array()
	resf.Length().IsEqual(4)
	resf.Value(3).Object().ContainsSubset(map[string]any{
		// "id":    "", // generated
		"key":      "fKey1",
		"type":     "bool",
		"required": false,
	})
	// endregion

	//region number
	res = iAPIFieldCreate(e, wId0, pid, sid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"key":      "fKey2",
			"type":     "number",
			"multiple": false,
			"required": false,
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.ContainsKey("id")

	res = iAPIModelGet(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.HasValue("id", mId1.String()).
		HasValue("name", "m1").
		HasValue("description", "m1 desc").
		HasValue("key", ikey1.String()).
		HasValue("projectId", pid).
		HasValue("schemaId", sid1)

	res.Value("createdAt").NotNull()
	res.Value("updatedAt").NotNull()
	res.Value("lastModified").NotNull()
	resf = res.Value("schema").Object().Value("fields").Array()
	resf.Length().IsEqual(5)
	resf.Value(4).Object().ContainsSubset(map[string]any{
		// "id":    "", // generated
		"key":      "fKey2",
		"type":     "number",
		"required": false,
	})
	// endregion

	// region GeoObject
	res = iAPIFieldCreate(e, wId0, pid, sid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"key":      "fKey3",
			"type":     "geometryObject",
			"multiple": false,
			"required": false,
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.ContainsKey("id")

	res = iAPIModelGet(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	res.HasValue("id", mId1.String()).
		HasValue("name", "m1").
		HasValue("description", "m1 desc").
		HasValue("key", ikey1.String()).
		HasValue("projectId", pid).
		HasValue("schemaId", sid1)

	res.Value("createdAt").NotNull()
	res.Value("updatedAt").NotNull()
	res.Value("lastModified").NotNull()
	// endregion
}

func TestIntegrationFieldCreateTypes(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	// a date field is returned as "date", not "datetime"
	iAPIFieldCreate(e, wId0, pid, sid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"key": "date-field", "type": "date", "multiple": false, "required": false}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("type", "date")

	// types outside the fieldCreateType enum are rejected with 400
	for _, tp := range []string{"richText", "reference", "group"} {
		iAPIFieldCreate(e, wId0, pid, sid1).
			WithHeader("authorization", "Bearer "+secret).
			WithJSON(map[string]any{"key": tp + "-field", "type": tp, "multiple": false, "required": false}).
			Expect().
			Status(http.StatusBadRequest).
			JSON().
			IsEqual(map[string]any{"error": "invalid type property"})
	}
}

// PATCH /api/models/{modelId}/fields/{FieldIdOrKey}
func TestIntegrationFieldUpdateAPI(t *testing.T) {
	e, r, _ := StartServerWithRepos(t, &app.Config{}, true, baseSeeder)

	obj := iAPIFieldCreate(e, wId0, pid, sid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"key":      "fKey1",
			"type":     "bool",
			"multiple": false,
			"required": false,
		}).
		Expect().
		Status(http.StatusOK)
	fId := obj.JSON().Object().Value("id").String().Raw()

	iAPIFieldUpdate(e, wId0, pid, id.NewModelID(), id.NewFieldID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIFieldUpdate(e, wId0, pid, id.NewSchemaID(), id.NewFieldID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIFieldUpdate(e, wId0, pid, id.NewSchemaID(), id.NewFieldID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIFieldUpdate(e, wId0, pid, id.NewSchemaID(), id.NewFieldID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	iAPIFieldUpdate(e, wId0, pid, id.NewSchemaID(), fId).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	// model key cannot be used
	iAPIFieldUpdate(e, wId0, pid, ikey1, fId).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusBadRequest)

	iAPIFieldUpdate(e, wId0, pid, sid1, fId).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"key":      "fKey1Updated",
			"multiple": true,
			"required": true,
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", fId).
		HasValue("key", "fKey1Updated").
		HasValue("type", "bool").
		HasValue("multiple", true).
		HasValue("required", true)

	iAPIFieldUpdate(e, wId0, pid, sid1, "fKey1Updated").
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"key":      "fKey1Updated1",
			"type":     "bool",
			"multiple": true,
			"required": true,
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", fId).
		HasValue("key", "fKey1Updated1").
		HasValue("type", "bool").
		HasValue("multiple", true).
		HasValue("required", true)

	obj1 := iAPIModelGet(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", mId1.String()).
		HasValue("name", "m1").
		HasValue("description", "m1 desc").
		HasValue("key", ikey1.String()).
		HasValue("projectId", pid).
		HasValue("schemaId", sid1)

	obj1.Value("createdAt").NotNull()
	obj1.Value("updatedAt").NotNull()
	obj1.Value("lastModified").NotNull()

	ctx := context.Background()

	// only the values sent in the body change: unique, the title field and the display name are kept
	s, err := r.Schema.FindByID(ctx, sid1)
	require.NoError(t, err)
	s.Field(fId1).SetUnique(true)
	s.Field(fId1).SetName("Title Display")
	require.NoError(t, r.Schema.Save(ctx, s))

	iAPIFieldUpdate(e, wId0, pid, sid1, fId1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"required": true}).
		Expect().
		Status(http.StatusOK)

	s, err = r.Schema.FindByID(ctx, sid1)
	require.NoError(t, err)
	assert.True(t, s.Field(fId1).Unique())
	require.NotNil(t, s.TitleField())
	assert.Equal(t, fId1, *s.TitleField())

	iAPIFieldUpdate(e, wId0, pid, sid1, fId1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"key": "title-key-updated"}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("key", "title-key-updated").
		HasValue("name", "Title Display")

	// reference field
	iAPIFieldUpdate(e, wId0, pid, sid2, fId3).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"required": true}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", fId3.String()).
		HasValue("required", true)

	iAPIFieldUpdate(e, wId0, pid, sid2, fId3).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"multiple": true}).
		Expect().
		Status(http.StatusBadRequest)

	// group field
	gsid := iAPIModelGet(e, wId0, pid, mId3).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("schemaId").
		String().
		Raw()
	iAPIFieldUpdate(e, wId0, pid, gsid, fId6).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"required": true}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", fId6.String()).
		HasValue("required", true)

	// duplicate key in the same schema is rejected; the field's own key is accepted
	iAPIFieldUpdate(e, wId0, pid, sid1, fId2).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"key": "title-key-updated"}).
		Expect().
		Status(http.StatusBadRequest)

	iAPIFieldUpdate(e, wId0, pid, sid1, fId1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{"key": "title-key-updated"}).
		Expect().
		Status(http.StatusOK)
}

// DELETE /api/models/{modelId}/fields/{FieldIdOrKey}
func TestIntegrationFieldDeleteAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	obj := iAPIFieldCreate(e, wId0, pid, sid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"key":      "fKey1",
			"type":     "bool",
			"multiple": false,
			"required": false,
		}).
		Expect().
		Status(http.StatusOK)
	fId := obj.JSON().Object().Value("id").String().Raw()

	iAPIFieldDelete(e, wId0, pid, id.NewSchemaID(), id.NewFieldID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIFieldDelete(e, wId0, pid, id.NewSchemaID(), id.NewFieldID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIFieldDelete(e, wId0, pid, id.NewSchemaID(), id.NewFieldID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIFieldDelete(e, wId0, pid, id.NewSchemaID(), id.NewFieldID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	iAPIFieldDelete(e, wId0, pid, id.NewSchemaID(), fId).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	// model key cannot be used
	iAPIFieldDelete(e, wId0, pid, ikey1, fId).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusBadRequest)

	iAPIFieldDelete(e, wId0, pid, sid1, fId).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", fId)

	obj = iAPIFieldCreate(e, wId0, pid, sid1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"key":      "fKey1",
			"type":     "bool",
			"multiple": false,
			"required": false,
		}).
		Expect().
		Status(http.StatusOK)
	fId = obj.JSON().Object().Value("id").String().Raw()

	iAPIFieldDelete(e, wId0, pid, sid1, "fKey1").
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", fId)

	obj1 := iAPIModelGet(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", mId1.String()).
		HasValue("name", "m1").
		HasValue("description", "m1 desc").
		HasValue("key", ikey1.String()).
		HasValue("projectId", pid).
		HasValue("schemaId", sid1)

	obj1.Value("createdAt").NotNull()
	obj1.Value("updatedAt").NotNull()
	obj1.Value("lastModified").NotNull()
}

// POST /api/projects/{projectIdOrAlias}/models/{modelIdOrKey}/fields

// PATCH /api/projects/{projectIdOrAlias}/models/{modelIdOrKey}/fields/{FieldIdOrKey}

// DELETE /api/projects/{projectIdOrAlias}/models/{modelIdOrKey}/fields/{FieldIdOrKey}
