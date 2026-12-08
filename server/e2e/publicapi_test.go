package e2e

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gavv/httpexpect/v2"
	"github.com/google/uuid"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/asset"
	"github.com/reearth/reearth-cms/server/pkg/group"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/account/accountdomain/workspace"
	"github.com/samber/lo"
)

var (
	pApiW1Id      = id.NewWorkspaceID()
	pApiW1Alias   = "test-workspace"
	pApiP1Id      = id.NewProjectID()
	pApiP1Alias   = "test-project"
	pApiP1A1Id    = id.NewAssetID()
	pApiA1UUID    = uuid.NewString()
	pApiP1A2Id    = id.NewAssetID()
	pApiA2UUID    = uuid.NewString()
	pApiP1M1Id    = id.NewModelID()
	pApiP1S1Id    = id.NewSchemaID()
	pApiP1M1Key   = "Test-Model"
	pApiP1S1F1Key = "test-field-1"
	pApiP1S1F2Key = "asset"
	pApiP1S1F3Key = "test-field-2"
	pApiP1S1F4Key = "asset2"
	pApiP1S1F5Key = "geometry-object"
	pApiP1S1F6Key = "geometry-editor"
	pApiP1M1I1Id  = id.NewItemID()
	pApiP1M1I2Id  = id.NewItemID()
	pApiP1M1I3Id  = id.NewItemID()
	pApiP1M1I4Id  = id.NewItemID()
	pApiP1M1I5Id  = id.NewItemID()
	pApiP1M2Id    = id.NewModelID()
	pApiP1M2Key   = "test-model-2"
	pApiP1M3Id    = id.NewModelID()
	pApiP1M3Key   = "test-model-3"
	pApiP1M3I1Id  = id.NewItemID()
	pApiP2Id      = id.NewProjectID()
	pApiP2M1Id    = id.NewModelID()
	pApiP2M1Key   = "test-model-4"
	pApiP2M2Key   = "key-p2-m2"
	pApiP1M2I1Id  = id.NewItemID()
	pApiP1M2I2Id  = id.NewItemID()
	pApiP3Id      = id.NewProjectID()
	pApiP3Alias   = "test-project-3"
	pApiP3A1Id    = id.NewAssetID()
	pApiP1S2F1Key = "test-field-1"
	pApiP1S2F2Key = "test-field-2"
	pApiP2Alias   = "test-project-2"
	pApiP1M4Id    = id.NewModelID()
	pApiP1M4Key   = "test-model-5"
	pApiP1M4I1Id  = id.NewItemID()
	pApiP1S3F1Key = "group"
	pApiP1S3F2Key = "multiple-group"
	pApiP1S3F3Key = "geometry-object"

	// populated by publicAPISeeder; used in expected response assertions
	pApiUid      accountdomain.UserID
	pApiP1M1I1Ts time.Time
	pApiP1M1I2Ts time.Time
	pApiP1M1I3Ts time.Time
	pApiP1M1I5Ts time.Time
	pApiP1M2I1Ts time.Time
)

func TestPublicAPI_NotFound(t *testing.T) {
	e, _, _ := StartServerWithRepos(t, &app.Config{
		AssetBaseURL: "https://example.com",
	}, true, publicAPISeeder)

	t.Run("invalid alias", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, "invalid-alias", pApiP1M1Key).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{"error": "not found"})
	})

	t.Run("private model", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP2Alias, pApiP2M1Key).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{"error": "not found"})
	})

	t.Run("private assets", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP2Alias, "assets").
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{"error": "not found"})
	})

	t.Run("invalid key", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, "invalid-key").
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{"error": "not found"})
	})

	t.Run("item not found", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M1Key, id.NewItemID()).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{"error": "not found"})
	})
}

func TestPublicAPI_CORS(t *testing.T) {
	t.Run("specific public domain", func(t *testing.T) {
		e, _, _ := StartServerWithRepos(t, &app.Config{
			AssetBaseURL:   "https://example.com",
			Public_Origins: []string{"https://example.com"},
			Dev:            false,
		}, true, publicAPISeeder)

		res := e.OPTIONS("/api/p/{workspace}/{project}/{model}/{item}/", pApiW1Alias, pApiP1Alias, pApiP1M1Key, pApiP1M1I1Id).
			WithHeader("Origin", "https://example.com").
			WithHeader("Access-Control-Request-Method", "POST").
			Expect().
			Status(http.StatusNoContent)
		res.Header("Access-Control-Allow-Origin").IsEqual("https://example.com")
		res.Header("Access-Control-Allow-Methods").Contains("POST")
	})

	t.Run("*", func(t *testing.T) {
		e, _, _ := StartServerWithRepos(t, &app.Config{
			AssetBaseURL:   "https://example.com",
			Public_Origins: []string{"*"},
		}, true, publicAPISeeder)

		res := e.OPTIONS("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M1Key, pApiP1M1I1Id).
			WithHeader("Origin", "https://example.com").
			WithHeader("Access-Control-Request-Method", "POST").
			Expect().
			Status(http.StatusNoContent)
		res.Header("Access-Control-Allow-Origin").IsEqual("*")
		res.Header("Access-Control-Allow-Methods").Contains("POST")
	})

	t.Run("specific public domain in dev mod", func(t *testing.T) {
		e, _, _ := StartServerWithRepos(t, &app.Config{
			AssetBaseURL:   "https://example.com",
			Public_Origins: []string{"https://example.com"},
			Dev:            true,
		}, true, publicAPISeeder)

		res := e.OPTIONS("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M1Key, pApiP1M1I1Id).
			WithHeader("Origin", "https://example.com").
			WithHeader("Access-Control-Request-Method", "POST").
			Expect().
			Status(http.StatusNoContent)
		res.Header("Access-Control-Allow-Origin").IsEqual("*")
		res.Header("Access-Control-Allow-Methods").Contains("POST")
	})
}

func TestPublicAPI_Item(t *testing.T) {
	e, r, _ := StartServerWithRepos(t, &app.Config{
		AssetBaseURL: "https://example.com",
	}, true, publicAPISeeder)

	e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M1Key, pApiP1M1I1Id).
		Expect().
		Status(http.StatusOK).
		JSON().
		IsEqual(map[string]any{
			"id":          pApiP1M1I1Id.String(),
			pApiP1S1F1Key: "aaa",
			pApiP1S1F2Key: map[string]any{
				"type": "asset",
				"id":   pApiP1A1Id.String(),
				"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
			},
			"$createdAt": pApiP1M1I1Id.Timestamp(),
			"$createdBy": pApiUid.String(),
			"$updatedAt": pApiP1M1I1Ts.UTC().Truncate(time.Millisecond),
			"$updatedBy": pApiUid.String(),
		})

	// test reference field
	e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M2Key, pApiP1M2I1Id).
		Expect().
		Status(http.StatusOK).
		JSON().
		IsEqual(map[string]any{
			"id":          pApiP1M2I1Id.String(),
			pApiP1S2F1Key: "bbb",
			pApiP1S2F2Key: map[string]any{
				"id":          pApiP1M1I1Id.String(),
				pApiP1S1F1Key: "aaa",
				pApiP1S1F2Key: map[string]any{
					"type": "asset",
					"id":   pApiP1A1Id.String(),
					"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
				},
				"$createdAt": pApiP1M1I1Id.Timestamp(),
				"$createdBy": pApiUid.String(),
				"$updatedAt": pApiP1M1I1Ts.UTC().Truncate(time.Millisecond),
				"$updatedBy": pApiUid.String(),
			},
			"$createdAt": pApiP1M2I1Id.Timestamp(),
			"$createdBy": pApiUid.String(),
			"$updatedAt": pApiP1M2I1Ts.UTC().Truncate(time.Millisecond),
			"$updatedBy": pApiUid.String(),
		})

	e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, "___", pApiP1M1I1Id).
		Expect().
		Status(http.StatusNotFound).
		JSON().
		IsEqual(map[string]any{
			"error": "not found",
		})

	e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M1Key, pApiP1M1I4Id).
		Expect().
		Status(http.StatusNotFound).
		JSON().
		IsEqual(map[string]any{
			"error": "not found",
		})

	// make the project's assets private
	ctx := context.Background()
	prj := lo.Must(r.Project.FindByID(ctx, pApiP1Id))
	prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(id.ModelIDList{pApiP1M1Id}, false), nil))
	lo.Must0(r.Project.Save(ctx, prj))
	e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M1Key, pApiP1M1I1Id).
		Expect().
		Status(http.StatusOK).
		JSON().
		IsEqual(map[string]any{
			"id":          pApiP1M1I1Id.String(),
			pApiP1S1F1Key: "aaa",
			// pApiP1S1F2Key should be removed
			"$createdAt": pApiP1M1I1Id.Timestamp().Local(),
			"$createdBy": pApiUid.String(),
			"$updatedAt": pApiP1M1I1Ts.UTC().Truncate(time.Millisecond),
			"$updatedBy": pApiUid.String(),
		})

	prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(id.ModelIDList{}, false), nil))
	lo.Must0(r.Project.Save(ctx, prj))

	e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M1Key, pApiP1M1I1Id).
		Expect().
		Status(http.StatusNotFound).
		JSON().
		IsEqual(map[string]any{
			"error": "not found",
		})
}

