package interactor

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestApplyDefaultValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupFields   func() (item.Fields, *schema.Schema, id.FieldID, id.FieldID, id.FieldID)
		expectedLen   int
		checkDefaults func(t *testing.T, result item.Fields, fId1, fId2, fId3 id.FieldID)
	}{
		{
			name: "no fields, no defaults",
			setupFields: func() (item.Fields, *schema.Schema, id.FieldID, id.FieldID, id.FieldID) {
				fId1 := id.NewFieldID()
				s := schema.New().NewID().Workspace(accountdomain.NewWorkspaceID()).Project(id.NewProjectID()).Fields([]*schema.Field{
					schema.NewField(schema.NewText(nil).TypeProperty()).ID(fId1).Key(id.NewKey("field1")).MustBuild(),
				}).MustBuild()
				return item.Fields{}, s, fId1, id.FieldID{}, id.FieldID{}
			},
			expectedLen: 0,
		},
		{
			name: "field with default value added",
			setupFields: func() (item.Fields, *schema.Schema, id.FieldID, id.FieldID, id.FieldID) {
				fId1 := id.NewFieldID()
				s := schema.New().NewID().Workspace(accountdomain.NewWorkspaceID()).Project(id.NewProjectID()).Fields([]*schema.Field{
					schema.NewField(schema.NewText(nil).TypeProperty()).ID(fId1).Key(id.NewKey("field1")).DefaultValue(value.TypeText.Value("default").AsMultiple()).MustBuild(),
				}).MustBuild()
				return item.Fields{}, s, fId1, id.FieldID{}, id.FieldID{}
			},
			expectedLen: 1,
			checkDefaults: func(t *testing.T, result item.Fields, fId1, _, _ id.FieldID) {
				f := result.Field(fId1)
				assert.NotNil(t, f)
				v, ok := f.Value().First().ValueString()
				assert.True(t, ok)
				assert.Equal(t, "default", v)
			},
		},
		{
			name: "existing field not overwritten - returns empty",
			setupFields: func() (item.Fields, *schema.Schema, id.FieldID, id.FieldID, id.FieldID) {
				fId1 := id.NewFieldID()
				s := schema.New().NewID().Workspace(accountdomain.NewWorkspaceID()).Project(id.NewProjectID()).Fields([]*schema.Field{
					schema.NewField(schema.NewText(nil).TypeProperty()).ID(fId1).Key(id.NewKey("field1")).DefaultValue(value.TypeText.Value("default").AsMultiple()).MustBuild(),
				}).MustBuild()
				fields := item.Fields{
					item.NewField(fId1, value.TypeText.Value("imported").AsMultiple(), nil),
				}
				return fields, s, fId1, id.FieldID{}, id.FieldID{}
			},
			expectedLen: 0, // No new fields because fId1 already exists
		},
		{
			name: "multiple fields, only missing defaults returned",
			setupFields: func() (item.Fields, *schema.Schema, id.FieldID, id.FieldID, id.FieldID) {
				fId1 := id.NewFieldID()
				fId2 := id.NewFieldID()
				fId3 := id.NewFieldID()
				s := schema.New().NewID().Workspace(accountdomain.NewWorkspaceID()).Project(id.NewProjectID()).Fields([]*schema.Field{
					schema.NewField(schema.NewText(nil).TypeProperty()).ID(fId1).Key(id.NewKey("field1")).DefaultValue(value.TypeText.Value("default1").AsMultiple()).MustBuild(),
					schema.NewField(schema.NewText(nil).TypeProperty()).ID(fId2).Key(id.NewKey("field2")).DefaultValue(value.TypeText.Value("default2").AsMultiple()).MustBuild(),
					schema.NewField(schema.NewText(nil).TypeProperty()).ID(fId3).Key(id.NewKey("field3")).MustBuild(),
				}).MustBuild()
				fields := item.Fields{
					item.NewField(fId1, value.TypeText.Value("imported").AsMultiple(), nil),
				}
				return fields, s, fId1, fId2, fId3
			},
			expectedLen: 1, // Only fId2 (missing with default), fId1 exists, fId3 has no default
			checkDefaults: func(t *testing.T, result item.Fields, _, fId2, fId3 id.FieldID) {
				// fId2 should have default value (it was missing)
				f2 := result.Field(fId2)
				assert.NotNil(t, f2)
				v2, ok := f2.Value().First().ValueString()
				assert.True(t, ok)
				assert.Equal(t, "default2", v2)

				// fId3 should not exist (no default value)
				f3 := result.Field(fId3)
				assert.Nil(t, f3)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			importedFields, s, fId1, fId2, fId3 := tt.setupFields()
			sp := schema.NewPackage(s, nil, nil, nil)
			// a new imported item gets the default values of the fields missing in the record
			it := item.New().NewID().Schema(s.ID()).Project(s.Project()).Model(id.NewModelID()).
				User(accountdomain.NewUserID()).ForSchemaPackage(sp).AttachDefault().MustBuild()
			inputs := lo.Map(importedFields, func(f *item.Field, _ int) item.FieldInput {
				return item.FieldInput{Field: f.FieldID().Ref(), Value: f.Value().First().Value()}
			})
			_, errs, err := it.ApplyInput(inputs, sp)
			assert.NoError(t, err)
			assert.Empty(t, errs)

			result := lo.Filter(it.Fields(), func(f *item.Field, _ int) bool {
				return importedFields.Field(f.FieldID()) == nil
			})
			assert.Equal(t, tt.expectedLen, len(result))
			if tt.checkDefaults != nil {
				tt.checkDefaults(t, result, fId1, fId2, fId3)
			}
			for _, f := range importedFields {
				assert.Equal(t, f.Value(), it.Field(f.FieldID()).Value())
			}
		})
	}
}

