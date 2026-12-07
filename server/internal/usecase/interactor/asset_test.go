package interactor

import (
	"bytes"
	"context"
	"io"
	"os"
	"path"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/fs"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/asset"
	"github.com/reearth/reearth-cms/server/pkg/file"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/task"
	"github.com/reearth/reearth-cms/server/pkg/thread"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/account/accountdomain/user"
	"github.com/reearth/reearthx/account/accountdomain/workspace"
	"github.com/reearth/reearthx/account/accountusecase"
	"github.com/reearth/reearthx/idx"
	"github.com/reearth/reearthx/rerror"
	"github.com/reearth/reearthx/usecasex"
	"github.com/samber/lo"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAsset_FindByID(t *testing.T) {
	g := gateway.Container{
		File: lo.Must(fs.NewFile(afero.NewMemMapFs(), "", false)),
	}
	pid := id.NewProjectID()
	id1 := id.NewAssetID()
	uid1 := accountdomain.NewUserID()
	a1 := asset.New().
		ID(id1).
		Project(pid).
		CreatedByUser(uid1).
		Size(1000).
		Thread(id.NewThreadID().Ref()).
		NewUUID().
		MustBuild()

	op := &usecase.Operator{}

	type args struct {
		id       id.AssetID
		operator *usecase.Operator
	}

	tests := []struct {
		name    string
		seeds   asset.List
		args    args
		want    *asset.Asset
		wantErr error
	}{
		{
			name:  "Not found in empty db",
			seeds: asset.List{},
			args: args{
				id:       id.NewAssetID(),
				operator: op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name:  "Not found",
			seeds: asset.List{a1},
			args: args{
				id:       id.NewAssetID(),
				operator: op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name:  "Found 1",
			seeds: asset.List{a1},
			args: args{
				id:       id1,
				operator: op,
			},
			want:    a1,
			wantErr: nil,
		},
		{
			name: "Found 2",
			seeds: asset.List{
				a1,
				asset.New().
					NewID().
					Project(id.NewProjectID()).
					CreatedByUser(accountdomain.NewUserID()).
					Size(1000).
					Thread(id.NewThreadID().Ref()).
					NewUUID().
					MustBuild(),
				asset.New().
					NewID().
					Project(id.NewProjectID()).
					CreatedByUser(accountdomain.NewUserID()).
					Size(1000).
					Thread(id.NewThreadID().Ref()).
					NewUUID().
					MustBuild(),
			},
			args: args{
				id:       id1,
				operator: op,
			},
			want:    a1,
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()

			for _, a := range tc.seeds {
				err := db.Asset.Save(ctx, a.Clone())
				assert.NoError(t, err)
			}
			assetUC := NewAsset(db, &g)

			got, err := assetUC.FindByID(ctx, tc.args.id, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			// assert always fails on comparing functions
			got.SetAccessInfoResolver(nil)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAsset_DecompressByID(t *testing.T) {
	g := gateway.Container{
		File: lo.Must(fs.NewFile(afero.NewMemMapFs(), "", false)),
	}
	ws1 := workspace.New().NewID().MustBuild()
	pid1 := id.NewProjectID()
	id1 := id.NewAssetID()
	uid1 := accountdomain.NewUserID()
	u1 := user.New().ID(uid1).Name("aaa").Email("aaa@bbb.com").Workspace(ws1.ID()).MustBuild()
	a1 := asset.New().
		ID(id1).
		Project(pid1).
		CreatedByUser(uid1).
		Size(1000).
		FileName("aaa.zip").
		Thread(id.NewThreadID().Ref()).
		NewUUID().
		MustBuild()

	type args struct {
		id       id.AssetID
		operator *usecase.Operator
	}

	tests := []struct {
		name    string
		seeds   asset.List
		args    args
		want    *asset.Asset
		wantErr error
	}{
		{
			name:  "No user or integration",
			seeds: asset.List{},
			args: args{
				id: id.NewAssetID(),
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{},
				},
			},
			want:    nil,
			wantErr: interfaces.ErrInvalidOperator,
		},
		{
			name:  "Operation denied",
			seeds: asset.List{a1},
			args: args{
				id: a1.ID(),
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{
						User:               new(u1.ID()),
						ReadableWorkspaces: []accountdomain.WorkspaceID{ws1.ID()},
					},
				},
			},
			want:    nil,
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			name:  "not found",
			seeds: asset.List{a1},
			args: args{
				id: asset.NewID(),
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{
						User:             new(u1.ID()),
						OwningWorkspaces: []accountdomain.WorkspaceID{ws1.ID()},
					},
					OwningProjects: []id.ProjectID{pid1},
				},
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()

			for _, a := range tc.seeds {
				err := db.Asset.Save(ctx, a.Clone())
				assert.NoError(t, err)
			}
			assetUC := NewAsset(db, &g)

			got, err := assetUC.Decompress(ctx, tc.args.id, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAsset_FindFileByID(t *testing.T) {
	pid := id.NewProjectID()
	id1 := id.NewAssetID()
	uid1 := accountdomain.NewUserID()
	a1 := asset.New().
		ID(id1).
		Project(pid).
		CreatedByUser(uid1).
		Size(1000).
		Thread(id.NewThreadID().Ref()).
		NewUUID().
		MustBuild()
	af1 := asset.NewFile().Name("xxx").Path("/xxx.zip").GuessContentType().Build()
	op := &usecase.Operator{}

	type args struct {
		id       id.AssetID
		operator *usecase.Operator
	}

	tests := []struct {
		name      string
		seeds     asset.List
		seedFiles map[asset.ID]*asset.File
		args      args
		want      *asset.File
		wantErr   error
	}{
		{
			name:  "Asset Not found",
			seeds: asset.List{a1},
			args: args{
				id:       asset.NewID(),
				operator: op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name:  "Asset file Not found",
			seeds: asset.List{a1},
			seedFiles: map[asset.ID]*asset.File{
				asset.NewID(): af1,
			},
			args: args{
				id:       id1,
				operator: op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name:  "Asset file found",
			seeds: asset.List{a1},
			seedFiles: map[asset.ID]*asset.File{
				id1: af1,
			},
			args: args{
				id:       id1,
				operator: op,
			},
			want:    af1,
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()

			for _, a := range tc.seeds {
				err := db.Asset.Save(ctx, a.Clone())
				assert.NoError(t, err)
			}
			for id, f := range tc.seedFiles {
				err := db.AssetFile.Save(ctx, id, f.Clone())
				assert.Nil(t, err)
			}

			assetUC := NewAsset(db, nil)

			got, err := assetUC.FindFileByID(ctx, tc.args.id, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAsset_FindByIDs(t *testing.T) {
	g := gateway.Container{
		File: lo.Must(fs.NewFile(afero.NewMemMapFs(), "", false)),
	}
	pid1 := id.NewProjectID()
	uid1 := accountdomain.NewUserID()
	id1 := id.NewAssetID()
	id2 := id.NewAssetID()
	tim, _ := time.Parse(time.RFC3339, "2021-03-16T04:19:57.592Z")
	a1 := asset.New().ID(id1).
		Project(pid1).
		CreatedAt(tim).
		CreatedByUser(uid1).
		Size(1000).
		Thread(id.NewThreadID().Ref()).
		NewUUID().
		MustBuild()
	a2 := asset.New().ID(id2).
		Project(pid1).
		CreatedAt(tim).
		CreatedByUser(uid1).
		Size(1000).
		Thread(id.NewThreadID().Ref()).
		NewUUID().
		MustBuild()

	tests := []struct {
		name    string
		seeds   asset.List
		arg     id.AssetIDList
		want    asset.List
		wantErr error
	}{
		{
			name:    "0 count in empty db",
			seeds:   asset.List{},
			arg:     []id.AssetID{},
			want:    nil,
			wantErr: nil,
		},
		{
			name: "0 count with asset for another workspaces",
			seeds: asset.List{
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
			},
			arg:     []id.AssetID{},
			want:    nil,
			wantErr: nil,
		},
		{
			name: "1 count with single asset",
			seeds: asset.List{
				a1,
			},
			arg:     []id.AssetID{id1},
			want:    asset.List{a1},
			wantErr: nil,
		},
		{
			name: "1 count with multi assets",
			seeds: asset.List{
				a1,
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
			},
			arg:     []id.AssetID{id1},
			want:    asset.List{a1},
			wantErr: nil,
		},
		{
			name: "2 count with multi assets",
			seeds: asset.List{
				a1,
				a2,
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
			},
			arg:     []id.AssetID{id1, id2},
			want:    asset.List{a1, a2},
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()

			for _, a := range tc.seeds {
				err := db.Asset.Save(ctx, a.Clone())
				assert.NoError(t, err)
			}
			assetUC := NewAsset(db, &g)

			got, err := assetUC.FindByIDs(ctx, tc.arg, &usecase.Operator{AcOperator: &accountusecase.Operator{}})
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			// assert always fails on comparing functions
			got.SetAccessInfoResolver(nil)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAsset_Search(t *testing.T) {
	g := gateway.Container{
		File: lo.Must(fs.NewFile(afero.NewMemMapFs(), "", false)),
	}
	pid := id.NewProjectID()
	aid1 := id.NewAssetID()
	uid1 := accountdomain.NewUserID()
	a1 := asset.New().ID(aid1).Project(pid).NewUUID().
		CreatedByUser(uid1).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild()

	aid2 := id.NewAssetID()
	uid2 := accountdomain.NewUserID()
	a2 := asset.New().ID(aid2).Project(pid).NewUUID().
		CreatedByUser(uid2).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild()

	aid3 := id.NewAssetID()
	uid3 := accountdomain.NewUserID()
	a3 := asset.New().ID(aid3).Project(pid).NewUUID().
		CreatedByUser(uid3).Size(1000).Thread(id.NewThreadID().Ref()).FileName("a.txt").MustBuild()

	op := &usecase.Operator{}

	type args struct {
		pid      id.ProjectID
		f        interfaces.AssetFilter
		operator *usecase.Operator
	}
	tests := []struct {
		name    string
		seeds   asset.List
		args    args
		want    asset.List
		wantErr error
	}{
		{
			name:  "0 count in empty db",
			seeds: asset.List{},
			args: args{
				pid:      id.NewProjectID(),
				operator: op,
			},
			want:    nil,
			wantErr: nil,
		},
		{
			name: "0 count with asset for another projects",
			seeds: asset.List{
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
			},
			args: args{
				pid:      id.NewProjectID(),
				operator: op,
			},
			want:    nil,
			wantErr: nil,
		},
		{
			name: "1 count with single asset",
			seeds: asset.List{
				a1,
			},
			args: args{
				pid: pid,
				f: interfaces.AssetFilter{
					Pagination: usecasex.CursorPagination{First: new(int64(1))}.Wrap(),
				},
				operator: op,
			},
			want:    asset.List{a1},
			wantErr: nil,
		},
		{
			name: "1 count with multi assets",
			seeds: asset.List{
				a1,
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
			},
			args: args{
				pid: pid,
				f: interfaces.AssetFilter{
					Pagination: usecasex.CursorPagination{First: new(int64(1))}.Wrap(),
				},
				operator: op,
			},
			want:    asset.List{a1},
			wantErr: nil,
		},
		{
			name: "2 count with multi assets",
			seeds: asset.List{
				a1,
				a2,
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild(),
			},
			args: args{
				pid: pid,
				f: interfaces.AssetFilter{
					Pagination: usecasex.CursorPagination{First: new(int64(2))}.Wrap(),
				},
				operator: op,
			},
			want:    asset.List{a1, a2},
			wantErr: nil,
		},
		{
			name: "success content type filter",
			seeds: asset.List{
				asset.New().NewID().Project(id.NewProjectID()).NewUUID().
					CreatedByUser(accountdomain.NewUserID()).Size(1000).
					Thread(id.NewThreadID().Ref()).MustBuild(),
			},
			args: args{
				pid: pid,
				f: interfaces.AssetFilter{
					Pagination:   usecasex.CursorPagination{First: new(int64(1))}.Wrap(),
					ContentTypes: []string{"image/jpeg", "image/png"},
				},
				operator: op,
			},
			want:    nil, // empty as asset file data is not set in Asset object
			wantErr: nil,
		},
		{
			name: "success keyword filter",
			seeds: asset.List{
				a3,
			},
			args: args{
				pid: pid,
				f: interfaces.AssetFilter{
					Pagination: usecasex.CursorPagination{First: new(int64(1))}.Wrap(),
					Keyword:    new("a"),
				},
				operator: op,
			},
			want:    asset.List{a3}, // empty as asset file data is not set in Asset object
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()

			for _, a := range tc.seeds {
				err := db.Asset.Save(ctx, a.Clone())
				assert.NoError(t, err)
			}
			assetUC := NewAsset(db, &g)

			got, _, err := assetUC.Search(ctx, tc.args.pid, tc.args.f, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			got.SetAccessInfoResolver(nil)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAsset_Create(t *testing.T) {
	mocktime := time.Now()
	ws := workspace.New().NewID().MustBuild()
	ws2 := workspace.New().NewID().MustBuild()

	pid1 := id.NewProjectID()
	p1 := project.New().ID(pid1).Workspace(ws.ID()).UpdatedAt(mocktime).MustBuild()

	u := user.New().NewID().Name("aaa").Email("aaa@bbb.com").Workspace(ws.ID()).MustBuild()
	acop := &accountusecase.Operator{
		User:               new(u.ID()),
		WritableWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
	}
	op := &usecase.Operator{
		AcOperator: acop,
	}

	zipMime := "application/zip"
	if runtime.GOOS == "windows" {
		zipMime = "application/x-zip-compressed"
	}

	buf := bytes.NewBufferString("Hello")
	buf2 := bytes.NewBufferString("Hello")
	buf3 := bytes.NewBufferString("Hello")
	buf4 := bytes.NewBufferString("Hello")
	buf5 := bytes.NewBufferString("Hello")
	af := asset.NewFile().Name("aaa.txt").Size(uint64(buf.Len())).Path("aaa.txt").ContentType("text/plain; charset=utf-8").Build()
	af2 := asset.NewFile().Name("aaa.txt").Size(uint64(buf2.Len())).Path("aaa.txt").ContentType("text/plain; charset=utf-8").Build()
	af3 := asset.NewFile().Name("aaa.zip").Size(uint64(buf3.Len())).Path("aaa.zip").ContentType(zipMime).Build()
	af4 := asset.NewFile().Name("aaa.zip").Size(uint64(buf4.Len())).Path("aaa.zip").ContentType(zipMime).Build()
	af5 := asset.NewFile().Name("AAA.ZIP").Size(uint64(buf5.Len())).Path("AAA.ZIP").ContentType(zipMime).Build()

	type args struct {
		cpp      interfaces.CreateAssetParam
		operator *usecase.Operator
	}
	tests := []struct {
		name     string
		seeds    asset.List
		args     args
		want     *asset.Asset
		wantFile *asset.File
		wantErr  error
	}{
		{
			name:  "Create",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: p1.ID(),
					File: &file.File{
						Name:    "aaa.txt",
						Content: io.NopCloser(buf),
						Size:    int64(buf.Len()),
					},
				},
				operator: op,
			},
			want: asset.New().
				NewID().
				Project(p1.ID()).
				CreatedByUser(u.ID()).
				FileName("aaa.txt").
				Size(uint64(buf.Len())).
				Type(asset.PreviewTypeUnknown.Ref()).
				Thread(id.NewThreadID().Ref()).
				NewUUID().
				ArchiveExtractionStatus(lo.ToPtr(asset.ArchiveExtractionStatusDone)).
				MustBuild(),
			wantFile: af,
			wantErr:  nil,
		},
		{
			name:  "Create skip decompress",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: p1.ID(),
					File: &file.File{
						Name:    "aaa.txt",
						Content: io.NopCloser(buf2),
						Size:    int64(buf2.Len()),
					},
					SkipDecompression: true,
				},
				operator: op,
			},
			want: asset.New().
				NewID().
				Project(p1.ID()).
				CreatedByUser(u.ID()).
				FileName("aaa.txt").
				Size(uint64(buf2.Len())).
				Type(asset.PreviewTypeUnknown.Ref()).
				Thread(id.NewThreadID().Ref()).
				NewUUID().
				ArchiveExtractionStatus(lo.ToPtr(asset.ArchiveExtractionStatusDone)).
				MustBuild(),
			wantFile: af2,
			wantErr:  nil,
		},
		{
			name:  "CreateZip",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: p1.ID(),
					File: &file.File{
						Name:    "aaa.zip",
						Content: io.NopCloser(buf3),
						Size:    int64(buf3.Len()),
					},
				},
				operator: op,
			},
			want: asset.New().
				NewID().
				Project(p1.ID()).
				CreatedByUser(u.ID()).
				FileName("aaa.zip").
				Size(uint64(buf3.Len())).
				Type(asset.PreviewTypeUnknown.Ref()).
				Thread(id.NewThreadID().Ref()).
				NewUUID().
				ArchiveExtractionStatus(lo.ToPtr(asset.ArchiveExtractionStatusInProgress)).
				MustBuild(),
			wantFile: af3,
			wantErr:  nil,
		},
		{
			name:  "CreateZip skip decompress",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: p1.ID(),
					File: &file.File{
						Name:    "aaa.zip",
						Content: io.NopCloser(buf4),
						Size:    int64(buf4.Len()),
					},
					SkipDecompression: true,
				},
				operator: op,
			},
			want: asset.New().
				NewID().
				Project(p1.ID()).
				CreatedByUser(u.ID()).
				FileName("aaa.zip").
				Size(uint64(buf4.Len())).
				Type(asset.PreviewTypeUnknown.Ref()).
				Thread(id.NewThreadID().Ref()).
				NewUUID().
				ArchiveExtractionStatus(lo.ToPtr(asset.ArchiveExtractionStatusSkipped)).
				MustBuild(),
			wantFile: af4,
			wantErr:  nil,
		},
		{
			name:  "CreateZipUpper",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: p1.ID(),
					File: &file.File{
						Name:    "AAA.ZIP",
						Content: io.NopCloser(buf5),
						Size:    int64(buf5.Len()),
					},
				},
				operator: op,
			},
			want: asset.New().
				NewID().
				Project(p1.ID()).
				CreatedByUser(u.ID()).
				FileName("AAA.ZIP").
				Size(uint64(buf5.Len())).
				Type(asset.PreviewTypeUnknown.Ref()).
				Thread(id.NewThreadID().Ref()).
				NewUUID().
				ArchiveExtractionStatus(lo.ToPtr(asset.ArchiveExtractionStatusInProgress)).
				MustBuild(),
			wantFile: af5,
			wantErr:  nil,
		},
		{
			name:  "Create invalid file size",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: p1.ID(),
					File: &file.File{
						Name:    "aaa.txt",
						Content: io.NopCloser(buf),
						Size:    10*1024*1024*1024 + 1,
					},
				},
				operator: op,
			},
			want:     nil,
			wantFile: nil,
			wantErr:  gateway.ErrFileTooLarge,
		},
		{
			name:  "Create invalid file",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: p1.ID(),
					File:      nil,
				},
				operator: op,
			},
			want:     nil,
			wantFile: nil,
			wantErr:  interfaces.ErrFileNotIncluded,
		},
		{
			name:  "Create invalid operator",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: p1.ID(),
					File:      nil,
				},
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{},
				},
			},
			want:     nil,
			wantFile: nil,
			wantErr:  interfaces.ErrInvalidOperator,
		},
		{
			name:  "Create project not found",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: project.NewID(),
					File: &file.File{
						Name:    "aaa.txt",
						Content: io.NopCloser(buf),
						Size:    10*1024*1024*1024 + 1,
					},
				},
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{
						User:               new(u.ID()),
						WritableWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
					},
				},
			},
			want:     nil,
			wantFile: nil,
			wantErr:  rerror.ErrNotFound,
		},
		{
			name:  "Create operator denied",
			seeds: asset.List{},
			args: args{
				cpp: interfaces.CreateAssetParam{
					ProjectID: p1.ID(),
					File: &file.File{
						Name:    "aaa.txt",
						Content: io.NopCloser(buf),
						Size:    10*1024*1024*1024 + 1,
					},
				},
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{
						User:               new(u.ID()),
						WritableWorkspaces: []accountdomain.WorkspaceID{ws2.ID()},
					},
				},
			},
			want:     nil,
			wantFile: nil,
			wantErr:  interfaces.ErrOperationDenied,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			mfs := afero.NewMemMapFs()
			f, _ := fs.NewFile(mfs, "", false)
			runnerGw := NewMockRunner()

			err := db.User.Save(ctx, u)
			assert.NoError(t, err)

			err2 := db.Workspace.Save(ctx, ws)
			assert.Nil(t, err2)

			err3 := db.Project.Save(ctx, p1.Clone())
			assert.Nil(t, err3)

			for _, a := range tc.seeds {
				err := db.Asset.Save(ctx, a.Clone())
				assert.NoError(t, err)
			}

			assetUC := Asset{
				repos: db,
				gateways: &gateway.Container{
					File:       f,
					TaskRunner: runnerGw,
				},
				ignoreEvent: true,
			}

			got, gotFile, err := assetUC.Create(ctx, tc.args.cpp, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)

			if strings.HasPrefix(got.PreviewType().String(), "image/") {
				assert.Equal(t, asset.PreviewTypeImage.Ref(), got.PreviewType())
			} else {
				assert.Equal(t, asset.PreviewTypeUnknown.Ref(), got.PreviewType())
			}

			assert.Equal(t, tc.want.Project(), got.Project())
			assert.Equal(t, tc.want.PreviewType(), got.PreviewType())
			assert.Equal(t, tc.want.ArchiveExtractionStatus(), got.ArchiveExtractionStatus())

			dbGot, err := db.Asset.FindByID(ctx, got.ID())
			assert.NoError(t, err)
			assert.Equal(t, tc.want.Project(), dbGot.Project())
			assert.Equal(t, tc.want.PreviewType(), dbGot.PreviewType())
			assert.Equal(t, tc.want.ArchiveExtractionStatus(), dbGot.ArchiveExtractionStatus())

			assert.Equal(t, tc.wantFile, gotFile)
		})
	}
}

