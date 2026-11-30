package publicapi

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/asset"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/rerror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestController_GetAsset(t *testing.T) {
	t.Parallel()

	f := setupPublicReadTest(t)
	saveAsset := func(pid id.ProjectID) *asset.Asset {
		a := asset.New().NewID().Project(pid).CreatedByUser(accountdomain.NewUserID()).
			Thread(id.NewThreadID().Ref()).Size(1).NewUUID().MustBuild()
		require.NoError(t, f.db.Asset.Save(f.ctx, a))
		require.NoError(t, f.db.AssetFile.Save(f.ctx, a.ID(), asset.NewFile().Name("a.txt").Path("a.txt").Size(1).Build()))
		return a
	}
	own := saveAsset(f.pid)
	otherProject := saveAsset(id.NewProjectID())

	tests := []struct {
		name    string
		assetID id.AssetID
		wantErr error
	}{
		{name: "asset of the URL project", assetID: own.ID()},
		{name: "asset of another project", assetID: otherProject.ID(), wantErr: rerror.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := f.ctrl.GetAsset(f.ctx, f.wAlias, f.pAlias, tt.assetID.String())
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.assetID.String(), got.ID)
		})
	}
}