func TestPublicAPI_Assets(t *testing.T) {
	e, r, _ := StartServerWithRepos(t, &app.Config{
		AssetBaseURL: "https://example.com",
	}, true, publicAPISeeder)
	ctx := context.Background()
	prj := lo.Must(r.Project.FindByID(ctx, pApiP1Id))
	apiKey := project.NewAPIKeyBuilder().NewID().GenerateKey().Name("key1").Description("desc1").
		Publication(project.NewPublicationSettings(id.ModelIDList{pApiP1M1Id}, true)).Build()

	t.Run("export assets with pagination", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/assets", pApiW1Alias, pApiP1Alias).
			WithQuery("page", "1").
			WithQuery("limit", "1").
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"hasMore": true,
				"limit":   1,
				"offset":  0,
				"page":    1,
				"results": []map[string]any{
					{
						"id":          pApiP1A1Id.String(),
						"type":        "asset",
						"url":         fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
						"contentType": "application/zip",
						"files": []string{
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/bbb.txt", pApiA1UUID[:2], pApiA1UUID[2:]),
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/ccc.txt", pApiA1UUID[:2], pApiA1UUID[2:]),
						},
						"createdAt": pApiP1A1Id.Timestamp().UTC().Truncate(time.Millisecond),
						"createdBy": pApiUid.String(),
						"updatedAt": pApiP1A1Id.Timestamp().UTC().Truncate(time.Millisecond),
						"updatedBy": pApiUid.String(),
					},
				},
				"totalCount": 2,
			})
	})

	t.Run("export assets without pagination", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/assets", pApiW1Alias, pApiP1Alias).
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"results": []map[string]any{
					{
						"id":          pApiP1A1Id.String(),
						"type":        "asset",
						"url":         fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
						"contentType": "application/zip",
						"files": []string{
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/bbb.txt", pApiA1UUID[:2], pApiA1UUID[2:]),
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/ccc.txt", pApiA1UUID[:2], pApiA1UUID[2:]),
						},
						"createdAt": pApiP1A1Id.Timestamp().UTC().Truncate(time.Millisecond),
						"createdBy": pApiUid.String(),
						"updatedAt": pApiP1A1Id.Timestamp().UTC().Truncate(time.Millisecond),
						"updatedBy": pApiUid.String(),
					},
					{
						"id":          pApiP1A2Id.String(),
						"type":        "asset",
						"url":         fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA2UUID[:2], pApiA2UUID[2:]),
						"contentType": "application/zip",
						"files": []string{
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/bbb.txt", pApiA2UUID[:2], pApiA2UUID[2:]),
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/ccc.txt", pApiA2UUID[:2], pApiA2UUID[2:]),
						},
						"createdAt": pApiP1A2Id.Timestamp().UTC().Truncate(time.Millisecond),
						"createdBy": pApiUid.String(),
						"updatedAt": pApiP1A2Id.Timestamp().UTC().Truncate(time.Millisecond),
						"updatedBy": pApiUid.String(),
					},
				},
				"totalCount": 2,
			})
	})

	t.Run("export assets with an invalid start_cursor", func(t *testing.T) {
		for _, cursor := range []string{"string", id.NewAssetID().String()} {
			e.GET("/api/p/{workspace}/{project}/assets", pApiW1Alias, pApiP1Alias).
				WithQuery("start_cursor", cursor).
				Expect().
				Status(http.StatusBadRequest).
				JSON().
				IsEqual(map[string]any{"error": "invalid start_cursor"})
		}
	})

	t.Run("get a single asset", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/assets/{assetid}", pApiW1Alias, pApiP1Alias, pApiP1A1Id).
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"type":        "asset",
				"id":          pApiP1A1Id.String(),
				"url":         fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
				"contentType": "application/zip",
				"files": []string{
					fmt.Sprintf("https://example.com/assets/%s/%s/aaa/bbb.txt", pApiA1UUID[:2], pApiA1UUID[2:]),
					fmt.Sprintf("https://example.com/assets/%s/%s/aaa/ccc.txt", pApiA1UUID[:2], pApiA1UUID[2:]),
				},
				"createdAt": pApiP1A1Id.Timestamp().UTC().Truncate(time.Millisecond),
				"createdBy": pApiUid.String(),
				"updatedAt": pApiP1A1Id.Timestamp().UTC().Truncate(time.Millisecond),
				"updatedBy": pApiUid.String(),
			})
	})

	t.Run("export assets should fail for private project", func(t *testing.T) {
		prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(id.ModelIDList{}, false), nil))
		lo.Must0(r.Project.Save(ctx, prj))

		e.GET("/api/p/{workspace}/{project}/assets", pApiW1Alias, pApiP1Alias).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{
				"error": "not found",
			})
	})

	t.Run("export assets should fail for private project (default)", func(t *testing.T) {
		prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(nil, false), nil))
		lo.Must0(r.Project.Save(ctx, prj))

		e.GET("/api/p/{workspace}/{project}/assets", pApiW1Alias, pApiP1Alias).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{
				"error": "not found",
			})
	})

	t.Run("export assets should fail for private project (publication nil)", func(t *testing.T) {
		prj.SetAccessibility(*project.NewAccessibility(project.VisibilityPrivate, nil, nil, nil))
		lo.Must0(r.Project.Save(ctx, prj))

		e.GET("/api/p/{workspace}/{project}/assets", pApiW1Alias, pApiP1Alias).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{
				"error": "not found",
			})
	})

	t.Run("export assets with valid/invalid token", func(t *testing.T) {
		prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(nil, false), project.APIKeys{apiKey}))
		lo.Must0(r.Project.Save(ctx, prj))

		// invalid token
		e.GET("/api/p/{workspace}/{project}/assets", pApiW1Alias, pApiP1Alias).
			WithHeader("Origin", "https://example.com").
			WithHeader("Authorization", "secret_abc").
			WithHeader("Content-Type", "application/json").
			Expect().
			Status(http.StatusUnauthorized).
			JSON().
			IsEqual(map[string]any{
				"error": "invalid key",
			})

		// valid token
		e.GET("/api/p/{workspace}/{project}/assets", pApiW1Alias, pApiP1Alias).
			WithHeader("Origin", "https://example.com").
			WithHeader("Authorization", apiKey.Key()).
			WithHeader("Content-Type", "application/json").
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"results": []map[string]any{
					{
						"id":          pApiP1A1Id.String(),
						"type":        "asset",
						"url":         fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
						"contentType": "application/zip",
						"files": []string{
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/bbb.txt", pApiA1UUID[:2], pApiA1UUID[2:]),
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/ccc.txt", pApiA1UUID[:2], pApiA1UUID[2:]),
						},
						"createdAt": pApiP1A1Id.Timestamp().UTC().Truncate(time.Millisecond),
						"createdBy": pApiUid.String(),
						"updatedAt": pApiP1A1Id.Timestamp().UTC().Truncate(time.Millisecond),
						"updatedBy": pApiUid.String(),
					},
					{
						"id":          pApiP1A2Id.String(),
						"type":        "asset",
						"url":         fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA2UUID[:2], pApiA2UUID[2:]),
						"contentType": "application/zip",
						"files": []string{
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/bbb.txt", pApiA2UUID[:2], pApiA2UUID[2:]),
							fmt.Sprintf("https://example.com/assets/%s/%s/aaa/ccc.txt", pApiA2UUID[:2], pApiA2UUID[2:]),
						},
						"createdAt": pApiP1A2Id.Timestamp().UTC().Truncate(time.Millisecond),
						"createdBy": pApiUid.String(),
						"updatedAt": pApiP1A2Id.Timestamp().UTC().Truncate(time.Millisecond),
						"updatedBy": pApiUid.String(),
					},
				},
				"totalCount": 2,
			})

		// different project in the same workspace with the same token
		e.GET("/api/p/{workspace}/{project}/assets", pApiW1Alias, pApiP2Alias).
			WithHeader("Origin", "https://example.com").
			WithHeader("Authorization", apiKey.Key()).
			WithHeader("Content-Type", "application/json").
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{
				"error": "not found",
			})
	})
}