func TestAsset_Update(t *testing.T) {
	g := gateway.Container{
		File: lo.Must(fs.NewFile(afero.NewMemMapFs(), "", false)),
	}
	uid := accountdomain.NewUserID()
	ws := workspace.New().NewID().MustBuild()
	pid1 := id.NewProjectID()
	p := project.New().ID(pid1).Workspace(ws.ID()).MustBuild()

	var pti = asset.PreviewTypeImage
	var ptg = asset.PreviewTypeGeo

	aid1 := id.NewAssetID()
	thid := id.NewThreadID().Ref()
	a1 := asset.New().ID(aid1).Project(pid1).NewUUID().
		CreatedByUser(uid).Size(1000).Thread(thid).MustBuild()
	a1Updated := asset.New().ID(aid1).Project(pid1).UUID(a1.UUID()).
		CreatedByUser(uid).Size(1000).Thread(thid).Type(&pti).UpdatedByUser(&uid).MustBuild()

	pid2 := id.NewProjectID()
	aid2 := id.NewAssetID()
	a2 := asset.New().ID(aid2).Project(pid2).NewUUID().
		CreatedByUser(uid).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild()
	acop := &accountusecase.Operator{
		User:             &uid,
		OwningWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
	}
	op := &usecase.Operator{
		AcOperator:     acop,
		OwningProjects: []id.ProjectID{pid1},
		Integration:    nil,
	}

	type args struct {
		upp      interfaces.UpdateAssetParam
		operator *usecase.Operator
	}
	tests := []struct {
		name    string
		seeds   asset.List
		args    args
		want    *asset.Asset
		wantErr error
	}{
		{
			name:  "invalid operator",
			seeds: asset.List{a1, a2},
			args: args{
				upp: interfaces.UpdateAssetParam{
					AssetID:     aid1,
					PreviewType: &pti,
				},
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{},
				},
			},
			want:    nil,
			wantErr: interfaces.ErrInvalidOperator,
		},
		{
			name:  "operation denied",
			seeds: asset.List{a1, a2},
			args: args{
				upp: interfaces.UpdateAssetParam{
					AssetID:     aid1,
					PreviewType: &pti,
				},
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{
						User:               &uid,
						ReadableWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
					},
				},
			},
			want:    nil,
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			name:  "update",
			seeds: asset.List{a1, a2},
			args: args{
				upp: interfaces.UpdateAssetParam{
					AssetID:     aid1,
					PreviewType: &pti,
				},
				operator: op,
			},
			want:    a1Updated,
			wantErr: nil,
		},
		{
			name:  "update not found",
			seeds: asset.List{a1, a2},
			args: args{
				upp: interfaces.UpdateAssetParam{
					AssetID:     idx.ID[id.Asset]{},
					PreviewType: &ptg,
				},
				operator: op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// t.Parallel()

			ctx := context.Background()
			db := memory.New()

			err := db.Project.Save(ctx, p)
			assert.NoError(t, err)
			for _, p := range tc.seeds {
				err := db.Asset.Save(ctx, p.Clone())
				assert.NoError(t, err)
			}
			assetUC := NewAsset(db, &g)

			got, err := assetUC.Update(ctx, tc.args.upp, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			// assert always fails on comparing functions
			got.SetAccessInfoResolver(nil)
			// Update() stamps updatedAt dynamically; check fields individually
			assert.Equal(t, tc.want.ID(), got.ID())
			assert.Equal(t, tc.want.Project(), got.Project())
			assert.Equal(t, tc.want.UUID(), got.UUID())
			assert.Equal(t, tc.want.Size(), got.Size())
			assert.Equal(t, tc.want.Thread(), got.Thread())
			assert.Equal(t, tc.want.PreviewType(), got.PreviewType())
			assert.Equal(t, tc.want.UpdatedByUser(), got.UpdatedByUser())
			assert.NotZero(t, got.UpdatedAt())
		})
	}
}

