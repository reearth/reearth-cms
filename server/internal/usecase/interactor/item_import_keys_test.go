package interactor

import (
	"context"
	"strings"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/job"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearthx/usecasex"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// keyImportTestSchemas returns a model schema with a top-level text "name", a geometry
// "location", a text "shared" and a group field "address"; a group schema with "city" and
// "shared"; and a metadata schema with "note".
func keyImportTestSchemas() (*schema.Schema, *schema.Package) {
	ws, pid, gid := id.NewWorkspaceID(), id.NewProjectID(), id.NewGroupID()
	text := func(k string) *schema.Field {
		return schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey(k)).MustBuild()
	}

	s := schema.New().NewID().Workspace(ws).Project(pid).Fields([]*schema.Field{
		text("name"),
		schema.NewField(schema.NewGeometryObject(schema.GeometryObjectSupportedTypeList{schema.GeometryObjectSupportedTypePoint}).TypeProperty()).
			NewID().Key(id.NewKey("location")).MustBuild(),
		text("shared"),
		schema.NewField(schema.NewGroup(gid).TypeProperty()).NewID().Key(id.NewKey("address")).MustBuild(),
	}).MustBuild()
	gs := schema.New().NewID().Workspace(ws).Project(pid).Fields([]*schema.Field{text("city"), text("shared")}).MustBuild()
	ms := schema.New().NewID().Workspace(ws).Project(pid).Fields([]*schema.Field{text("note")}).MustBuild()

	return s, schema.NewPackage(s, ms, map[id.GroupID]*schema.Schema{gid: gs}, nil)
}

func keyImportTestEnv(t *testing.T) (*Item, *repo.Container, schema.Package, model.ID, *usecase.Operator) {
	t.Helper()

	s, sp := keyImportTestSchemas()
	prj := project.New().ID(s.Project()).Workspace(s.Workspace()).MustBuild()
	m := model.New().NewID().Schema(s.ID()).Key(id.RandomKey()).Project(s.Project()).MustBuild()

	ctx := context.Background()
	db := memory.New()
	lo.Must0(db.Project.Save(ctx, prj))
	lo.Must0(db.Schema.Save(ctx, s))
	lo.Must0(db.Model.Save(ctx, m))

	itemUC := NewItem(db, &gateway.Container{})
	itemUC.ignoreEvent = true

	op := &usecase.Operator{
		AcOperator: &usecase.AccountOperator{
			User:               id.NewUserID().Ref(),
			ReadableWorkspaces: []id.WorkspaceID{s.Workspace()},
			WritableWorkspaces: []id.WorkspaceID{s.Workspace()},
		},
		ReadableProjects: []id.ProjectID{s.Project()},
		WritableProjects: []id.ProjectID{s.Project()},
	}
	return itemUC, db, *sp, m.ID(), op
}

func matchedCol(key string) interfaces.ImportColumnResult {
	return interfaces.ImportColumnResult{Header: key, Status: interfaces.ImportColumnStatusMatched, SchemaFieldKey: new(key)}
}

func skippedCol(key string) interfaces.ImportColumnResult {
	return interfaces.ImportColumnResult{
		Header: key,
		Status: interfaces.ImportColumnStatusSkipped,
		Reason: new("no matching schema field for property '" + key + "'"),
	}
}

func TestImportKeyReport(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		records   []map[string]any
		isGeoJSON bool
		want      []interfaces.ImportColumnResult
	}{
		{
			name: "top-level keys match, group-only and metadata-only keys are skipped",
			records: []map[string]any{
				{"name": "a", "city": "Tokyo", "note": "n"},
			},
			want: []interfaces.ImportColumnResult{skippedCol("city"), matchedCol("name"), skippedCol("note")},
		},
		{
			name:    "a key in both the model and a group matches the top-level field",
			records: []map[string]any{{"shared": "x"}},
			want:    []interfaces.ImportColumnResult{matchedCol("shared")},
		},
		{
			name:    "unknown and invalid keys are skipped, id is not reported",
			records: []map[string]any{{"id": "x", "unknown": 1, "": 2}},
			want:    []interfaces.ImportColumnResult{skippedCol(""), skippedCol("unknown")},
		},
		{
			name: "keys are collected across records, once each, sorted",
			records: []map[string]any{
				{"name": "a"},
				{"city": "b", "name": "c"},
				nil,
			},
			want: []interfaces.ImportColumnResult{skippedCol("city"), matchedCol("name")},
		},
		{
			name:      "GeoJSON reads keys from properties only",
			isGeoJSON: true,
			records: []map[string]any{
				{"type": "Feature", "geometry": map[string]any{}, "properties": map[string]any{"name": "a", "city": "b"}},
				{"type": "Feature", "properties": nil},
				{"type": "Feature"},
			},
			want: []interfaces.ImportColumnResult{skippedCol("city"), matchedCol("name")},
		},
		{
			name:    "no records",
			records: nil,
			want:    []interfaces.ImportColumnResult{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s, _ := keyImportTestSchemas()
			r := importKeyReport{}
			for _, rec := range tt.records {
				r.add(rec, tt.isGeoJSON)
			}
			assert.Equal(t, tt.want, r.columns(s))
		})
	}
}