func TestPublicAPI_Model(t *testing.T) {
	e, r, _ := StartServerWithRepos(t, &app.Config{
		AssetBaseURL: "https://example.com",
	}, true, publicAPISeeder)
	ctx := context.Background()
	prj := lo.Must(r.Project.FindByID(ctx, pApiP1Id))
	apiKey := project.NewAPIKeyBuilder().NewID().GenerateKey().Name("key1").Description("desc1").
		Publication(project.NewPublicationSettings(id.ModelIDList{pApiP1M1Id}, true)).Build()

	t.Run("export as json (default format)", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			WithQuery("page", "1").
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"results": []map[string]any{
					{
						"id":          pApiP1M1I1Id.String(),
						pApiP1S1F1Key: "aaa",
						pApiP1S1F2Key: map[string]any{
							"type": "asset",
							"id":   pApiP1A1Id.String(),
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
						},
						"$createdAt": pApiP1M1I1Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I1Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
					{
						"id":          pApiP1M1I2Id.String(),
						pApiP1S1F1Key: "bbb",
						"$createdAt":  pApiP1M1I2Id.Timestamp(),
						"$createdBy":  pApiUid.String(),
						"$updatedAt":  pApiP1M1I2Ts,
						"$updatedBy":  pApiUid.String(),
					},
					{
						"id":          pApiP1M1I3Id.String(),
						pApiP1S1F1Key: "ccc",
						pApiP1S1F3Key: []string{"aaa", "bbb", "ccc"},
						pApiP1S1F4Key: []any{
							map[string]any{
								"type": "asset",
								"id":   pApiP1A1Id.String(),
								"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
							},
						},
						pApiP1S1F2Key: map[string]any{
							"type": "asset",
							"id":   pApiP1A2Id.String(),
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA2UUID[:2], pApiA2UUID[2:]),
						},
						"$createdAt": pApiP1M1I3Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I3Ts,
						"$updatedBy": pApiUid.String(),
					},
					// pApiP1M1I4Id is not included in the response because it does not have the public reference
					//{
					//	"id":          pApiP1M1I4Id.String(),
					//	pApiP1S1F1Key: "ddd",
					//},
					{
						"id":          pApiP1M1I5Id.String(),
						pApiP1S1F1Key: "eee",
						pApiP1S1F3Key: []string{"aaa", "bbb", "ccc"},
						pApiP1S1F2Key: map[string]any{
							"type": "asset",
							"id":   pApiP1A2Id.String(),
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA2UUID[:2], pApiA2UUID[2:]),
						},
						pApiP1S1F5Key: map[string]any{
							"type":        "Point",
							"coordinates": []any{102.0, 0.5},
						},
						pApiP1S1F6Key: map[string]any{
							"type": "LineString",
							"coordinates": []any{
								[]any{139.65439725962517, 36.34793305387103},
								[]any{139.61688622815393, 35.910803456352724},
							},
						},
						pApiP1S1F4Key: []any{
							map[string]any{
								"type": "asset",
								"id":   pApiP1A1Id.String(),
								"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
							},
						},
						"$createdAt": pApiP1M1I5Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I5Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
				},
				"totalCount": 4,
				"hasMore":    false,
				"limit":      50,
				"offset":     0,
				"page":       1,
			})
	})

	t.Run("export as json with reference fields", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M2Key).
			WithQuery("page", "1").
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"results": []map[string]any{
					{
						"id":          pApiP1M2I1Id.String(),
						pApiP1S2F1Key: "bbb",
						pApiP1S2F2Key: map[string]any{
							"id":          pApiP1M1I1Id.String(),
							pApiP1S1F1Key: "aaa",
						},
						"$createdAt": pApiP1M2I1Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M2I1Ts,
						"$updatedBy": pApiUid.String(),
					},
				},
				"totalCount": 1,
				"hasMore":    false,
				"limit":      50,
				"offset":     0,
				"page":       1,
			})
	})

	t.Run("export as json with no pagination", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"results": []map[string]any{
					{
						"id":          pApiP1M1I1Id.String(),
						pApiP1S1F1Key: "aaa",
						pApiP1S1F2Key: map[string]any{
							"type": "asset",
							"id":   pApiP1A1Id.String(),
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
						},
						"$createdAt": pApiP1M1I1Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I1Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
					{
						"id":          pApiP1M1I2Id.String(),
						pApiP1S1F1Key: "bbb",
						"$createdAt":  pApiP1M1I2Id.Timestamp(),
						"$createdBy":  pApiUid.String(),
						"$updatedAt":  pApiP1M1I2Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy":  pApiUid.String(),
					},
					{
						"id":          pApiP1M1I3Id.String(),
						pApiP1S1F1Key: "ccc",
						pApiP1S1F3Key: []string{"aaa", "bbb", "ccc"},
						pApiP1S1F4Key: []any{
							map[string]any{
								"type": "asset",
								"id":   pApiP1A1Id.String(),
								"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
							},
						},
						pApiP1S1F2Key: map[string]any{
							"type": "asset",
							"id":   pApiP1A2Id.String(),
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA2UUID[:2], pApiA2UUID[2:]),
						},
						"$createdAt": pApiP1M1I3Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I3Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
					// pApiP1M1I4Id is not included in the response because it does not have the public reference
					//{
					//	"id":          pApiP1M1I4Id.String(),
					//	pApiP1S1F1Key: "ddd",
					//},
					{
						"id":          pApiP1M1I5Id.String(),
						pApiP1S1F1Key: "eee",
						pApiP1S1F3Key: []string{"aaa", "bbb", "ccc"},
						pApiP1S1F4Key: []any{
							map[string]any{
								"type": "asset",
								"id":   pApiP1A1Id.String(),
								"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
							},
						},
						pApiP1S1F5Key: map[string]any{
							"type":        "Point",
							"coordinates": []any{102.0, 0.5},
						},
						pApiP1S1F6Key: map[string]any{
							"type": "LineString",
							"coordinates": []any{
								[]any{139.65439725962517, 36.34793305387103},
								[]any{139.61688622815393, 35.910803456352724},
							},
						},
						pApiP1S1F2Key: map[string]any{
							"type": "asset",
							"id":   pApiP1A2Id.String(),
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA2UUID[:2], pApiA2UUID[2:]),
						},
						"$createdAt": pApiP1M1I5Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I5Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
				},
				"totalCount": 4,
			})
	})

	t.Run("export as json with offset pagination", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			WithQuery("limit", "1").
			WithQuery("offset", "1").
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"results": []map[string]any{
					{
						"id":          pApiP1M1I2Id.String(),
						pApiP1S1F1Key: "bbb",
						"$createdAt":  pApiP1M1I2Id.Timestamp(),
						"$createdBy":  pApiUid.String(),
						"$updatedAt":  pApiP1M1I2Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy":  pApiUid.String(),
					},
				},
				"totalCount": 4,
				"hasMore":    true,
				"limit":      1,
				"offset":     1,
				"page":       2,
			})
	})

	t.Run("export as json with cursor pagination", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			WithQuery("start_cursor", pApiP1M1I1Id.String()).
			WithQuery("page_size", "1").
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"results": []map[string]any{
					{
						"id":          pApiP1M1I2Id.String(),
						pApiP1S1F1Key: "bbb",
						"$createdAt":  pApiP1M1I2Id.Timestamp(),
						"$createdBy":  pApiUid.String(),
						"$updatedAt":  pApiP1M1I2Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy":  pApiUid.String(),
					},
				},
				"totalCount": 4,
				"hasMore":    true,
				"nextCursor": pApiP1M1I2Id.String(),
			})
	})

	t.Run("export as json with an invalid start_cursor", func(t *testing.T) {
		for _, cursor := range []string{"string", id.NewItemID().String()} {
			e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
				WithQuery("page", "1").
				WithQuery("limit", "50").
				WithQuery("offset", "9635").
				WithQuery("start_cursor", cursor).
				Expect().
				Status(http.StatusBadRequest).
				JSON().
				IsEqual(map[string]any{"error": "invalid start_cursor"})
		}
	})

	t.Run("export as json with cursor and offset pagination: the cursor wins", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			WithQuery("start_cursor", pApiP1M1I1Id.String()).
			WithQuery("offset", "3").
			WithQuery("page", "4").
			WithQuery("page_size", "1").
			Expect().
			Status(http.StatusOK).
			JSON().Object().
			ContainsKey("nextCursor").
			NotContainsKey("offset").
			NotContainsKey("page").
			Value("results").Array().
			Value(0).Object().
			HasValue("id", pApiP1M1I2Id.String())
	})

	t.Run("export as json with private assets", func(t *testing.T) {
		prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(id.ModelIDList{pApiP1M1Id}, false), nil))
		lo.Must0(r.Project.Save(ctx, prj))

		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			WithQuery("page", "1").
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"results": []map[string]any{
					{
						"id":          pApiP1M1I1Id.String(),
						pApiP1S1F1Key: "aaa",
						// pApiP1S1F2Key should be removed
						"$createdAt": pApiP1M1I1Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I1Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
					{
						"id":          pApiP1M1I2Id.String(),
						pApiP1S1F1Key: "bbb",
						"$createdAt":  pApiP1M1I2Id.Timestamp(),
						"$createdBy":  pApiUid.String(),
						"$updatedAt":  pApiP1M1I2Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy":  pApiUid.String(),
					},
					{
						"id":          pApiP1M1I3Id.String(),
						pApiP1S1F1Key: "ccc",
						pApiP1S1F3Key: []string{"aaa", "bbb", "ccc"},
						// pApiP1S1F4Key should be removed (not public asset)
						"$createdAt": pApiP1M1I3Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I3Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
					// pApiP1M1I4Id is not included in the response because it does not have the public reference
					//{
					//	"id":          pApiP1M1I4Id.String(),
					//	pApiP1S1F1Key: "ddd",
					//},
					{
						"id":          pApiP1M1I5Id.String(),
						pApiP1S1F1Key: "eee",
						pApiP1S1F3Key: []string{"aaa", "bbb", "ccc"},
						// pApiP1S1F4Key should be removed (not public asset)
						//pApiP1S1F4Key: []any{
						//	map[string]any{
						//		"type": "asset",
						//		"id":   pApiP1A1Id.String(),
						//		"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
						//	},
						//},
						pApiP1S1F5Key: map[string]any{
							"type":        "Point",
							"coordinates": []any{102.0, 0.5},
						},
						pApiP1S1F6Key: map[string]any{
							"type": "LineString",
							"coordinates": []any{
								[]any{139.65439725962517, 36.34793305387103},
								[]any{139.61688622815393, 35.910803456352724},
							},
						},
						"$createdAt": pApiP1M1I5Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I5Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
				},
				"totalCount": 4,
				"hasMore":    false,
				"limit":      50,
				"offset":     0,
				"page":       1,
			})
	})

	t.Run("export as json should fail for private project", func(t *testing.T) {
		prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(id.ModelIDList{}, false), nil))
		lo.Must0(r.Project.Save(ctx, prj))

		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{
				"error": "not found",
			})
	})

	t.Run("export as json should fail for private project (default)", func(t *testing.T) {
		prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(nil, false), nil))
		lo.Must0(r.Project.Save(ctx, prj))

		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{
				"error": "not found",
			})
	})

	t.Run("export as json should fail for private project (publication nil)", func(t *testing.T) {
		prj.SetAccessibility(*project.NewAccessibility(project.VisibilityPrivate, nil, nil, nil))
		lo.Must0(r.Project.Save(ctx, prj))

		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{
				"error": "not found",
			})
	})

	t.Run("export as json with valid/invalid token", func(t *testing.T) {
		prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(nil, false), project.APIKeys{apiKey}))
		lo.Must0(r.Project.Save(ctx, prj))

		// invalid token
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			WithHeader("Origin", "https://example.com").
			WithHeader("Authorization", "secret_abc").
			WithHeader("Content-Type", "application/json").
			Expect().
			Status(http.StatusUnauthorized).
			JSON().
			IsEqual(map[string]any{
				"error": "invalid key",
			})

		// valid token
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			WithHeader("Origin", "https://example.com").
			WithHeader("Authorization", apiKey.Key()).
			WithHeader("Content-Type", "application/json").
			WithQuery("page", "1").
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"results": []map[string]any{
					{
						"id":          pApiP1M1I1Id.String(),
						pApiP1S1F1Key: "aaa",
						pApiP1S1F2Key: map[string]any{
							"type": "asset",
							"id":   pApiP1A1Id.String(),
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
						},
						"$createdAt": pApiP1M1I1Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I1Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
					{
						"id":          pApiP1M1I2Id.String(),
						pApiP1S1F1Key: "bbb",
						"$createdAt":  pApiP1M1I2Id.Timestamp(),
						"$createdBy":  pApiUid.String(),
						"$updatedAt":  pApiP1M1I2Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy":  pApiUid.String(),
					},
					{
						"id":          pApiP1M1I3Id.String(),
						pApiP1S1F1Key: "ccc",
						pApiP1S1F3Key: []string{"aaa", "bbb", "ccc"},
						pApiP1S1F4Key: []any{
							map[string]any{
								"type": "asset",
								"id":   pApiP1A1Id.String(),
								"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
							},
						},
						pApiP1S1F2Key: map[string]any{
							"type": "asset",
							"id":   pApiP1A2Id.String(),
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA2UUID[:2], pApiA2UUID[2:]),
						},
						"$createdAt": pApiP1M1I3Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I3Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
					// pApiP1M1I4Id is not included in the response because it does not have the public reference
					//{
					//	"id":          pApiP1M1I4Id.String(),
					//	pApiP1S1F1Key: "ddd",
					//},
					{
						"id":          pApiP1M1I5Id.String(),
						pApiP1S1F1Key: "eee",
						pApiP1S1F3Key: []string{"aaa", "bbb", "ccc"},
						pApiP1S1F4Key: []any{
							map[string]any{
								"type": "asset",
								"id":   pApiP1A1Id.String(),
								"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
							},
						},
						pApiP1S1F5Key: map[string]any{
							"type":        "Point",
							"coordinates": []any{102.0, 0.5},
						},
						pApiP1S1F6Key: map[string]any{
							"type": "LineString",
							"coordinates": []any{
								[]any{139.65439725962517, 36.34793305387103},
								[]any{139.61688622815393, 35.910803456352724},
							},
						},
						pApiP1S1F2Key: map[string]any{
							"type": "asset",
							"id":   pApiP1A2Id.String(),
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA2UUID[:2], pApiA2UUID[2:]),
						},
						"$createdAt": pApiP1M1I5Id.Timestamp(),
						"$createdBy": pApiUid.String(),
						"$updatedAt": pApiP1M1I5Ts.UTC().Truncate(time.Millisecond),
						"$updatedBy": pApiUid.String(),
					},
				},
				"totalCount": 4,
				"hasMore":    false,
				"limit":      50,
				"offset":     0,
				"page":       1,
			})

		// different project in the same workspace with the same token
		e.GET("/api/p/{workspace}/{project}/{model}", pApiW1Alias, pApiP2Alias, pApiP1M2Key).
			WithHeader("Origin", "https://example.com").
			WithHeader("Authorization", apiKey.Key()).
			WithHeader("Content-Type", "application/json").
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{
				"error": "not found",
			})
	})
}