func TestAsset_UpdateFiles(t *testing.T) {
	uid := accountdomain.NewUserID()
	assetID1, uuid1 := asset.NewID(), "5130c89f-8f67-4766-b127-49ee6796d464"
	assetID2, uuid2 := asset.NewID(), uuid.New().String()
	ws := workspace.New().NewID().MustBuild()
	proj := project.New().NewID().Workspace(ws.ID()).MustBuild()

	thid := id.NewThreadID().Ref()
	sp := lo.ToPtr(asset.ArchiveExtractionStatusPending)
	a1 := asset.New().
		ID(assetID1).
		Project(proj.ID()).
		CreatedByUser(uid).
		Size(1000).
		UUID(uuid1).
		Thread(thid).
		ArchiveExtractionStatus(sp).
		MustBuild()
	a1f := asset.NewFile().Name("xxx").Path("/xxx.zip").GuessContentType().Build()
	a2 := asset.New().
		ID(assetID2).
		Project(proj.ID()).
		CreatedByUser(uid).
		Size(1000).
		UUID(uuid2).
		Thread(id.NewThreadID().Ref()).
		ArchiveExtractionStatus(sp).
		MustBuild()
	a2f := asset.NewFile().Build()
	acop := &accountusecase.Operator{
		User:             &uid,
		OwningWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
	}
	op := &usecase.Operator{
		AcOperator:     acop,
		OwningProjects: []id.ProjectID{proj.ID()},
	}

	tests := []struct {
		name            string
		operator        *usecase.Operator
		seedAssets      asset.List
		seedFiles       map[asset.ID]*asset.File
		seedProjects    []*project.Project
		prepareFileFunc func() afero.Fs
		assetID         id.AssetID
		status          *asset.ArchiveExtractionStatus
		want            *asset.Asset
		wantFile        *asset.File
		wantErr         error
	}{
		{
			name: "invalid operator",
			operator: &usecase.Operator{
				AcOperator: &accountusecase.Operator{},
			},
			prepareFileFunc: func() afero.Fs {
				return mockFs()
			},
			assetID: assetID1,
			want:    nil,
			wantErr: interfaces.ErrInvalidOperator,
		},
		{
			name:     "not found",
			operator: op,
			prepareFileFunc: func() afero.Fs {
				return mockFs()
			},
			assetID: assetID1,
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name: "operation denied",
			operator: &usecase.Operator{
				AcOperator: &accountusecase.Operator{
					User:               &uid,
					ReadableWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
				},
			},
			seedAssets: asset.List{a1.Clone(), a2.Clone()},
			seedFiles: map[asset.ID]*asset.File{
				a1.ID(): a1f,
				a2.ID(): a2f,
			},
			seedProjects: []*project.Project{proj},
			prepareFileFunc: func() afero.Fs {
				return mockFs()
			},
			assetID: assetID1,
			status:  sp,
			want:    nil,
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			name:     "update asset not found",
			operator: op,
			prepareFileFunc: func() afero.Fs {
				return mockFs()
			},
			assetID: assetID1,
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name:       "update file not found",
			operator:   op,
			seedAssets: asset.List{a1.Clone(), a2.Clone()},
			seedFiles: map[asset.ID]*asset.File{
				a1.ID(): a1f,
				a2.ID(): a2f,
			},
			prepareFileFunc: func() afero.Fs {
				return afero.NewMemMapFs()
			},
			assetID: assetID1,
			status:  lo.ToPtr(asset.ArchiveExtractionStatusFailed),
			want:    nil,
			wantErr: gateway.ErrFileNotFound,
		},
		{
			name:       "update",
			operator:   op,
			seedAssets: asset.List{a1.Clone(), a2.Clone()},
			seedFiles: map[asset.ID]*asset.File{
				a1.ID(): a1f,
				a2.ID(): a2f,
			},
			seedProjects: []*project.Project{proj},
			prepareFileFunc: func() afero.Fs {
				return mockFs()
			},
			assetID: assetID1,
			status:  sp,
			want: asset.New().
				ID(assetID1).
				Project(proj.ID()).
				CreatedByUser(uid).
				Size(1000).
				UUID(uuid1).
				Thread(thid).
				ArchiveExtractionStatus(sp).
				MustBuild(),
			wantFile: asset.NewFile().Name("xxx").Path(path.Join("xxx.zip")).GuessContentType().Children([]*asset.File{
				asset.NewFile().Name("xxx").Path(path.Join("xxx")).Dir().Children([]*asset.File{
					asset.NewFile().Name("yyy").Path(path.Join("xxx", "yyy")).Dir().Children([]*asset.File{
						asset.NewFile().Name("hello.txt").Path(path.Join("xxx", "yyy", "hello.txt")).GuessContentType().Build(),
					}).Build(),
					asset.NewFile().Name("zzz.txt").Path(path.Join("xxx", "zzz.txt")).GuessContentType().Build(),
				}).Build(),
			}).Build(),
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// t.Parallel()

			ctx := context.Background()
			db := memory.New()

			fileGw := lo.Must(fs.NewFile(tc.prepareFileFunc(), "", false))

			err := db.Project.Save(ctx, proj)
			assert.NoError(t, err)
			for _, p := range tc.seedAssets {
				err := db.Asset.Save(ctx, p.Clone())
				assert.Nil(t, err)
			}
			for id, f := range tc.seedFiles {
				err := db.AssetFile.Save(ctx, id, f.Clone())
				assert.Nil(t, err)
			}
			for _, p := range tc.seedProjects {
				err := db.Project.Save(ctx, p.Clone())
				assert.Nil(t, err)
			}

			assetUC := Asset{
				repos: db,
				gateways: &gateway.Container{
					File: fileGw,
				},
				ignoreEvent: true,
			}
			got, err := assetUC.UpdateFiles(ctx, tc.assetID, tc.status, tc.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			// assert always fails on comparing functions
			got.SetAccessInfoResolver(nil)
			assert.Equal(t, tc.want, got)

			if tc.wantErr != nil {
				gotf, err := db.AssetFile.FindByID(ctx, tc.assetID)
				assert.NoError(t, err)
				assert.Equal(t, tc.wantFile, gotf)
			}
		})
	}
}