func TestItemsParamsFrom_GeoFieldResolution(t *testing.T) {
	t.Parallel()

	geoType := func() *schema.TypeProperty {
		return schema.NewGeometryObject(schema.GeometryObjectSupportedTypeList{schema.GeometryObjectSupportedTypePoint}).TypeProperty()
	}

	// buildPackage returns a package with:
	//   - top-level: "name" (text), "location" (geometry, only when withTopLevelGeo),
	//     "grp" (group) and "dup" (text)
	//   - group schema: "nested_geo" (geometry) and "dup" (geometry)
	//   - meta schema: "meta_geo" (geometry)
	buildPackage := func(withTopLevelGeo bool) (*schema.Package, *schema.Field) {
		ws, pid := accountdomain.NewWorkspaceID(), id.NewProjectID()
		gid := id.NewGroupID()

		groupSchema := schema.New().NewID().Workspace(ws).Project(pid).Fields([]*schema.Field{
			schema.NewField(geoType()).NewID().Key(id.NewKey("nested_geo")).MustBuild(),
			schema.NewField(geoType()).NewID().Key(id.NewKey("dup")).MustBuild(),
		}).MustBuild()
		metaSchema := schema.New().NewID().Workspace(ws).Project(pid).Fields([]*schema.Field{
			schema.NewField(geoType()).NewID().Key(id.NewKey("meta_geo")).MustBuild(),
		}).MustBuild()

		var topGeo *schema.Field
		fields := []*schema.Field{
			schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("name")).MustBuild(),
			schema.NewField(schema.NewGroup(gid).TypeProperty()).NewID().Key(id.NewKey("grp")).MustBuild(),
			schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("dup")).MustBuild(),
		}
		if withTopLevelGeo {
			topGeo = schema.NewField(geoType()).NewID().Key(id.NewKey("location")).MustBuild()
			fields = append(fields, topGeo)
		}
		s := schema.New().NewID().Workspace(ws).Project(pid).Fields(fields).MustBuild()

		return schema.NewPackage(s, metaSchema, map[id.GroupID]*schema.Schema{gid: groupSchema}, nil), topGeo
	}

	chunk := func() []map[string]any {
		return []map[string]any{{
			"type":       "Feature",
			"geometry":   map[string]any{"type": "Point", "coordinates": []any{139.0, 35.0}},
			"properties": map[string]any{"name": "a"},
		}}
	}

	tests := []struct {
		name            string
		withTopLevelGeo bool
		geoField        string
		wantErr         bool
	}{
		{name: "top-level geometry field is resolved", withTopLevelGeo: true, geoField: "location"},
		{name: "group-nested geometry field is rejected", withTopLevelGeo: true, geoField: "nested_geo", wantErr: true},
		{name: "group-nested geometry field is rejected when top-level geometry is absent", geoField: "nested_geo", wantErr: true},
		{name: "meta schema geometry field is rejected", withTopLevelGeo: true, geoField: "meta_geo", wantErr: true},
		{name: "key colliding with a nested geometry field resolves to the top-level non-geometry field", withTopLevelGeo: true, geoField: "dup", wantErr: true},
		{name: "unknown key is rejected", withTopLevelGeo: true, geoField: "missing", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sp, topGeo := buildPackage(tt.withTopLevelGeo)
			params, err := itemsParamsFrom(chunk(), true, lo.ToPtr(tt.geoField), *sp)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, params)
				return
			}
			assert.NoError(t, err)
			if assert.Len(t, params, 1) {
				geoInputs := lo.Filter(params[0].Fields, func(in item.FieldInput, _ int) bool {
					return in.Field != nil
				})
				if assert.Len(t, geoInputs, 1) {
					assert.Equal(t, topGeo.ID(), *geoInputs[0].Field)
					assert.Equal(t, topGeo.Key().String(), geoInputs[0].Key.String())
					assert.Nil(t, geoInputs[0].Group)
				}
			}
		})
	}
}