func TestPublicAPI_Model_GeoJson(t *testing.T) {
	e, _, _ := StartServerWithRepos(t, &app.Config{
		AssetBaseURL: "https://example.com",
	}, true, publicAPISeeder)

	e.GET("/api/p/{workspace}/{project}/{model}.geojson", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
		Expect().
		Status(http.StatusOK).
		JSON(httpexpect.ContentOpts{MediaType: "application/geo+json"}).
		IsEqual(map[string]any{
			"type": "FeatureCollection",
			"features": []map[string]any{
				{
					"type": "Feature",
					"id":   pApiP1M1I5Id.String(),
					"geometry": map[string]any{
						"type": "Point",
						"coordinates": []any{
							102,
							0.5,
						},
					},
					"properties": map[string]any{
						"test-field-1": "eee",
						"test-field-2": []any{
							"aaa",
							"bbb",
							"ccc",
						},
						pApiP1S1F2Key: map[string]any{
							"id":   pApiP1A2Id,
							"type": "asset",
							"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA2UUID[:2], pApiA2UUID[2:]),
						},
						pApiP1S1F4Key: []map[string]any{
							{
								"id":   pApiP1A1Id,
								"type": "asset",
								"url":  fmt.Sprintf("https://example.com/assets/%s/%s/aaa.zip", pApiA1UUID[:2], pApiA1UUID[2:]),
							},
						},
					},
				},
			},
		})

	// no geometry field
	e.GET("/api/p/{workspace}/{project}/{model}.geojson", pApiW1Alias, pApiP1Alias, pApiP1M2Key).
		Expect().
		Status(http.StatusBadRequest).
		JSON().
		IsEqual(map[string]any{
			"error": "no geometry field in this model",
		})
}

func TestPublicAPI_Model_CSV(t *testing.T) {
	e, _, _ := StartServerWithRepos(t, &app.Config{
		AssetBaseURL: "https://example.com",
	}, true, publicAPISeeder)

	t.Run("export as csv with default settings", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}.csv", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			Expect().
			Status(http.StatusOK).
			HasContentType("text/csv").
			Body().
			IsEqual(fmt.Sprintf("id,%s\n", pApiP1S1F1Key) +
				fmt.Sprintf("%s,aaa\n", pApiP1M1I1Id.String()) +
				fmt.Sprintf("%s,bbb\n", pApiP1M1I2Id.String()) +
				fmt.Sprintf("%s,ccc\n", pApiP1M1I3Id.String()) +
				fmt.Sprintf("%s,eee\n", pApiP1M1I5Id.String()),
			)
	})

	t.Run("export as csv should not fail if the model does not have point geo field", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}.csv", pApiW1Alias, pApiP1Alias, pApiP1M2Key).
			Expect().
			Status(http.StatusOK).
			HasContentType("text/csv").
			Body().
			IsEqual("id,test-field-1\n" +
				fmt.Sprintf("%s,bbb\n", pApiP1M2I1Id.String()))
	})
}

func TestPublicAPI_Model_Schema(t *testing.T) {
	e, _, _ := StartServerWithRepos(t, &app.Config{
		AssetBaseURL: "https://example.com",
	}, true, publicAPISeeder)

	// schema export json
	t.Run("not found", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}/schema.json", pApiW1Alias, pApiP1Alias, id.RandomKey()).
			Expect().
			Status(http.StatusNotFound)
	})

	t.Run("ok", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}.schema.json", pApiW1Alias, pApiP1Alias, pApiP1M1Key).
			Expect().
			Status(http.StatusOK).
			JSON().
			IsEqual(map[string]any{
				"$id": pApiP1S1Id,
				"properties": map[string]any{
					"asset": map[string]any{
						"title":       "asset",
						"type":        "string",
						"format":      "binary",
						"x-fieldType": "asset",
					},
					"asset2": map[string]any{
						"title":       "asset2",
						"type":        "string",
						"format":      "binary",
						"x-fieldType": "asset",
						"x-multiple":  true,
					},
					"geometry-editor": map[string]any{
						"title":              "geometry-editor",
						"type":               "object",
						"x-fieldType":        "geometryEditor",
						"x-geoSupportedType": "POINT",
					},
					"geometry-object": map[string]any{
						"title":               "geometry-object",
						"type":                "object",
						"x-fieldType":         "geometryObject",
						"x-geoSupportedTypes": []string{"POINT", "LINESTRING"},
					},
					"test-field-1": map[string]any{
						"title":       "test-field-1",
						"type":        "string",
						"x-fieldType": "text",
					},
					"test-field-2": map[string]any{
						"title":       "test-field-2",
						"type":        "string",
						"x-fieldType": "text",
						"x-multiple":  true,
					},
				},
				"$schema": "https://json-schema.org/draft/2020-12/schema",
				"type":    "object",
			})
	})
}

