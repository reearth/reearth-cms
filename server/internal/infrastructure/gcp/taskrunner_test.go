package gcp

import (
	"context"
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/task"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskRunner(t *testing.T) {
	assetID := ""
	path := ""
	gcsBucket := ""
	gcpProject := ""
	gcpRegion := ""
	decompressorImage := ""
	copierImage := ""

	if assetID == "" || path == "" || gcsBucket == "" || gcpProject == "" || gcpRegion == "" {
		t.Skip("assetID, path, gcsBucket, gcpProject, gcpRegion must be set")
	}

	task := task.Payload{
		DecompressAsset: &task.DecompressAssetPayload{
			AssetID: assetID,
			Path:    path,
		},
	}

	ctx := context.Background()
	tr, err := NewTaskRunner(ctx, &TaskConfig{
		GCPProject:        gcpProject,
		GCPRegion:         gcpRegion,
		GCSBucket:         gcsBucket,
		DecompressorImage: decompressorImage,
		DecompressorTopic: "decompress",
		CopierImage:       copierImage,
	})
	require.NoError(t, err)

	err = tr.Run(ctx, task)
	require.NoError(t, err)
}

func TestImportItemsEnv(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mock bool
		want string
	}{
		{name: "accounts database", mock: false, want: "REEARTH_CMS_ACCOUNTS_MOCK=false"},
		{name: "mock", mock: true, want: "REEARTH_CMS_ACCOUNTS_MOCK=true"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := importItemsEnv(&TaskConfig{GCSBucket: "b", DBName: "cms", AccountDBName: "acc", AccountsMock: tt.mock})

			assert.Equal(t, []string{
				"REEARTH_CMS_GCS_BUCKETNAME=b",
				"REEARTH_CMS_DB_CMS=cms",
				"REEARTH_CMS_DB_ACCOUNT=acc",
				tt.want,
			}, got)
		})
	}
}