func TestImportKeyReport_Cap(t *testing.T) {
	t.Parallel()

	r := importKeyReport{}
	rec := map[string]any{"name": "a"}
	for i := range maxImportReportKeys + 10 {
		rec["k"+strings.Repeat("x", i)] = i
	}
	r.add(rec, false)
	assert.Len(t, r, maxImportReportKeys)

	// Keys already collected stay; new keys are not recorded once the cap is reached.
	before := len(r)
	r.add(map[string]any{"another_new_key": 1}, false)
	assert.Len(t, r, before)
	assert.NotContains(t, r, "another_new_key")

	s, _ := keyImportTestSchemas()
	assert.Len(t, r.columns(s), maxImportReportKeys)
}

func TestItemsParamsFrom_GeoJSONFeatureWithoutProperties(t *testing.T) {
	t.Parallel()

	point := map[string]any{"type": "Point", "coordinates": []any{139.0, 35.0}}
	tests := []struct {
		name       string
		feature    map[string]any
		wantParams int
	}{
		{name: "properties null", feature: map[string]any{"type": "Feature", "geometry": point, "properties": nil}, wantParams: 1},
		{name: "properties missing", feature: map[string]any{"type": "Feature", "geometry": point}, wantParams: 1},
		{name: "properties not an object", feature: map[string]any{"type": "Feature", "geometry": point, "properties": "x"}, wantParams: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, sp := keyImportTestSchemas()
			params, err := itemsParamsFrom([]map[string]any{tt.feature}, true, new("location"), *sp)
			require.NoError(t, err)
			require.Len(t, params, tt.wantParams)
			if tt.wantParams == 1 {
				require.Len(t, params[0].Fields, 1)
				assert.Equal(t, "location", params[0].Fields[0].Key.String())
			}
		})
	}
}

type keyImportCase struct {
	name        string
	format      interfaces.ImportFormatType
	content     string
	wantTotal   int
	wantColumns []interfaces.ImportColumnResult
}

func keyImportCases() []keyImportCase {
	return []keyImportCase{
		{
			name:        "JSON",
			format:      interfaces.ImportFormatTypeJSON,
			content:     `[{"name":"a","city":"Tokyo","note":"n"},{"name":"b","shared":"s"}]`,
			wantTotal:   2,
			wantColumns: []interfaces.ImportColumnResult{skippedCol("city"), matchedCol("name"), skippedCol("note"), matchedCol("shared")},
		},
		{
			name:   "GeoJSON, including a feature without properties",
			format: interfaces.ImportFormatTypeGeoJSON,
			content: `{"type":"FeatureCollection","features":[` +
				`{"type":"Feature","geometry":{"type":"Point","coordinates":[139,35]},"properties":{"name":"a","city":"Tokyo"}},` +
				`{"type":"Feature","geometry":{"type":"Point","coordinates":[140,36]},"properties":null}]}`,
			wantTotal:   2,
			wantColumns: []interfaces.ImportColumnResult{skippedCol("city"), matchedCol("name")},
		},
	}
}

func TestItem_Import_JSONColumns(t *testing.T) {
	t.Parallel()

	for _, tt := range keyImportCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			itemUC, db, sp, mID, op := keyImportTestEnv(t)

			res, err := itemUC.Import(ctx, interfaces.ImportItemsParam{
				ModelID:  mID,
				SP:       sp,
				Strategy: interfaces.ImportStrategyTypeInsert,
				Format:   tt.format,
				Reader:   strings.NewReader(tt.content),
				GeoField: new("location"),
			}, op)

			require.NoError(t, err)
			assert.Equal(t, tt.wantColumns, res.Columns)
			assert.Equal(t, tt.wantTotal, res.Total)
			assert.Equal(t, tt.wantTotal, res.Inserted)

			// skipped keys are really not saved: every saved field is a top-level model field
			items, _, err := db.Item.FindByModel(ctx, mID, nil, nil, usecasex.CursorPagination{First: lo.ToPtr(int64(100))}.Wrap())
			require.NoError(t, err)
			require.Len(t, items, tt.wantTotal)
			for _, it := range items {
				for _, f := range it.Value().Fields() {
					assert.True(t, sp.Schema().HasField(f.FieldID()))
					assert.Nil(t, f.ItemGroup())
				}
			}
		})
	}
}

func TestItem_ImportAsync_JSONColumns(t *testing.T) {
	t.Parallel()

	for _, tt := range keyImportCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			itemUC, db, sp, mID, op := keyImportTestEnv(t)

			j := job.New().
				NewID().
				Type(job.TypeImport).
				Project(sp.Schema().Project()).
				User(*op.AcOperator.User).
				MustBuild()
			lo.Must0(db.Job.Save(ctx, j))

			itemUC.runImportJob(j.ID(), interfaces.ImportItemsAsyncParam{
				ModelID:  mID,
				SP:       sp,
				Strategy: interfaces.ImportStrategyTypeInsert,
				Format:   tt.format,
				Reader:   strings.NewReader(tt.content),
				GeoField: new("location"),
			}, op)

			completed, err := db.Job.FindByID(ctx, j.ID())
			require.NoError(t, err)
			require.Equal(t, job.StatusCompleted, completed.Status())

			result, err := completed.ImportResult()
			require.NoError(t, err)
			assert.Equal(t, lo.Map(tt.wantColumns, func(c interfaces.ImportColumnResult, _ int) job.ImportColumnResult {
				return job.ImportColumnResult{Header: c.Header, Status: string(c.Status), SchemaFieldKey: c.SchemaFieldKey, Reason: c.Reason}
			}), result.Columns)
			assert.Equal(t, tt.wantTotal, result.Inserted)
		})
	}
}