func TestAsset_Delete(t *testing.T) {
	t.Parallel()

	uid := accountdomain.NewUserID()

	ws := workspace.New().NewID().MustBuild()
	proj1 := project.New().NewID().Workspace(ws.ID()).MustBuild()
	th1 := thread.New().NewID().Workspace(ws.ID()).MustBuild()
	aid1 := id.NewAssetID()
	a1 := asset.New().ID(aid1).Project(proj1.ID()).NewUUID().
		CreatedByUser(uid).Size(1000).Thread(th1.ID().Ref()).MustBuild()

	proj2 := project.New().NewID().MustBuild()
	th2 := thread.New().NewID().Workspace(ws.ID()).MustBuild()
	aid2 := id.NewAssetID()
	a2 := asset.New().ID(aid2).Project(proj2.ID()).NewUUID().
		CreatedByUser(uid).Size(1000).Thread(th2.ID().Ref()).MustBuild()

	acop := &accountusecase.Operator{
		User:             &uid,
		OwningWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
	}
	op := &usecase.Operator{
		AcOperator:     acop,
		OwningProjects: []id.ProjectID{proj1.ID()},
	}
	type args struct {
		id       id.AssetID
		operator *usecase.Operator
	}
	tests := []struct {
		name               string
		seedsAsset         asset.List
		seedsProject       []*project.Project
		seedsThread        thread.List
		args               args
		wantErr            error
		wantThreadsRemoved id.ThreadIDList
		wantThreadsKept    id.ThreadIDList
	}{
		{
			name:               "delete",
			seedsAsset:         asset.List{a1, a2},
			seedsProject:       []*project.Project{proj1, proj2},
			seedsThread:        thread.List{th1, th2},
			args:               args{id: aid1, operator: op},
			wantThreadsRemoved: id.ThreadIDList{th1.ID()},
			wantThreadsKept:    id.ThreadIDList{th2.ID()},
		},
		{
			name:            "delete when the asset's thread does not exist",
			seedsAsset:      asset.List{a1, a2},
			seedsProject:    []*project.Project{proj1, proj2},
			seedsThread:     thread.List{th2},
			args:            args{id: aid1, operator: op},
			wantThreadsKept: id.ThreadIDList{th2.ID()},
		},
		{
			name:        "invalid operator",
			seedsAsset:  asset.List{a1, a2},
			seedsThread: thread.List{th1, th2},
			args: args{
				id: id.NewAssetID(),
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{},
				},
			},
			wantErr:         interfaces.ErrInvalidOperator,
			wantThreadsKept: id.ThreadIDList{th1.ID(), th2.ID()},
		},
		{
			name:         "operation denied",
			seedsAsset:   asset.List{a1, a2},
			seedsProject: []*project.Project{proj1, proj2},
			seedsThread:  thread.List{th1, th2},
			args: args{
				id: aid1,
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{
						User:               &uid,
						ReadableWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
					},
				},
			},
			wantErr:         interfaces.ErrOperationDenied,
			wantThreadsKept: id.ThreadIDList{th1.ID(), th2.ID()},
		},
		{
			name:            "delete not found",
			seedsAsset:      asset.List{a1, a2},
			seedsThread:     thread.List{th1, th2},
			args:            args{id: id.NewAssetID(), operator: op},
			wantErr:         rerror.ErrNotFound,
			wantThreadsKept: id.ThreadIDList{th1.ID(), th2.ID()},
		},
		{
			name:       "delete od",
			seedsAsset: asset.List{},
			args:       args{id: aid2, operator: op},
			wantErr:    rerror.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()

			for _, p := range tc.seedsAsset {
				err := db.Asset.Save(ctx, p.Clone())
				assert.NoError(t, err)
			}
			for _, p := range tc.seedsProject {
				err := db.Project.Save(ctx, p.Clone())
				assert.NoError(t, err)
			}
			assert.NoError(t, db.Thread.SaveAll(ctx, tc.seedsThread.Clone()))

			assetUC := Asset{
				repos:       db,
				gateways:    &gateway.Container{},
				ignoreEvent: true,
			}
			id, err := assetUC.Delete(ctx, tc.args.id, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.args.id, id)

				_, err = db.Asset.FindByID(ctx, tc.args.id)
				assert.Equal(t, rerror.ErrNotFound, err)
			}

			for _, thid := range tc.wantThreadsRemoved {
				_, err := db.Thread.FindByID(ctx, thid)
				assert.Equal(t, rerror.ErrNotFound, err)
			}
			for _, thid := range tc.wantThreadsKept {
				_, err := db.Thread.FindByID(ctx, thid)
				assert.NoError(t, err)
			}
		})
	}
}

