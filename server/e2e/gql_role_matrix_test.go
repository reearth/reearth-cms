package e2e

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/stretchr/testify/require"
)

// TestRoleMatrix records what each role can do through the GraphQL API today.
// Roles come from requestAccessSeeder; each case acts on fresh objects made by the Owner.

type rmRole struct {
	name string
	id   accountdomain.UserID
}

var (
	rmOwner      = rmRole{"Owner", uId1}
	rmMaintainer = rmRole{"Maintainer", uId4}
	rmWriter     = rmRole{"Writer", uWriter}
	rmReader     = rmRole{"Reader", uReader}
	rmOutside    = rmRole{"Outside", uOutside}

	rmRoles = []rmRole{rmOwner, rmMaintainer, rmWriter, rmReader, rmOutside}

	rmOwnerUp      = []rmRole{rmOwner}
	rmMaintainerUp = []rmRole{rmOwner, rmMaintainer}
	rmWriterUp     = []rmRole{rmOwner, rmMaintainer, rmWriter}
)

// rmFixture holds the objects a case acts on. The Owner creates all of them.
type rmFixture struct {
	projectID, emptyProjectID string
	modelID, model2ID         string
	schemaID, fieldID         string
	itemID                    string
	item2ID, item2Version     string
	groupID, viewID, view2ID  string
	assetID                   string
	requestID                 string
	threadID, commentID       string
	apiKeyID                  string
}

var rmSeq int

func rmSetup(t *testing.T, e *httpexpect.Expect) rmFixture {
	t.Helper()
	rmSeq++
	n := rmSeq
	var f rmFixture

	f.projectID, _ = createProject(e, wId.String(), "rm", "rm", fmt.Sprintf("rm-p-%03d", n))
	f.emptyProjectID, _ = createProject(e, wId.String(), "rm-empty", "rm-empty", fmt.Sprintf("rm-e-%03d", n))
	// API keys can only be created on a private project.
	rmMust(t, e, `mutation($id: ID!) { updateProject(input: {projectId: $id, accessibility: {visibility: PRIVATE}}) { project { id } } }`,
		map[string]any{"id": f.projectID})

	f.modelID, _ = createModel(e, f.projectID, "m1", "m1", "rm-m1")
	f.model2ID, _ = createModel(e, f.projectID, "m2", "m2", "rm-m2")
	f.fieldID, _ = createField(e, f.modelID, "text", "text", "text",
		false, false, false, false, "Text", map[string]any{"text": map[string]any{}})
	f.schemaID, _, _ = getModel(e, f.modelID)
	f.itemID, _ = createItem(e, f.modelID, f.schemaID, nil, []map[string]any{
		{"schemaFieldId": f.fieldID, "value": "owner item", "type": "Text"},
	})
	// item2 is only edited by the "update" case, so its version stays current.
	var item2 *httpexpect.Value
	f.item2ID, item2 = createItem(e, f.modelID, f.schemaID, nil, []map[string]any{
		{"schemaFieldId": f.fieldID, "value": "owner item 2", "type": "Text"},
	})
	f.item2Version = item2.Path("$.data.createItem.item.version").String().Raw()
	f.groupID, _ = createGroup(e, f.projectID, "g1", "g1", "rm-g1")
	f.viewID, _ = createView(e, f.projectID, f.modelID, "v1", nil, nil, nil)
	// A model must keep at least one view, so deleting v1 needs v2.
	f.view2ID, _ = createView(e, f.projectID, f.modelID, "v2", nil, nil, nil)
	f.assetID, _ = createAsset(e, f.projectID, "rm.json", "application/json", []byte(`{"a":1}`), true, "", "", "")

	d := rmMust(t, e, `mutation($projectId: ID!, $itemId: ID!, $reviewers: [ID!]) {
		createRequest(input: {projectId: $projectId, title: "owner request", reviewersId: $reviewers, items: [{itemId: $itemId}]}) { request { id } }
	}`, map[string]any{"projectId": f.projectID, "itemId": f.itemID, "reviewers": []string{uId1.String(), uId4.String()}})
	f.requestID = rmGet(d, "createRequest", "request", "id")

	d = rmMust(t, e, `mutation($workspaceId: ID!, $resourceId: ID!) {
		createThreadWithComment(input: {workspaceId: $workspaceId, resourceId: $resourceId, resourceType: ITEM, content: "owner comment"}) { thread { id } comment { id } }
	}`, map[string]any{"workspaceId": wId.String(), "resourceId": f.itemID})
	f.threadID = rmGet(d, "createThreadWithComment", "thread", "id")
	f.commentID = rmGet(d, "createThreadWithComment", "comment", "id")

	d = rmMust(t, e, `mutation($projectId: ID!) {
		createAPIKey(input: {projectId: $projectId, name: "k", description: "k", publication: {publicModels: [], publicAssets: false}}) { apiKey { id } }
	}`, map[string]any{"projectId": f.projectID})
	f.apiKeyID = rmGet(d, "createAPIKey", "apiKey", "id")

	require.NotEmpty(t, f.itemID)
	require.NotEmpty(t, f.assetID)
	return f
}