func TestPublicAPI_PostItem(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)

	pId, _ := createProject(e, wId.String(), "posting-api-test", "posting-api-test", "posting-api-test")
	mId, mRes := createModel(e, pId, "post-model", "post-model", "post-model")
	mKey := mRes.Path("$.data.createModel.model.key").Raw().(string)

	t.Run("unknown workspace returns 404", func(t *testing.T) {
		e.POST("/api/p/{workspace}/{project}/{model}/items", "nonexistent-workspace", pId, mKey).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().Value("code").IsEqual("not_found")
	})

	t.Run("unknown project returns 404", func(t *testing.T) {
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), "nonexistent-project", mKey).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().Value("code").IsEqual("not_found")
	})

	t.Run("unknown model returns 404", func(t *testing.T) {
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, "nonexistent-model").
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().Value("code").IsEqual("not_found")
	})

	// Model that belongs to a different project in the same workspace must return 404.
	pIdOther, _ := createProject(e, wId.String(), "posting-other-project", "posting-other-project", "posting-other-project")
	_, mResOther := createModel(e, pIdOther, "other-model", "other-model", "other-model")
	mKeyOther := mResOther.Path("$.data.createModel.model.key").Raw().(string)

	t.Run("model from a different project returns 404", func(t *testing.T) {
		// pId is used as the project path, but mKeyOther belongs to pIdOther.
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKeyOther).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().Value("code").IsEqual("not_found")
	})

	updateProjectPosting(e, pId, []string{"https://allowed.com"})

	t.Run("model posting disabled returns 403", func(t *testing.T) {
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			Expect().
			Status(http.StatusForbidden).
			JSON().Object().Value("error").IsEqual("model_posting_disabled")
	})

	updateModelPostingEnabled(e, mId, true)

	t.Run("posting enabled returns 202 with item id", func(t *testing.T) {
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "https://allowed.com").
			Expect().
			Status(http.StatusAccepted).
			JSON().Object().ContainsKey("id").ContainsKey("$createdAt")
	})

	// --- schema-based validation ---

	// Add a required text field and an integer field with constraints to the model.
	pIdV, _ := createProject(e, wId.String(), "posting-validation-test", "posting-validation-test", "posting-validation-test")
	updateProjectPosting(e, pIdV, []string{"https://example.com"})
	mIdV, mResV := createModel(e, pIdV, "validation-model", "validation-model", "validation-model")
	mKeyV := mResV.Path("$.data.createModel.model.key").Raw().(string)
	updateModelPostingEnabled(e, mIdV, true)

	// All in-scope field types with their constraints.
	createField(e, mIdV, "title", "", "title", false, false, false, true, "Text", map[string]any{"text": map[string]any{}})
	createField(e, mIdV, "bio", "", "bio", false, false, false, false, "Text", map[string]any{"text": map[string]any{"maxLength": 10}})
	createField(e, mIdV, "summary", "", "summary", false, false, false, false, "TextArea", map[string]any{"textArea": map[string]any{"maxLength": 10}})
	createField(e, mIdV, "content", "", "content", false, false, false, false, "RichText", map[string]any{"richText": map[string]any{"maxLength": 10}})
	createField(e, mIdV, "notes", "", "notes", false, false, false, false, "MarkdownText", map[string]any{"markdownText": map[string]any{"maxLength": 10}})
	createField(e, mIdV, "count", "", "count", false, false, false, false, "Integer", map[string]any{"integer": map[string]any{"min": 1, "max": 100}})
	createField(e, mIdV, "score", "", "score", false, false, false, false, "Number", map[string]any{"number": map[string]any{"min": 0.0, "max": 1.0}})
	createField(e, mIdV, "status", "", "status", false, false, false, false, "Select", map[string]any{"select": map[string]any{"values": []string{"open", "closed"}}})
	createField(e, mIdV, "active", "", "active", false, false, false, false, "Bool", map[string]any{"bool": map[string]any{}})
	createField(e, mIdV, "agreed", "", "agreed", false, false, false, false, "Checkbox", map[string]any{"checkbox": map[string]any{}})
	createField(e, mIdV, "publishedAt", "", "publishedAt", false, false, false, false, "Date", map[string]any{"date": map[string]any{}})
	createField(e, mIdV, "website", "", "website", false, false, false, false, "URL", map[string]any{"url": map[string]any{}})
	createField(e, mIdV, "location", "", "location", false, false, false, false, "GeometryObject", map[string]any{"geometryObject": map[string]any{"defaultValue": nil, "supportedTypes": []string{"POINT", "LINESTRING"}}})

	postV := func(fields map[string]any) *httpexpect.Object {
		return e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pIdV, mKeyV).
			WithHeader("Origin", "https://example.com").
			WithJSON(map[string]any{"fields": fields}).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object()
	}
	postVOK := func(fields map[string]any) *httpexpect.Object {
		return e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pIdV, mKeyV).
			WithHeader("Origin", "https://example.com").
			WithJSON(map[string]any{"fields": fields}).
			Expect().
			Status(http.StatusAccepted).
			JSON().Object()
	}
	assertFieldError := func(obj *httpexpect.Object, field, code string) {
		obj.Value("code").IsEqual("validation_error")
		details := obj.Value("details").Array()
		details.Length().IsEqual(1)
		details.Value(0).Object().Value("field").IsEqual(field)
		details.Value(0).Object().Value("code").IsEqual(code)
	}

	// --- gate / edge cases ---
	t.Run("valid payload returns 201", func(t *testing.T) {
		postVOK(map[string]any{
			"title": "hello", "count": 50, "score": 0.5, "status": "open",
			"active": true, "agreed": false, "publishedAt": "2024-01-15T10:00:00Z",
			"website": "https://example.com",
		})
	})

	t.Run("response fields reflect submitted values", func(t *testing.T) {
		obj := postVOK(map[string]any{
			"title": "world", "count": 42, "score": 0.75, "status": "closed",
			"active": true, "agreed": true, "publishedAt": "2025-03-01T00:00:00Z",
			"website": "https://reearth.io",
		})
		obj.ContainsKey("id")
		obj.ContainsKey("$createdAt")
		fields := obj.Value("fields").Object()
		fields.Value("title").IsEqual("world")
		fields.Value("count").IsEqual(float64(42))
		fields.Value("score").IsEqual(0.75)
		fields.Value("status").IsEqual("closed")
		fields.Value("active").IsEqual(true)
		fields.Value("agreed").IsEqual(true)
		fields.Value("website").IsEqual("https://reearth.io")
	})

	t.Run("created item is not publicly accessible (draft only)", func(t *testing.T) {
		obj := postVOK(map[string]any{"title": "draft-check"})
		itemID := obj.Value("id").String().Raw()
		// A freshly posted item is a draft — it must not appear via the public GET endpoint.
		e.GET("/api/p/{workspace}/{project}/{model}/{item}", wId.String(), pIdV, mKeyV, itemID).
			Expect().
			Status(http.StatusNotFound)
	})

	t.Run("unknown keys are silently ignored", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "unknown_field": "ignored"})
	})

	t.Run("field submitted by UUID key is silently ignored", func(t *testing.T) {
		// UUIDs are not valid field keys in posting — they must be ignored so the
		// submission does not fail with an unknown-field error.
		postVOK(map[string]any{"title": "hello", id.NewFieldID().String(): "should-be-ignored"})
	})

	t.Run("missing required field returns FIELD_REQUIRED", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"count": 5}), "title", "FIELD_REQUIRED")
	})

	t.Run("empty string in required field returns FIELD_REQUIRED", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": ""}), "title", "FIELD_REQUIRED")
	})

	t.Run("multiple field errors returned together", func(t *testing.T) {
		obj := e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pIdV, mKeyV).
			WithHeader("Origin", "https://example.com").
			WithJSON(map[string]any{"fields": map[string]any{"count": 999}}).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object()
		obj.Value("code").IsEqual("validation_error")
		obj.Value("details").Array().Length().IsEqual(2)
	})

	// --- Text (maxLength) ---
	t.Run("text exceeding maxLength returns CONSTRAINT_VIOLATION", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "bio": "this is way too long"}), "bio", "CONSTRAINT_VIOLATION")
	})
	t.Run("text within maxLength returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "bio": "short"})
	})

	// --- TextArea (maxLength) ---
	t.Run("textarea exceeding maxLength returns CONSTRAINT_VIOLATION", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "summary": "this is way too long"}), "summary", "CONSTRAINT_VIOLATION")
	})
	t.Run("textarea within maxLength returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "summary": "short"})
	})

	// --- RichText (maxLength) ---
	t.Run("richtext exceeding maxLength returns CONSTRAINT_VIOLATION", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "content": "this is way too long"}), "content", "CONSTRAINT_VIOLATION")
	})
	t.Run("richtext within maxLength returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "content": "short"})
	})

	// --- MarkdownText (maxLength) ---
	t.Run("markdown exceeding maxLength returns CONSTRAINT_VIOLATION", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "notes": "this is way too long"}), "notes", "CONSTRAINT_VIOLATION")
	})
	t.Run("markdown within maxLength returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "notes": "short"})
	})

	// --- Integer (min/max) ---
	t.Run("integer above max returns CONSTRAINT_VIOLATION", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "count": 999}), "count", "CONSTRAINT_VIOLATION")
	})
	t.Run("integer below min returns CONSTRAINT_VIOLATION", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "count": 0}), "count", "CONSTRAINT_VIOLATION")
	})
	t.Run("integer within range returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "count": 50})
	})
	t.Run("integer type mismatch returns TYPE_MISMATCH", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "count": map[string]any{"bad": "value"}}), "count", "TYPE_MISMATCH")
	})

	// --- Number (min/max) ---
	t.Run("number above max returns CONSTRAINT_VIOLATION", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "score": 1.5}), "score", "CONSTRAINT_VIOLATION")
	})
	t.Run("number below min returns CONSTRAINT_VIOLATION", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "score": -0.1}), "score", "CONSTRAINT_VIOLATION")
	})
	t.Run("number within range returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "score": 0.5})
	})
	t.Run("number type mismatch returns TYPE_MISMATCH", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "score": map[string]any{"bad": "value"}}), "score", "TYPE_MISMATCH")
	})

	// --- Select (allowed values) ---
	t.Run("select invalid value returns CONSTRAINT_VIOLATION", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "status": "pending"}), "status", "CONSTRAINT_VIOLATION")
	})
	t.Run("select valid value returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "status": "open"})
	})

	// --- Bool ---
	t.Run("bool type mismatch returns TYPE_MISMATCH", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "active": map[string]any{"bad": "value"}}), "active", "TYPE_MISMATCH")
	})
	t.Run("bool valid value returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "active": true})
	})

	// --- Checkbox ---
	t.Run("checkbox type mismatch returns TYPE_MISMATCH", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "agreed": map[string]any{"bad": "value"}}), "agreed", "TYPE_MISMATCH")
	})
	t.Run("checkbox valid value returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "agreed": true})
	})

	// --- Date ---
	t.Run("date type mismatch returns TYPE_MISMATCH", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "publishedAt": map[string]any{"bad": "value"}}), "publishedAt", "TYPE_MISMATCH")
	})
	t.Run("badly formatted date string returns TYPE_MISMATCH", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "publishedAt": "not-a-date"}), "publishedAt", "TYPE_MISMATCH")
	})
	t.Run("date valid RFC3339 returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "publishedAt": "2024-01-15T10:00:00Z"})
	})

	// --- URL ---
	t.Run("url type mismatch returns TYPE_MISMATCH", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "website": map[string]any{"bad": "value"}}), "website", "TYPE_MISMATCH")
	})
	t.Run("url valid value returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "website": "https://example.com"})
	})

	// --- URL hard limit (2,048 chars) ---
	t.Run("url at exactly 2048 chars returns 201", func(t *testing.T) {
		u := "https://e.com/"
		postVOK(map[string]any{"title": "hello", "website": u + strings.Repeat("a", 2048-len(u))})
	})
	t.Run("url exceeding 2048 chars returns MAX_LENGTH_EXCEEDED", func(t *testing.T) {
		assertFieldError(postV(map[string]any{"title": "hello", "website": "https://e.com/" + strings.Repeat("a", 2049)}), "website", "MAX_LENGTH_EXCEEDED")
	})

	// --- Geo hard limits (structure + size) ---
	t.Run("geo valid structure returns 201", func(t *testing.T) {
		postVOK(map[string]any{"title": "hello", "location": `{"type":"Point","coordinates":[1,2]}`})
	})
	// Geo fields are skipped in posting api in stage 1.
	// t.Run("geo invalid structure returns INVALID_GEO_STRUCTURE", func(t *testing.T) {
	// 	assertFieldError(postV(map[string]any{"title": "hello", "location": `{"type":"Point"}`}), "location", "INVALID_GEO_STRUCTURE")
	// })
	// t.Run("geo exceeding 10KB returns MAX_SIZE_EXCEEDED", func(t *testing.T) {
	// 	coords := make([][]float64, 0, 1400)
	// 	for range 1400 {
	// 		coords = append(coords, []float64{1.234567, 2.345678})
	// 	}
	// 	big, _ := json.Marshal(map[string]any{"type": "LineString", "coordinates": coords})
	// 	assertFieldError(postV(map[string]any{"title": "hello", "location": string(big)}), "location", "MAX_SIZE_EXCEEDED")
	// })

	// --- payload size limit (256 KB) ---
	t.Run("payload exceeding 256KB returns 413 before parsing", func(t *testing.T) {
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pIdV, mKeyV).
			WithHeader("Origin", "https://example.com").
			WithJSON(map[string]any{"fields": map[string]any{"title": strings.Repeat("a", 270000)}}).
			Expect().
			Status(http.StatusRequestEntityTooLarge).
			JSON().Object().
			Value("code").IsEqual("payload_too_large")
	})

	// --- single vs multiple ---

	// Create a separate model with single and multiple text fields.
	pIdM, _ := createProject(e, wId.String(), "posting-multiple-test", "posting-multiple-test", "posting-multiple-test")
	updateProjectPosting(e, pIdM, []string{"https://example.com"})
	mIdM, mResM := createModel(e, pIdM, "multi-model", "multi-model", "multi-model")
	mKeyM := mResM.Path("$.data.createModel.model.key").Raw().(string)
	updateModelPostingEnabled(e, mIdM, true)

	// single=false (default), multiple=false
	createField(e, mIdM, "tag", "", "tag", false, false, false, false, "Text", map[string]any{"text": map[string]any{}})
	// multiple=true
	createField(e, mIdM, "tags", "", "tags", true, false, false, false, "Text", map[string]any{"text": map[string]any{}})
	// multiple integer with constraints
	createField(e, mIdM, "counts", "", "counts", true, false, false, false, "Integer", map[string]any{"integer": map[string]any{"min": 1, "max": 10}})

	postM := func(fields map[string]any) *httpexpect.Object {
		return e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pIdM, mKeyM).
			WithHeader("Origin", "https://example.com").
			WithJSON(map[string]any{"fields": fields}).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object()
	}
	postMOK := func(fields map[string]any) {
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pIdM, mKeyM).
			WithHeader("Origin", "https://example.com").
			WithJSON(map[string]any{"fields": fields}).
			Expect().
			Status(http.StatusAccepted)
	}

	t.Run("single field accepts scalar", func(t *testing.T) {
		postMOK(map[string]any{"tag": "one"})
	})
	t.Run("single field rejects array with multiple values", func(t *testing.T) {
		assertFieldError(postM(map[string]any{"tag": []any{"one", "two"}}), "tag", "TYPE_MISMATCH")
	})
	t.Run("multiple field accepts array of values", func(t *testing.T) {
		postMOK(map[string]any{"tags": []any{"one", "two", "three"}})
	})
	t.Run("multiple field rejects scalar", func(t *testing.T) {
		assertFieldError(postM(map[string]any{"tags": "one"}), "tags", "TYPE_MISMATCH")
	})
	t.Run("multiple field reports type mismatch on invalid item in array", func(t *testing.T) {
		assertFieldError(postM(map[string]any{"counts": []any{float64(1), map[string]any{"bad": "value"}}}), "counts[1]", "TYPE_MISMATCH")
	})
	t.Run("multiple field reports constraint violation on item out of range", func(t *testing.T) {
		assertFieldError(postM(map[string]any{"counts": []any{float64(5), float64(999)}}), "counts[1]", "CONSTRAINT_VIOLATION")
	})
	t.Run("multiple field accepts all valid items", func(t *testing.T) {
		postMOK(map[string]any{"counts": []any{float64(1), float64(5), float64(10)}})
	})

	// --- unsupported field types (Asset, Reference) are silently skipped ---

	pIdU, _ := createProject(e, wId.String(), "posting-unsupported-test", "posting-unsupported-test", "posting-unsupported-test")
	updateProjectPosting(e, pIdU, []string{"https://example.com"})
	mIdU, mResU := createModel(e, pIdU, "unsupported-model", "unsupported-model", "unsupported-model")
	mKeyU := mResU.Path("$.data.createModel.model.key").Raw().(string)
	updateModelPostingEnabled(e, mIdU, true)
	createField(e, mIdU, "name", "", "name", false, false, false, false, "Text", map[string]any{"text": map[string]any{}})
	createField(e, mIdU, "attachment", "", "attachment", false, false, false, false, "Asset", map[string]any{"asset": map[string]any{}})

	t.Run("Asset field value in body is silently ignored and item is created", func(t *testing.T) {
		// Asset and Reference fields are excluded from posting validation and creation.
		// Submitting values for them must not cause an error.
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pIdU, mKeyU).
			WithHeader("Origin", "https://example.com").
			WithJSON(map[string]any{"fields": map[string]any{
				"name":       "test",
				"attachment": id.NewAssetID().String(),
			}}).
			Expect().
			Status(http.StatusAccepted).
			JSON().Object().ContainsKey("id")
	})
}