func TestAsset_BatchDelete(t *testing.T) {
	t.Parallel()

	uid := accountdomain.NewUserID()
	ws := workspace.New().NewID().MustBuild()
	proj := project.New().NewID().Workspace(ws.ID()).MustBuild()

	th1 := thread.New().NewID().Workspace(ws.ID()).MustBuild()
	th2 := thread.New().NewID().Workspace(ws.ID()).MustBuild()
	th3 := thread.New().NewID().Workspace(ws.ID()).MustBuild()
	a1 := asset.New().NewID().Project(proj.ID()).NewUUID().
		CreatedByUser(uid).Size(1000).Thread(th1.ID().Ref()).MustBuild()
	a2 := asset.New().NewID().Project(proj.ID()).NewUUID().
		CreatedByUser(uid).Size(1000).Thread(th2.ID().Ref()).MustBuild()
	a3 := asset.New().NewID().Project(proj.ID()).NewUUID().
		CreatedByUser(uid).Size(1000).Thread(th3.ID().Ref()).MustBuild()
	// an asset whose thread is not set
	a4 := asset.New().NewID().Project(proj.ID()).NewUUID().
		CreatedByUser(uid).Size(1000).MustBuild()

	otherUID := accountdomain.NewUserID()
	th5 := thread.New().NewID().Workspace(ws.ID()).MustBuild()
	// an asset created by another user
	a5 := asset.New().NewID().Project(proj.ID()).NewUUID().
		CreatedByUser(otherUID).Size(1000).Thread(th5.ID().Ref()).MustBuild()

	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:             &uid,
			OwningWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
		},
		OwningProjects: []id.ProjectID{proj.ID()},
	}
	readerOp := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               &uid,
			ReadableWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
		},
		ReadableProjects: []id.ProjectID{proj.ID()},
	}
	writerOp := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               &uid,
			WritableWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
		},
		WritableProjects: []id.ProjectID{proj.ID()},
	}
	maintainerOp := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:                   &uid,
			MaintainableWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
		},
		MaintainableProjects: []id.ProjectID{proj.ID()},
	}

	tests := []struct {
		name               string
		seedsAsset         asset.List
		seedsThread        thread.List
		ids                id.AssetIDList
		operator           *usecase.Operator
		wantErr            error
		wantAssetsRemoved  id.AssetIDList
		wantAssetsKept     id.AssetIDList
		wantThreadsRemoved id.ThreadIDList
		wantThreadsKept    id.ThreadIDList
	}{
		{
			name:               "delete assets and their threads",
			seedsAsset:         asset.List{a1, a2, a3, a4},
			seedsThread:        thread.List{th1, th2, th3},
			ids:                id.AssetIDList{a1.ID(), a2.ID(), a4.ID()},
			operator:           op,
			wantAssetsRemoved:  id.AssetIDList{a1.ID(), a2.ID(), a4.ID()},
			wantAssetsKept:     id.AssetIDList{a3.ID()},
			wantThreadsRemoved: id.ThreadIDList{th1.ID(), th2.ID()},
			wantThreadsKept:    id.ThreadIDList{th3.ID()},
		},
		{
			name:               "delete when an asset's thread does not exist",
			seedsAsset:         asset.List{a1, a2, a3},
			seedsThread:        thread.List{th2, th3},
			ids:                id.AssetIDList{a1.ID(), a2.ID()},
			operator:           op,
			wantAssetsRemoved:  id.AssetIDList{a1.ID(), a2.ID()},
			wantAssetsKept:     id.AssetIDList{a3.ID()},
			wantThreadsRemoved: id.ThreadIDList{th2.ID()},
			wantThreadsKept:    id.ThreadIDList{th3.ID()},
		},
		{
			name:               "writer deletes own assets",
			seedsAsset:         asset.List{a1, a2},
			seedsThread:        thread.List{th1, th2},
			ids:                id.AssetIDList{a1.ID()},
			operator:           writerOp,
			wantAssetsRemoved:  id.AssetIDList{a1.ID()},
			wantAssetsKept:     id.AssetIDList{a2.ID()},
			wantThreadsRemoved: id.ThreadIDList{th1.ID()},
			wantThreadsKept:    id.ThreadIDList{th2.ID()},
		},
		{
			name:               "maintainer deletes another user's assets",
			seedsAsset:         asset.List{a1, a5},
			seedsThread:        thread.List{th1, th5},
			ids:                id.AssetIDList{a5.ID()},
			operator:           maintainerOp,
			wantAssetsRemoved:  id.AssetIDList{a5.ID()},
			wantAssetsKept:     id.AssetIDList{a1.ID()},
			wantThreadsRemoved: id.ThreadIDList{th5.ID()},
			wantThreadsKept:    id.ThreadIDList{th1.ID()},
		},
		{
			name:            "reader cannot delete",
			seedsAsset:      asset.List{a1, a2},
			seedsThread:     thread.List{th1, th2},
			ids:             id.AssetIDList{a1.ID(), a2.ID()},
			operator:        readerOp,
			wantErr:         interfaces.ErrOperationDenied,
			wantAssetsKept:  id.AssetIDList{a1.ID(), a2.ID()},
			wantThreadsKept: id.ThreadIDList{th1.ID(), th2.ID()},
		},
		{
			name:            "writer cannot delete another user's assets",
			seedsAsset:      asset.List{a1, a5},
			seedsThread:     thread.List{th1, th5},
			ids:             id.AssetIDList{a1.ID(), a5.ID()},
			operator:        writerOp,
			wantErr:         interfaces.ErrOperationDenied,
			wantAssetsKept:  id.AssetIDList{a1.ID(), a5.ID()},
			wantThreadsKept: id.ThreadIDList{th1.ID(), th5.ID()},
		},
		{
			name:        "invalid operator",
			seedsAsset:  asset.List{a1, a2},
			seedsThread: thread.List{th1, th2},
			ids:         id.AssetIDList{a1.ID(), a2.ID()},
			operator: &usecase.Operator{
				AcOperator: &accountusecase.Operator{},
			},
			wantErr:         interfaces.ErrInvalidOperator,
			wantAssetsKept:  id.AssetIDList{a1.ID(), a2.ID()},
			wantThreadsKept: id.ThreadIDList{th1.ID(), th2.ID()},
		},
		{
			name:            "empty ids",
			seedsAsset:      asset.List{a1},
			seedsThread:     thread.List{th1},
			ids:             id.AssetIDList{},
			operator:        op,
			wantErr:         interfaces.ErrEmptyIDsList,
			wantAssetsKept:  id.AssetIDList{a1.ID()},
			wantThreadsKept: id.ThreadIDList{th1.ID()},
		},
		{
			name:            "partial not found",
			seedsAsset:      asset.List{a1},
			seedsThread:     thread.List{th1},
			ids:             id.AssetIDList{a1.ID(), id.NewAssetID()},
			operator:        op,
			wantErr:         interfaces.ErrPartialNotFound,
			wantAssetsKept:  id.AssetIDList{a1.ID()},
			wantThreadsKept: id.ThreadIDList{th1.ID()},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()

			assert.NoError(t, db.Project.Save(ctx, proj.Clone()))
			for _, a := range tc.seedsAsset {
				assert.NoError(t, db.Asset.Save(ctx, a.Clone()))
			}
			assert.NoError(t, db.Thread.SaveAll(ctx, tc.seedsThread.Clone()))

			assetUC := Asset{
				repos:       db,
				gateways:    &gateway.Container{},
				ignoreEvent: true,
			}
			got, err := assetUC.BatchDelete(ctx, tc.ids, tc.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, []id.AssetID(tc.ids), got)
			}

			for _, aid := range tc.wantAssetsRemoved {
				_, err := db.Asset.FindByID(ctx, aid)
				assert.Equal(t, rerror.ErrNotFound, err)
			}
			for _, aid := range tc.wantAssetsKept {
				_, err := db.Asset.FindByID(ctx, aid)
				assert.NoError(t, err)
			}
			for _, thid := range tc.wantThreadsRemoved {
				_, err := db.Thread.FindByID(ctx, thid)
				assert.Equal(t, rerror.ErrNotFound, err)
			}
			for _, thid := range tc.wantThreadsKept {
				_, err := db.Thread.FindByID(ctx, thid)
				assert.NoError(t, err)
			}
		})
	}
}