// rmMust runs a setup request as the Owner and fails the case if it returns errors.
func rmMust(t *testing.T, e *httpexpect.Expect, query string, vars map[string]any) map[string]any {
	t.Helper()
	raw := gqlAs(e, uId1, query, vars).Raw()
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

// rmUploadAs creates an asset as the given user with a multipart upload.
func rmUploadAs(e *httpexpect.Expect, userID accountdomain.UserID, projectID string) map[string]any {
	ops := fmt.Sprintf(`{"query":"mutation($input: CreateAssetInput!) { createAsset(input: $input) { asset { id } } }","variables":{"input":{"projectId":%q,"file":null,"skipDecompression":true}}}`, projectID)
	return e.POST("/api/graphql").
		WithHeader("Origin", "https://example.com").
		WithHeader("X-Reearth-Debug-User", userID.String()).
		WithMultipart().
		WithFormField("operations", ops).
		WithFormField("map", `{"0": ["variables.input.file"]}`).
		WithFile("0", "rm.json", strings.NewReader(`{"a":1}`)).
		Expect().
		Status(http.StatusOK).
		JSON().Object().Raw()
}

type rmAction struct {
	usecase string
	name    string
	query   string
	vars    func(f rmFixture) map[string]any
	// run replaces query and vars for actions that are not a plain JSON request.
	run     func(e *httpexpect.Expect, as accountdomain.UserID, f rmFixture) map[string]any
	allowed []rmRole
	// errors lists roles that currently get a non-permission error (a known bug).
	errors []rmRole
	note   string
}

var rmActions = []rmAction{
	// ---- Project ----
	{
		usecase: "project", name: "create a project",
		query: `mutation($w: ID!, $a: String!) { createProject(input: {workspaceId: $w, name: "x", description: "x", alias: $a}) { project { id } } }`,
		vars: func(f rmFixture) map[string]any {
			return map[string]any{"w": wId.String(), "a": "rm-new-" + f.projectID[len(f.projectID)-8:]}
		},
		allowed: rmWriterUp,
	},
	{
		usecase: "project", name: "rename a project",
		query:   `mutation($id: ID!) { updateProject(input: {projectId: $id, name: "renamed"}) { project { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.projectID} },
		allowed: rmWriterUp,
		note:    "conflict: the CMS UI allows Maintainer and up; Dashboard allows Writer",
	},
	{
		usecase: "project", name: "change project visibility",
		query:   `mutation($id: ID!) { updateProject(input: {projectId: $id, accessibility: {visibility: PUBLIC}}) { project { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.projectID} },
		allowed: rmMaintainerUp,
		note:    "conflict: the UI shows it to Writers",
	},
	{
		usecase: "project", name: "change publication settings (Public API)",
		query:   `mutation($id: ID!) { updateProject(input: {projectId: $id, accessibility: {publication: {publicModels: [], publicAssets: true}}}) { project { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.projectID} },
		allowed: rmMaintainerUp,
		note:    "conflict: the UI shows it to Writers",
	},
	{
		usecase: "project", name: "delete a project",
		query:   `mutation($id: ID!) { deleteProject(input: {projectId: $id}) { projectId } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.emptyProjectID} },
		allowed: rmWriterUp,
	},
	{
		usecase: "project", name: "create an API key",
		query:   `mutation($id: ID!) { createAPIKey(input: {projectId: $id, name: "x", description: "x", publication: {publicModels: [], publicAssets: false}}) { apiKey { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.projectID} },
		allowed: rmMaintainerUp,
		note:    "conflict: the UI shows it to Writers",
	},
	{
		usecase: "project", name: "update an API key",
		query:   `mutation($p: ID!, $id: ID!) { updateAPIKey(input: {projectId: $p, id: $id, name: "renamed"}) { apiKey { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"p": f.projectID, "id": f.apiKeyID} },
		allowed: rmMaintainerUp,
	},
	{
		usecase: "project", name: "regenerate an API key",
		query:   `mutation($p: ID!, $id: ID!) { regenerateAPIKey(input: {projectId: $p, id: $id}) { apiKey { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"p": f.projectID, "id": f.apiKeyID} },
		allowed: rmOwnerUp,
		note:    "conflict: the UI shows it to Maintainers",
	},
	{
		usecase: "project", name: "delete an API key",
		query:   `mutation($p: ID!, $id: ID!) { deleteAPIKey(input: {projectId: $p, id: $id}) { apiKeyId } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"p": f.projectID, "id": f.apiKeyID} },
		allowed: rmMaintainerUp,
	},

	// ---- Model ----
	{
		usecase: "model", name: "create a model",
		query:   `mutation($p: ID!) { createModel(input: {projectId: $p, name: "m3", description: "m3", key: "rm-m3"}) { model { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"p": f.projectID} },
		allowed: rmWriterUp,
	},
	{
		usecase: "model", name: "update a model",
		query:   `mutation($id: ID!) { updateModel(input: {modelId: $id, name: "renamed"}) { model { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.modelID} },
		allowed: rmWriterUp,
	},
	{
		usecase: "model", name: "turn model posting on",
		query:   `mutation($id: ID!) { updateModel(input: {modelId: $id, postingSettings: {enabled: true}}) { model { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.modelID} },
		allowed: rmMaintainerUp,
	},
	{
		usecase: "model", name: "reorder models",
		query:   `mutation($ids: [ID!]!) { updateModelsOrder(input: {modelIds: $ids}) { models { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"ids": []string{f.model2ID, f.modelID}} },
		allowed: rmWriterUp,
	},
	{
		usecase: "model", name: "delete a model",
		query:   `mutation($id: ID!) { deleteModel(input: {modelId: $id}) { modelId } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.model2ID} },
		allowed: rmWriterUp,
	},

	// ---- Schema fields ----
	{
		usecase: "field", name: "create a field",
		query:   `mutation($m: ID!) { createField(input: {modelId: $m, type: Text, title: "t2", key: "t2", multiple: false, unique: false, required: false, isTitle: false, typeProperty: {text: {}}}) { field { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"m": f.modelID} },
		allowed: rmWriterUp,
	},
	{
		usecase: "field", name: "update a field",
		query:   `mutation($m: ID!, $id: ID!) { updateField(input: {modelId: $m, fieldId: $id, title: "renamed"}) { field { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"m": f.modelID, "id": f.fieldID} },
		allowed: rmWriterUp,
	},
	{
		usecase: "field", name: "delete a field",
		query:   `mutation($m: ID!, $id: ID!) { deleteField(input: {modelId: $m, fieldId: $id}) { fieldId } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"m": f.modelID, "id": f.fieldID} },
		allowed: rmWriterUp,
	},

	// ---- Group ----
	{
		usecase: "group", name: "create a group",
		query:   `mutation($p: ID!) { createGroup(input: {projectId: $p, name: "g2", key: "rm-g2"}) { group { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"p": f.projectID} },
		allowed: rmMaintainerUp,
		note:    "conflict: the UI shows it to Writers",
	},
	{
		usecase: "group", name: "update a group",
		query:   `mutation($id: ID!) { updateGroup(input: {groupId: $id, name: "renamed"}) { group { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.groupID} },
		allowed: rmMaintainerUp,
		note:    "conflict: the UI shows it to Writers",
	},
	{
		usecase: "group", name: "reorder groups",
		query:   `mutation($ids: [ID!]!) { updateGroupsOrder(input: {groupIds: $ids}) { groups { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"ids": []string{f.groupID}} },
		allowed: rmMaintainerUp,
		errors:  []rmRole{rmOutside},
		note:    "bug: crashes with \"internal system error\" when the caller cannot see the groups (group.go UpdateOrder reads g[0] of an empty list)",
	},
	{
		usecase: "group", name: "delete a group",
		query:   `mutation($id: ID!) { deleteGroup(input: {groupId: $id}) { groupId } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.groupID} },
		allowed: rmMaintainerUp,
		note:    "conflict: the UI shows it to Writers",
	},

	// ---- View ----
	{
		usecase: "view", name: "create a view",
		query:   `mutation($p: ID!, $m: ID!) { createView(input: {projectId: $p, modelId: $m, name: "v2"}) { view { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"p": f.projectID, "m": f.modelID} },
		allowed: rmMaintainerUp,
	},
	{
		usecase: "view", name: "update a view",
		query:   `mutation($id: ID!) { updateView(input: {viewId: $id, name: "renamed"}) { view { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.viewID} },
		allowed: rmMaintainerUp,
	},
	{
		usecase: "view", name: "reorder views",
		query:   `mutation($ids: [ID!]!) { updateViewsOrder(input: {viewIds: $ids}) { views { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"ids": []string{f.view2ID, f.viewID}} },
		allowed: rmMaintainerUp,
	},
	{
		usecase: "view", name: "delete a view",
		query:   `mutation($id: ID!) { deleteView(input: {viewId: $id}) { viewId } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.viewID} },
		allowed: rmMaintainerUp,
	},

	// ---- Item ----
	{
		usecase: "item", name: "create an item",
		query: `mutation($m: ID!, $s: ID!, $f: ID!) { createItem(input: {modelId: $m, schemaId: $s, fields: [{schemaFieldId: $f, value: "x", type: Text}]}) { item { id } } }`,
		vars: func(f rmFixture) map[string]any {
			return map[string]any{"m": f.modelID, "s": f.schemaID, "f": f.fieldID}
		},
		allowed: rmWriterUp,
	},
	{
		usecase: "item", name: "update someone else's item",
		query: `mutation($id: ID!, $v: String, $f: ID!) { updateItem(input: {itemId: $id, version: $v, fields: [{schemaFieldId: $f, value: "edited", type: Text}]}) { item { id } } }`,
		vars: func(f rmFixture) map[string]any {
			return map[string]any{"id": f.item2ID, "v": f.item2Version, "f": f.fieldID}
		},
		allowed: rmMaintainerUp,
	},
	{
		usecase: "item", name: "publish someone else's item",
		query:   `mutation($id: ID!) { publishItem(input: {itemIds: [$id]}) { items { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.itemID} },
		allowed: rmWriterUp,
		note:    "Writers can publish any item, though they can edit only their own",
	},
	{
		usecase: "item", name: "unpublish someone else's item",
		query:   `mutation($id: ID!) { unpublishItem(input: {itemIds: [$id]}) { items { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.itemID} },
		allowed: rmWriterUp,
	},
	{
		usecase: "item", name: "delete someone else's item",
		query:   `mutation($id: ID!) { deleteItem(input: {itemId: $id}) { itemId } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.itemID} },
		allowed: rmMaintainerUp,
	},

	// ---- Asset ----
	{
		usecase: "asset", name: "upload an asset",
		run: func(e *httpexpect.Expect, as accountdomain.UserID, f rmFixture) map[string]any {
			return rmUploadAs(e, as, f.projectID)
		},
		allowed: rmWriterUp,
	},
	{
		usecase: "asset", name: "update someone else's asset",
		query:   `mutation($id: ID!) { updateAsset(input: {id: $id, previewType: UNKNOWN}) { asset { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.assetID} },
		allowed: rmMaintainerUp,
	},
	{
		usecase: "asset", name: "delete someone else's asset",
		query:   `mutation($id: ID!) { deleteAsset(input: {assetId: $id}) { assetId } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.assetID} },
		allowed: rmMaintainerUp,
	},

	// ---- Request ----
	{
		usecase: "request", name: "create a request",
		query:   `mutation($p: ID!, $i: ID!) { createRequest(input: {projectId: $p, title: "x", items: [{itemId: $i}]}) { request { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"p": f.projectID, "i": f.itemID} },
		allowed: rmWriterUp,
	},
	{
		usecase: "request", name: "update someone else's request",
		query:   `mutation($id: ID!) { updateRequest(input: {requestId: $id, title: "edited"}) { request { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.requestID} },
		allowed: rmMaintainerUp,
	},
	{
		usecase: "request", name: "approve a request (as a reviewer)",
		query:   `mutation($id: ID!) { approveRequest(input: {requestId: $id}) { request { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"id": f.requestID} },
		allowed: rmMaintainerUp,
	},
	{
		usecase: "request", name: "close someone else's request",
		query:   `mutation($p: ID!, $id: ID!) { deleteRequest(input: {projectId: $p, requestsId: [$id]}) { requests } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"p": f.projectID, "id": f.requestID} },
		allowed: rmWriterUp,
	},

	// ---- Comment ----
	{
		usecase: "comment", name: "start a comment thread",
		query:   `mutation($w: ID!, $r: ID!) { createThreadWithComment(input: {workspaceId: $w, resourceId: $r, resourceType: REQUEST, content: "x"}) { thread { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"w": wId.String(), "r": f.requestID} },
		allowed: rmWriterUp,
	},
	{
		usecase: "comment", name: "add a comment",
		query:   `mutation($t: ID!) { addComment(input: {threadId: $t, content: "x"}) { comment { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"t": f.threadID} },
		allowed: rmWriterUp,
	},
	{
		usecase: "comment", name: "edit someone else's comment",
		query:   `mutation($t: ID!, $c: ID!) { updateComment(input: {threadId: $t, commentId: $c, content: "edited"}) { comment { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"t": f.threadID, "c": f.commentID} },
		allowed: rmWriterUp,
		note:    "conflict: the UI limits Writers to their own comments",
	},
	{
		usecase: "comment", name: "delete someone else's comment",
		query:   `mutation($t: ID!, $c: ID!) { deleteComment(input: {threadId: $t, commentId: $c}) { thread { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"t": f.threadID, "c": f.commentID} },
		allowed: rmWriterUp,
		note:    "conflict: the UI limits Writers to their own comments",
	},

	// ---- Workspace settings ----
	{
		usecase: "workspace settings", name: "update workspace settings",
		query:   `mutation($w: ID!) { updateWorkspaceSettings(input: {id: $w, tiles: {resources: [], enabled: false}}) { workspaceSettings { id } } }`,
		vars:    func(f rmFixture) map[string]any { return map[string]any{"w": wId.String()} },
		allowed: rmMaintainerUp,
	},
}

func TestRoleMatrix(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, requestAccessSeeder)

	for _, a := range rmActions {
		want := map[string]string{}
		for _, r := range rmRoles {
			want[r.name] = "denied"
		}
		for _, r := range a.allowed {
			want[r.name] = "allowed"
		}
		for _, r := range a.errors {
			want[r.name] = "error"
		}

		for _, r := range rmRoles {
			want := want[r.name]
			t.Run(a.usecase+"/"+a.name+"/"+r.name, func(t *testing.T) {
				f := rmSetup(t, e)

				var raw map[string]any
				if a.run != nil {
					raw = a.run(e, r.id, f)
				} else {
					raw = gqlAs(e, r.id, a.query, a.vars(f)).Raw()
				}
				got := rmOutcome(raw)

				// One greppable line per case: grep MATRIX in the -v output for the full table.
				t.Logf("MATRIX | %s | %s | %s | got=%s | want=%s | %s",
					a.usecase, a.name, r.name, got, want, rmMatch(got == want))

				if got != want {
					t.Errorf("%s / %s as %s: got %s, want %s (errors: %v) %s",
						a.usecase, a.name, r.name, got, want, raw["errors"], a.note)
				}
			})
		}
	}
}

// rmDeniedMessages are the errors that mean the caller may not do the action, or
// cannot see the object. Messages follow the user's language, so both English and
// Japanese are listed.
var rmDeniedMessages = map[string]bool{
	"operation denied":            true,
	"操作が拒否されました。":                 true,
	"invalid operator":            true,
	"not found":                   true,
	"one or more items not found": true,
}

// rmOutcome is "allowed" when the request has no errors, "denied" when it fails
// with a permission error or cannot see the object, and "error" for any other
// failure, so a broken setup is never mistaken for a permission check.
func rmOutcome(raw map[string]any) string {
	errs, _ := raw["errors"].([]any)
	if len(errs) == 0 {
		return "allowed"
	}
	for _, e := range errs {
		m, _ := e.(map[string]any)
		msg, _ := m["message"].(string)
		if !rmDeniedMessages[msg] {
			return "error"
		}
	}
	return "denied"
}

func rmMatch(ok bool) string {
	if ok {
		return "OK"
	}
	return "MISMATCH"
}