func TestPublicAPI_PostingCORS(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)

	pId, _ := createProject(e, wId.String(), "cors-test", "cors-test", "cors-test")
	mCorId, mRes := createModel(e, pId, "cors-model", "cors-model", "cors-model")
	mKey := mRes.Path("$.data.createModel.model.key").Raw().(string)

	// one allowed origin configured
	updateProjectPosting(e, pId, []string{"https://example.com"})
	updateModelPostingEnabled(e, mCorId, true)

	t.Run("no origins configured returns 403", func(t *testing.T) {
		updateProjectPosting(e, pId, []string{})
		defer updateProjectPosting(e, pId, []string{"https://example.com"})

		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "https://example.com").
			Expect().
			Status(http.StatusForbidden).
			JSON().Object().Value("error").IsEqual("origin_not_allowed")
	})

	t.Run("absent origin passes through (non-browser client)", func(t *testing.T) {
		posting := getProjectPosting(e, pId)
		t.Logf("DEBUG posting state: %+v", posting.Raw())
		res := e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			Expect()
		t.Logf("DEBUG response body: %s", res.Body().Raw())
		res.Status(http.StatusAccepted)
		res.Header("Access-Control-Allow-Origin").IsEmpty()
	})

	t.Run("wrong origin returns 403", func(t *testing.T) {
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "https://evil.com").
			Expect().
			Status(http.StatusForbidden).
			JSON().Object().Value("error").IsEqual("origin_not_allowed")
	})

	t.Run("http origin rejected when allowed origin is https", func(t *testing.T) {
		// http://example.com must not match the configured https://example.com origin.
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "http://example.com").
			Expect().
			Status(http.StatusForbidden).
			JSON().Object().Value("error").IsEqual("origin_not_allowed")
	})

	t.Run("matching origin returns 202 with ACAO header", func(t *testing.T) {
		res := e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "https://example.com").
			Expect().
			Status(http.StatusAccepted)
		res.Header("Access-Control-Allow-Origin").IsEqual("https://example.com")
	})

	t.Run("OPTIONS preflight approved returns 204 with CORS headers", func(t *testing.T) {
		res := e.OPTIONS("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "https://example.com").
			WithHeader("Access-Control-Request-Method", "POST").
			Expect().
			Status(http.StatusNoContent)
		res.Header("Access-Control-Allow-Origin").IsEqual("https://example.com")
		res.Header("Access-Control-Allow-Methods").IsEqual("POST")
		res.Header("Access-Control-Allow-Headers").IsEqual("Content-Type")
	})

	t.Run("OPTIONS preflight rejected returns 403", func(t *testing.T) {
		res := e.OPTIONS("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "https://evil.com").
			WithHeader("Access-Control-Request-Method", "POST").
			Expect().
			Status(http.StatusForbidden)
		res.Header("Access-Control-Allow-Origin").IsEmpty()
	})
}

func TestPublicAPI_PostItem_RateLimit(t *testing.T) {
	const burst = 3
	e := StartServer(t, &app.Config{
		Public_RateLimit: app.RateLimitConfig{
			RatePerMinute: 1,
			Burst:         burst,
		},
	}, true, baseSeederUser)

	pId, _ := createProject(e, wId.String(), "ratelimit-test", "ratelimit-test", "ratelimit-test")
	mId, mRes := createModel(e, pId, "ratelimit-model", "ratelimit-model", "ratelimit-model")
	mKey := mRes.Path("$.data.createModel.model.key").Raw().(string)
	updateProjectPosting(e, pId, []string{"https://allowed.com"})
	updateModelPostingEnabled(e, mId, true)

	post := func() *httpexpect.Response {
		return e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "https://allowed.com").
			Expect()
	}

	t.Run("requests within the burst pass through", func(t *testing.T) {
		for range burst {
			post().Status(http.StatusAccepted)
		}
	})

	t.Run("request exceeding the burst returns 429 with Retry-After", func(t *testing.T) {
		res := post().Status(http.StatusTooManyRequests)
		res.Header("Retry-After").NotEmpty()
		res.JSON().Object().Value("code").IsEqual("rate_limited")
	})

	t.Run("read-only GET endpoints are not rate limited", func(t *testing.T) {
		for range burst + 2 {
			e.GET("/api/p/{workspace}/{project}", wId.String(), pId).
				Expect().
				Status(http.StatusOK)
		}
	})
}

func TestPublicAPI_PostItem_RateLimit_BadRequests(t *testing.T) {
	const burst = 3
	e := StartServer(t, &app.Config{
		Public_RateLimit: app.RateLimitConfig{
			RatePerMinute: 1,
			Burst:         burst,
		},
	}, true, baseSeederUser)

	pId, _ := createProject(e, wId.String(), "ratelimit-bad-test", "ratelimit-bad-test", "ratelimit-bad-test")
	mId, mRes := createModel(e, pId, "ratelimit-bad-model", "ratelimit-bad-model", "ratelimit-bad-model")
	mKey := mRes.Path("$.data.createModel.model.key").Raw().(string)
	updateProjectPosting(e, pId, []string{"https://allowed.com"})
	updateModelPostingEnabled(e, mId, true)

	postBadJSON := func() *httpexpect.Response {
		return e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "https://allowed.com").
			WithHeader("Content-Type", "application/json").
			WithBytes([]byte(`{bad json`)).
			Expect()
	}

	t.Run("malformed JSON requests count against the rate limit", func(t *testing.T) {
		// Exhaust the burst with bad JSON requests; they should each consume a token.
		for range burst {
			postBadJSON().Status(http.StatusBadRequest)
		}
		// The next request — even a well-formed one — must be rate limited.
		e.POST("/api/p/{workspace}/{project}/{model}/items", wId.String(), pId, mKey).
			WithHeader("Origin", "https://allowed.com").
			WithHeader("Content-Type", "application/json").
			WithBytes([]byte(`{"fields":{}}`)).
			Expect().
			Status(http.StatusTooManyRequests).
			JSON().Object().Value("code").IsEqual("rate_limited")
	})
}

func TestPublicAPI_IDsBoundToURL(t *testing.T) {
	e, r, _ := StartServerWithRepos(t, &app.Config{
		AssetBaseURL: "https://example.com",
	}, true, publicAPIBindingSeeder)

	t.Run("asset of another project is not found", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/assets/{assetid}", pApiW1Alias, pApiP3Alias, pApiP3A1Id).
			Expect().
			Status(http.StatusOK)

		e.GET("/api/p/{workspace}/{project}/assets/{assetid}", pApiW1Alias, pApiP1Alias, pApiP3A1Id).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{"error": "not found"})
	})

	t.Run("item of another model is not found", func(t *testing.T) {
		e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M1Key, pApiP1M2I1Id).
			Expect().
			Status(http.StatusNotFound).
			JSON().
			IsEqual(map[string]any{"error": "not found"})
	})

	t.Run("reference to a draft-only item is omitted", func(t *testing.T) {
		obj := e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M2Key, pApiP1M2I2Id).
			Expect().
			Status(http.StatusOK).
			JSON().Object()
		obj.Value("id").IsEqual(pApiP1M2I2Id.String())
		obj.NotContainsKey(pApiP1S2F2Key)
	})

	t.Run("reference to an item of a private model is omitted", func(t *testing.T) {
		ctx := context.Background()
		prj := lo.Must(r.Project.FindByID(ctx, pApiP1Id))
		prj.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(id.ModelIDList{pApiP1M2Id}, true), nil))
		lo.Must0(r.Project.Save(ctx, prj))

		e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M1Key, pApiP1M1I1Id).
			Expect().
			Status(http.StatusNotFound)

		obj := e.GET("/api/p/{workspace}/{project}/{model}/{item}", pApiW1Alias, pApiP1Alias, pApiP1M2Key, pApiP1M2I1Id).
			Expect().
			Status(http.StatusOK).
			JSON().Object()
		obj.Value("id").IsEqual(pApiP1M2I1Id.String())
		obj.Value(pApiP1S2F1Key).IsEqual("bbb")
		obj.NotContainsKey(pApiP1S2F2Key)
	})
}