func TestAsset_Delete_RemovesExtractedFiles(t *testing.T) {
	ctx := context.Background()
	uid := accountdomain.NewUserID()
	ws := workspace.New().NewID().MustBuild()
	proj := project.New().NewID().Workspace(ws.ID()).MustBuild()

	// mockFs holds xxx.zip and its extracted files under the same asset folder
	const assetUUID = "5130c89f-8f67-4766-b127-49ee6796d464"
	a := asset.New().NewID().Project(proj.ID()).UUID(assetUUID).FileName("xxx.zip").
		CreatedByUser(uid).Size(1000).Thread(id.NewThreadID().Ref()).MustBuild()

	db := memory.New()
	assert.NoError(t, db.Asset.Save(ctx, a.Clone()))
	assert.NoError(t, db.Project.Save(ctx, proj.Clone()))

	mfs := mockFs()
	assetUC := Asset{
		repos:       db,
		gateways:    &gateway.Container{File: lo.Must(fs.NewFile(mfs, "", false))},
		ignoreEvent: true,
	}
	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:             &uid,
			OwningWorkspaces: []accountdomain.WorkspaceID{ws.ID()},
		},
		OwningProjects: []id.ProjectID{proj.ID()},
	}

	_, err := assetUC.Delete(ctx, a.ID(), op)
	assert.NoError(t, err)

	folder := path.Join("assets", "51", "30c89f-8f67-4766-b127-49ee6796d464")
	for _, p := range []string{
		path.Join(folder, "xxx.zip"),
		path.Join(folder, "xxx", "zzz.txt"),
		path.Join(folder, "xxx", "yyy", "hello.txt"),
	} {
		_, err := mfs.Stat(p)
		assert.ErrorIs(t, err, os.ErrNotExist, p)
	}
}

func mockFs() afero.Fs {
	files := map[string]string{
		path.Join("assets", "51", "30c89f-8f67-4766-b127-49ee6796d464", "xxx.zip"):                 "xxx",
		path.Join("assets", "51", "30c89f-8f67-4766-b127-49ee6796d464", "xxx", "zzz.txt"):          "zzz",
		path.Join("assets", "51", "30c89f-8f67-4766-b127-49ee6796d464", "xxx", "yyy", "hello.txt"): "hello",
		path.Join("plugins", "aaa~1.0.0", "foo.js"):                                                "bar",
		path.Join("published", "s.json"):                                                           "{}",
	}

	fs := afero.NewMemMapFs()
	for name, content := range files {
		f, _ := fs.Create(name)
		_, _ = f.WriteString(content)
		_ = f.Close()
	}
	return fs
}

// mockRunner implements gateway.TaskRunner
type mockRunner struct{}

func NewMockRunner() gateway.TaskRunner {
	return &mockRunner{}
}

func (r *mockRunner) Run(context.Context, task.Payload) error {
	return nil
}

func (r *mockRunner) Retry(context.Context, string) error {
	return nil
}

func (r *mockRunner) HealthCheck(context.Context) error {
	return nil
}

func Test_detectPreviewType(t *testing.T) {
	tests := []struct {
		name  string
		files []gateway.FileEntry
		want  *asset.PreviewType
	}{
		{
			name: "MVT",
			files: []gateway.FileEntry{
				{
					Name: "test/0/123.mvt",
					Size: 123,
				},
			},
			want: lo.ToPtr(asset.PreviewTypeGeoMvt),
		},
		{
			name: "3d tiles",
			files: []gateway.FileEntry{
				{
					Name: "test/tileset.json",
					Size: 123,
				},
			},
			want: lo.ToPtr(asset.PreviewTypeGeo3dTiles),
		},
		{
			name: "Unknown",
			files: []gateway.FileEntry{
				{
					Name: "test.jpg",
					Size: 123,
				},
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, detectPreviewType(tt.files))
		})
	}
}