func publicAPIBindingSeeder(ctx context.Context, r *repo.Container, g *gateway.Container) error {
	if err := publicAPISeeder(ctx, r, g); err != nil {
		return err
	}
	uid := pApiUid

	p1m2 := lo.Must(r.Model.FindByID(ctx, pApiP1M2Id))
	p1s2 := lo.Must(r.Schema.FindByID(ctx, p1m2.Schema()))
	p1m2i2 := item.New().
		ID(pApiP1M2I2Id).
		Model(p1m2.ID()).
		Schema(p1s2.ID()).
		Project(pApiP1Id).
		Thread(id.NewThreadID().Ref()).
		User(uid).
		Fields([]*item.Field{
			item.NewField(p1s2.Fields()[0].ID(), value.TypeText.Value("ccc").AsMultiple(), nil),
			item.NewField(p1s2.Fields()[1].ID(), value.TypeReference.Value(pApiP1M1I4Id).AsMultiple(), nil),
		}).MustBuild()
	lo.Must0(r.Item.Save(ctx, p1m2i2))
	lo.Must0(r.Item.UpdateRef(ctx, p1m2i2.ID(), version.Public, version.Latest.OrVersion().Ref()))

	p3 := project.New().ID(pApiP3Id).Workspace(accountdomain.WorkspaceID(pApiW1Id)).Alias(pApiP3Alias).Accessibility(project.NewPublicAccessibility()).MustBuild()
	lo.Must0(r.Project.Save(ctx, p3))

	p3a1 := asset.New().ID(pApiP3A1Id).Project(pApiP3Id).CreatedByUser(uid).Size(1).Thread(id.NewThreadID().Ref()).FileName("ddd.zip").UUID(uuid.NewString()).MustBuild()
	lo.Must0(r.Asset.Save(ctx, p3a1))
	lo.Must0(r.AssetFile.Save(ctx, p3a1.ID(), asset.NewFile().Name("ddd.zip").Path("ddd.zip").ContentType("application/zip").Size(10).Build()))

	return nil
}