func TestAsset_Export_PropsOrder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	g := gateway.Container{
		File: lo.Must(fs.NewFile(afero.NewMemMapFs(), "", false)),
	}
	db := memory.New()
	pid := id.NewProjectID()
	for range 3 {
		a := asset.New().NewID().Project(pid).CreatedByUser(accountdomain.NewUserID()).
			Size(1).Thread(id.NewThreadID().Ref()).NewUUID().MustBuild()
		require.NoError(t, db.Asset.Save(ctx, a))
	}
	assetUC := NewAsset(db, &g)

	params := interfaces.ExportAssetsParams{
		ProjectID: pid,
		Filter: interfaces.AssetFilter{
			Pagination: usecasex.OffsetPagination{Offset: 0, Limit: 2}.Wrap(),
		},
	}

	var first string
	for i := range 50 {
		var buf bytes.Buffer
		require.NoError(t, assetUC.Export(ctx, params, &buf, &usecase.Operator{}))
		trailer := buf.String()[strings.LastIndex(buf.String(), "]"):]
		if i == 0 {
			first = trailer
			assert.Equal(t, `],"totalCount":3,"hasMore":true,"page":1,"offset":0,"limit":2}`, first)
			continue
		}
		assert.Equal(t, first, trailer, "the trailer must not depend on map iteration order")
	}
}