func publicAPISeeder(ctx context.Context, r *repo.Container, _ *gateway.Container) error {
	uid := accountdomain.NewUserID()
	pApiUid = uid

	/// Workspace
	wid := accountdomain.WorkspaceID(pApiW1Id)
	w := workspace.New().ID(wid).Name("Test Workspace").Alias(pApiW1Alias).Members(map[accountdomain.UserID]workspace.Member{
		uid: {Role: workspace.RoleOwner, InvitedBy: uid},
	}).MustBuild()
	lo.Must0(r.Workspace.Save(ctx, w))

	/// Project 1 (Public Project)
	p1 := project.New().ID(pApiP1Id).Workspace(wid).Alias(pApiP1Alias).Accessibility(project.NewPublicAccessibility()).MustBuild()
	lo.Must0(r.Project.Save(ctx, p1))

	/// Project 1 Asset 1
	p1a1 := asset.New().ID(pApiP1A1Id).Project(pApiP1Id).CreatedByUser(uid).Size(1).Thread(id.NewThreadID().Ref()).FileName("aaa.zip").UUID(pApiA1UUID).MustBuild()
	lo.Must0(r.Asset.Save(ctx, p1a1))

	p1a1c := []*asset.File{
		asset.NewFile().Name("bbb.txt").Path("aaa/bbb.txt").Build(),
		asset.NewFile().Name("ccc.txt").Path("aaa/ccc.txt").Build(),
	}
	p1a1f := asset.NewFile().Name("aaa.zip").Path("aaa.zip").ContentType("application/zip").Size(10).Children(p1a1c).Build()
	lo.Must0(r.AssetFile.Save(ctx, p1a1.ID(), p1a1f))

	/// Project 1 Asset 2
	p1a2 := asset.New().ID(pApiP1A2Id).Project(pApiP1Id).CreatedByUser(uid).Size(1).Thread(id.NewThreadID().Ref()).FileName("aaa.zip").UUID(pApiA2UUID).MustBuild()
	lo.Must0(r.Asset.Save(ctx, p1a2))

	p1a2f := p1a1f
	lo.Must0(r.AssetFile.Save(ctx, p1a2.ID(), p1a2f))

	/// Project 1 Model 1
	p1s1txt1Id := id.NewFieldID()
	gst := schema.GeometryObjectSupportedTypeList{schema.GeometryObjectSupportedTypePoint, schema.GeometryObjectSupportedTypeLineString}
	gest := schema.GeometryEditorSupportedTypeList{schema.GeometryEditorSupportedTypePoint, schema.GeometryEditorSupportedTypeLineString}
	p1s1 := schema.New().ID(pApiP1S1Id).Project(pApiP1Id).Workspace(p1.Workspace()).
		Fields(schema.FieldList{
			schema.NewField(schema.NewText(nil).TypeProperty()).ID(p1s1txt1Id).Name(pApiP1S1F1Key).Key(id.NewKey(pApiP1S1F1Key)).MustBuild(),
			schema.NewField(schema.NewAsset().TypeProperty()).NewID().Name(pApiP1S1F2Key).Key(id.NewKey(pApiP1S1F2Key)).MustBuild(),
			schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Name(pApiP1S1F3Key).Key(id.NewKey(pApiP1S1F3Key)).Multiple(true).MustBuild(),
			schema.NewField(schema.NewAsset().TypeProperty()).NewID().Name(pApiP1S1F4Key).Key(id.NewKey(pApiP1S1F4Key)).Multiple(true).MustBuild(),
			schema.NewField(schema.NewGeometryObject(gst).TypeProperty()).NewID().Name(pApiP1S1F5Key).Key(id.NewKey(pApiP1S1F5Key)).MustBuild(),
			schema.NewField(schema.NewGeometryEditor(gest).TypeProperty()).NewID().Name(pApiP1S1F6Key).Key(id.NewKey(pApiP1S1F6Key)).MustBuild(),
		}).TitleField(p1s1txt1Id.Ref()).
		MustBuild()
	lo.Must0(r.Schema.Save(ctx, p1s1))

	p1m1 := model.New().ID(pApiP1M1Id).Project(pApiP1Id).Schema(p1s1.ID()).Key(id.NewKey(pApiP1M1Key)).MustBuild()
	lo.Must0(r.Model.Save(ctx, p1m1))

	/// Project 1 Model 2
	p1s2 := schema.New().NewID().Project(pApiP1Id).Workspace(p1.Workspace()).
		Fields(schema.FieldList{
			schema.NewField(schema.NewText(nil).TypeProperty()).ID(p1s1txt1Id).Name(pApiP1S2F1Key).Key(id.NewKey(pApiP1S2F1Key)).MustBuild(),
			schema.NewField(schema.NewReference(p1m1.ID(), p1m1.Schema(), nil, nil).TypeProperty()).NewID().Name(pApiP1S2F2Key).Key(id.NewKey(pApiP1S2F2Key)).MustBuild(),
		}).MustBuild()
	lo.Must0(r.Schema.Save(ctx, p1s2))

	p1m2 := model.New().ID(pApiP1M2Id).Project(pApiP1Id).Schema(p1s2.ID()).Name(pApiP1M2Key).Key(id.NewKey(pApiP1M2Key)).MustBuild()
	lo.Must0(r.Model.Save(ctx, p1m2))

	/// Project 1 Model 3
	p1g1f1Id := id.NewFieldID()
	p1g1s := schema.New().NewID().Project(p1.ID()).Workspace(p1.Workspace()).Fields(schema.FieldList{
		schema.NewField(schema.NewText(nil).TypeProperty()).ID(p1g1f1Id).Name("text").Key(id.NewKey("text")).MustBuild(),
	}).MustBuild()
	lo.Must0(r.Schema.Save(ctx, p1g1s))

	p1g1 := group.New().ID(id.NewGroupID()).Project(p1.ID()).Schema(p1g1s.ID()).Name("group1").Key(id.NewKey("group1")).MustBuild()
	lo.Must0(r.Group.Save(ctx, p1g1))

	p1g2f1Id := id.NewFieldID()
	p1g2s := schema.New().NewID().Project(p1.ID()).Workspace(p1.Workspace()).Fields(schema.FieldList{
		schema.NewField(schema.NewText(nil).TypeProperty()).ID(p1g2f1Id).Name("text2").Key(id.NewKey("text2")).MustBuild(),
	}).MustBuild()
	lo.Must0(r.Schema.Save(ctx, p1g2s))

	p1g2 := group.New().ID(id.NewGroupID()).Project(p1.ID()).Schema(p1g2s.ID()).Name("group2").Key(id.NewKey("group2")).MustBuild()
	lo.Must0(r.Group.Save(ctx, p1g2))

	p1s3g1Id := id.NewFieldID()
	p1s3g2Id := id.NewFieldID()
	p1s3geo1Id := id.NewFieldID()
	p1s3 := schema.New().NewID().Project(p1.ID()).Workspace(p1.Workspace()).Fields(schema.FieldList{
		schema.NewField(schema.NewGroup(p1g1.ID()).TypeProperty()).ID(p1s3g1Id).Name(pApiP1S3F1Key).Key(id.NewKey(pApiP1S3F1Key)).MustBuild(),
		schema.NewField(schema.NewGroup(p1g2.ID()).TypeProperty()).ID(p1s3g2Id).Name(pApiP1S3F2Key).Key(id.NewKey(pApiP1S3F2Key)).Multiple(true).MustBuild(),
		schema.NewField(schema.NewGeometryObject(gst).TypeProperty()).ID(p1s3geo1Id).Name(pApiP1S3F3Key).Key(id.NewKey(pApiP1S3F3Key)).MustBuild(),
	}).MustBuild()
	lo.Must0(r.Schema.Save(ctx, p1s3))

	p1m3 := model.New().ID(pApiP1M3Id).Project(pApiP1Id).Schema(p1s3.ID()).Name(pApiP1M3Key).Key(id.NewKey(pApiP1M3Key)).MustBuild()
	lo.Must0(r.Model.Save(ctx, p1m3))

	/// Project 1 Model 4
	p1s4 := p1s3.Clone()
	lo.Must0(r.Schema.Save(ctx, p1s4))

	p1m4 := model.New().ID(pApiP1M4Id).Project(p1.ID()).Schema(p1s4.ID()).Key(id.NewKey(pApiP1M4Key)).MustBuild()
	lo.Must0(r.Model.Save(ctx, p1m4))

	p1m1i1 := item.New().
		ID(pApiP1M1I1Id).
		Model(p1m1.ID()).
		Schema(p1s1.ID()).
		Project(pApiP1Id).
		Thread(id.NewThreadID().Ref()).
		User(uid).
		Fields([]*item.Field{
			item.NewField(p1s1.Fields()[0].ID(), value.TypeText.Value("aaa").AsMultiple(), nil),
			item.NewField(p1s1.Fields()[1].ID(), value.TypeAsset.Value(p1a1.ID()).AsMultiple(), nil),
		}).MustBuild()
	pApiP1M1I1Ts = p1m1i1.Timestamp().UTC().Truncate(time.Millisecond)

	p1m1i2 := item.New().
		ID(pApiP1M1I2Id).
		Model(p1m1.ID()).
		Schema(p1s1.ID()).
		Project(pApiP1Id).
		Thread(id.NewThreadID().Ref()).
		User(uid).
		Fields([]*item.Field{
			item.NewField(p1s1.Fields()[0].ID(), value.TypeText.Value("bbb").AsMultiple(), nil),
		}).MustBuild()
	pApiP1M1I2Ts = p1m1i2.Timestamp().UTC().Truncate(time.Millisecond)

	p1m1i3 := item.New().
		ID(pApiP1M1I3Id).
		Model(p1m1.ID()).
		Schema(p1s1.ID()).
		Project(pApiP1Id).
		Thread(id.NewThreadID().Ref()).
		User(uid).
		Fields([]*item.Field{
			item.NewField(p1s1.Fields()[0].ID(), value.TypeText.Value("ccc").AsMultiple(), nil),
			item.NewField(p1s1.Fields()[1].ID(), value.TypeAsset.Value(pApiP1A2Id).AsMultiple(), nil),
			item.NewField(p1s1.Fields()[2].ID(), value.NewMultiple(value.TypeText, []any{"aaa", "bbb", "ccc"}), nil),
			item.NewField(p1s1.Fields()[3].ID(), value.TypeAsset.Value(p1a1.ID()).AsMultiple(), nil),
		}).MustBuild()
	pApiP1M1I3Ts = p1m1i3.Timestamp().UTC().Truncate(time.Millisecond)

	p1m1i4 := item.New().
		ID(pApiP1M1I4Id).
		Model(p1m1.ID()).
		Schema(p1s1.ID()).
		Project(pApiP1Id).
		Thread(id.NewThreadID().Ref()).
		User(uid).
		Fields([]*item.Field{
			item.NewField(p1s1.Fields()[0].ID(), value.TypeText.Value("ddd").AsMultiple(), nil),
		}).MustBuild()

	p1m1i5 := item.New().
		ID(pApiP1M1I5Id).
		Model(p1m1.ID()).
		Schema(p1s1.ID()).
		Project(pApiP1Id).
		Thread(id.NewThreadID().Ref()).
		User(uid).
		Fields([]*item.Field{
			item.NewField(p1s1.Fields()[0].ID(), value.TypeText.Value("eee").AsMultiple(), nil),
			item.NewField(p1s1.Fields()[1].ID(), value.TypeAsset.Value(pApiP1A2Id).AsMultiple(), nil),
			item.NewField(p1s1.Fields()[2].ID(), value.NewMultiple(value.TypeText, []any{"aaa", "bbb", "ccc"}), nil),
			item.NewField(p1s1.Fields()[3].ID(), value.TypeAsset.Value(p1a1.ID()).AsMultiple(), nil),
			item.NewField(p1s1.Fields()[4].ID(), value.TypeGeometryObject.Value("{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}").AsMultiple(), nil),
			item.NewField(p1s1.Fields()[5].ID(), value.TypeGeometryEditor.Value("{\"coordinates\":[[139.65439725962517,36.34793305387103],[139.61688622815393,35.910803456352724]],\"type\":\"LineString\"}").AsMultiple(), nil),
		}).MustBuild()
	pApiP1M1I5Ts = p1m1i5.Timestamp().UTC().Truncate(time.Millisecond)

	p1m2i1 := item.New().
		ID(pApiP1M2I1Id).
		Model(p1m2.ID()).
		Schema(p1s2.ID()).
		Project(pApiP1Id).
		Thread(id.NewThreadID().Ref()).
		User(uid).
		Fields([]*item.Field{
			item.NewField(p1s2.Fields()[0].ID(), value.TypeText.Value("bbb").AsMultiple(), nil),
			item.NewField(p1s2.Fields()[1].ID(), value.TypeReference.Value(p1m1i1.ID()).AsMultiple(), nil),
		}).MustBuild()
	pApiP1M2I1Ts = p1m2i1.Timestamp().UTC().Truncate(time.Millisecond)

	p1m3i1 := item.New().
		ID(pApiP1M3I1Id).
		Model(p1m3.ID()).
		Schema(p1s3.ID()).
		Project(p1.ID()).
		Thread(id.NewThreadID().Ref()).
		User(uid).
		Fields([]*item.Field{
			item.NewField(p1s3.Fields()[0].ID(), value.TypeText.Value("aaa").AsMultiple(), nil),
		}).MustBuild()

	p1m4i8ig1 := id.NewItemGroupID()
	p1m4i8ig2 := id.NewItemGroupID()
	p1m4i1 := item.New().
		ID(pApiP1M4I1Id).
		Model(p1m4.ID()).
		Schema(p1s4.ID()).
		Project(p1.ID()).
		Thread(id.NewThreadID().Ref()).
		IsMetadata(false).
		User(uid).
		Fields([]*item.Field{
			item.NewField(p1s3g1Id, value.TypeGroup.Value(p1m4i8ig1).AsMultiple(), nil),
			item.NewField(p1s3g2Id, value.MultipleFrom(value.TypeGroup, []*value.Value{value.TypeGroup.Value(p1m4i8ig2)}), nil),
			item.NewField(p1s3geo1Id, value.TypeGeometryObject.Value("{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}").AsMultiple(), nil),
			item.NewField(p1g1f1Id, value.TypeText.Value("aaa").AsMultiple(), p1m4i8ig1.Ref()),
			item.NewField(p1g2f1Id, value.TypeText.Value("bbb").AsMultiple(), p1m4i8ig2.Ref()),
		}).
		MustBuild()

	lo.Must0(r.Item.Save(ctx, p1m1i1))
	lo.Must0(r.Item.UpdateRef(ctx, p1m1i1.ID(), version.Public, version.Latest.OrVersion().Ref()))
	lo.Must0(r.Item.Save(ctx, p1m1i2))
	lo.Must0(r.Item.UpdateRef(ctx, p1m1i2.ID(), version.Public, version.Latest.OrVersion().Ref()))
	lo.Must0(r.Item.Save(ctx, p1m1i3))
	lo.Must0(r.Item.UpdateRef(ctx, p1m1i3.ID(), version.Public, version.Latest.OrVersion().Ref()))
	lo.Must0(r.Item.Save(ctx, p1m1i4))
	// lo.Must0(r.Item.UpdateRef(ctx, p1m1i4.ID(), version.Public, version.Latest.OrVersion().Ref()))
	lo.Must0(r.Item.Save(ctx, p1m1i5))
	lo.Must0(r.Item.UpdateRef(ctx, p1m1i5.ID(), version.Public, version.Latest.OrVersion().Ref()))
	lo.Must0(r.Item.Save(ctx, p1m2i1))
	lo.Must0(r.Item.UpdateRef(ctx, p1m2i1.ID(), version.Public, version.Latest.OrVersion().Ref()))
	lo.Must0(r.Item.Save(ctx, p1m3i1))
	lo.Must0(r.Item.UpdateRef(ctx, p1m3i1.ID(), version.Public, version.Latest.OrVersion().Ref()))

	lo.Must0(r.Item.Save(ctx, p1m4i1))
	lo.Must0(r.Item.UpdateRef(ctx, p1m4i1.ID(), version.Public, version.Latest.OrVersion().Ref()))

	/// Project 2 (Private Project)
	p2 := project.New().
		ID(pApiP2Id).
		Workspace(wid).
		Alias(pApiP2Alias).
		Accessibility(project.NewPrivateAccessibility(*project.NewPublicationSettings(nil, false), nil)).
		MustBuild()
	lo.Must0(r.Project.Save(ctx, p2))

	/// Project 2 Model 1
	p2s1 := schema.New().NewID().Project(p2.ID()).Workspace(p2.Workspace()).Fields(schema.FieldList{}).MustBuild()
	lo.Must0(r.Schema.Save(ctx, p2s1))

	p2m1 := model.New().ID(pApiP2M1Id).Project(p2.ID()).Schema(p2s1.ID()).Key(id.NewKey(pApiP2M1Key)).MustBuild()
	lo.Must0(r.Model.Save(ctx, p2m1))

	/// Project 2 Model 2
	p2s2 := schema.New().NewID().Project(p2.ID()).Workspace(p2.Workspace()).Fields(schema.FieldList{}).MustBuild()
	lo.Must0(r.Schema.Save(ctx, p2s2))

	p2m2 := model.New().NewID().Project(p2.ID()).Schema(p2s2.ID()).Key(id.NewKey(pApiP2M2Key)).MustBuild()
	lo.Must0(r.Model.Save(ctx, p2m2))

	p2.SetAccessibility(*project.NewPrivateAccessibility(*project.NewPublicationSettings(id.ModelIDList{p2m2.ID()}, false), nil))
	lo.Must0(r.Project.Save(ctx, p2))

	return nil
}
