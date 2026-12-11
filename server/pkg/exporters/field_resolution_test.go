package exporters

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/iancoleman/orderedmap"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The tests in this file guard every exporter against the bug class from the GeoJSON
// postmortem (PR #1930): structural decisions must come from the schema (or an explicitly
// selected field), never from iterating item fields. In particular, an empty top-level value
// must not be filled from a same-key / same-type field nested in a group, and the result
// must not depend on the order of the item's fields.

type fieldResolutionFixture struct {
	sp *schema.Package

	topName  *schema.Field // top-level text "name"
	topGeo   *schema.Field // top-level geometry "location"
	topGroup *schema.Field // top-level multiple group "grp"

	nestedName *schema.Field // group text "name" (same key and type as topName)
	nestedGeo  *schema.Field // group geometry "location" (same key and type as topGeo)
}

func newFieldResolutionFixture(t *testing.T) fieldResolutionFixture {
	t.Helper()

	ws, pid, gid := accountdomain.NewWorkspaceID(), id.NewProjectID(), id.NewGroupID()
	geoType := func() *schema.TypeProperty {
		return schema.NewGeometryObject(schema.GeometryObjectSupportedTypeList{schema.GeometryObjectSupportedTypePoint}).TypeProperty()
	}

	f := fieldResolutionFixture{
		topName:    schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("name")).MustBuild(),
		topGeo:     schema.NewField(geoType()).NewID().Key(id.NewKey("location")).MustBuild(),
		topGroup:   schema.NewField(schema.NewGroup(gid).TypeProperty()).NewID().Key(id.NewKey("grp")).Multiple(true).MustBuild(),
		nestedName: schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("name")).MustBuild(),
		nestedGeo:  schema.NewField(geoType()).NewID().Key(id.NewKey("location")).MustBuild(),
	}

	groupSchema := schema.New().NewID().Workspace(ws).Project(pid).
		Fields([]*schema.Field{f.nestedName, f.nestedGeo}).MustBuild()
	mainSchema := schema.New().NewID().Workspace(ws).Project(pid).
		Fields([]*schema.Field{f.topName, f.topGeo, f.topGroup}).MustBuild()

	f.sp = schema.NewPackage(mainSchema, nil, map[id.GroupID]*schema.Schema{gid: groupSchema}, nil)
	return f
}

const (
	nestedPoint = `{"type":"Point","coordinates":[1,1]}`
	topPoint    = `{"type":"Point","coordinates":[139,35]}`
)

// buildItem creates an item with two populated group instances. Top-level name/geometry are
// only set when the corresponding argument is non-empty. When groupFirst is true the nested
// fields come before the top-level ones in the item's field list.
func (f fieldResolutionFixture) buildItem(topName, topGeo string, groupFirst bool) (*item.Item, []id.ItemGroupID) {
	ig1, ig2 := id.NewItemGroupID(), id.NewItemGroupID()

	nested := []*item.Field{
		item.NewField(f.nestedName.ID(), value.TypeText.Value("nested-1").AsMultiple(), ig1.Ref()),
		item.NewField(f.nestedGeo.ID(), value.TypeGeometryObject.Value(nestedPoint).AsMultiple(), ig1.Ref()),
		item.NewField(f.nestedName.ID(), value.TypeText.Value("nested-2").AsMultiple(), ig2.Ref()),
		item.NewField(f.nestedGeo.ID(), value.TypeGeometryObject.Value(nestedPoint).AsMultiple(), ig2.Ref()),
	}
	top := []*item.Field{
		item.NewField(f.topGroup.ID(), value.MultipleFrom(value.TypeGroup, []*value.Value{
			value.TypeGroup.Value(ig1), value.TypeGroup.Value(ig2),
		}), nil),
	}
	if topName != "" {
		top = append(top, item.NewField(f.topName.ID(), value.TypeText.Value(topName).AsMultiple(), nil))
	}
	if topGeo != "" {
		top = append(top, item.NewField(f.topGeo.ID(), value.TypeGeometryObject.Value(topGeo).AsMultiple(), nil))
	}

	fields := slices.Concat(top, nested)
	if groupFirst {
		fields = slices.Concat(nested, top)
	}

	itm := item.New().NewID().
		Schema(f.sp.Schema().ID()).
		Project(id.NewProjectID()).
		Model(id.NewModelID()).
		Thread(id.NewThreadID().Ref()).
		Fields(fields).
		Anonymous(true).
		MustBuild()
	return itm, []id.ItemGroupID{ig1, ig2}
}

type fieldResolutionCase struct {
	name       string
	topName    string
	topGeo     string
	groupFirst bool
}

func fieldResolutionCases() []fieldResolutionCase {
	return []fieldResolutionCase{
		{name: "empty top-level values, top-level fields first"},
		{name: "empty top-level values, nested fields first", groupFirst: true},
		{name: "populated top-level values, top-level fields first", topName: "top", topGeo: topPoint},
		{name: "populated top-level values, nested fields first", topName: "top", topGeo: topPoint, groupFirst: true},
	}
}

func TestCSV_DoesNotFallBackToNestedFields(t *testing.T) {
	t.Parallel()

	for _, tt := range fieldResolutionCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFieldResolutionFixture(t)
			itm, _ := f.buildItem(tt.topName, tt.topGeo, tt.groupFirst)

			// Only supported top-level schema fields become columns: the group (and the
			// geometry) are excluded and nested fields never contribute a column.
			assert.Equal(t, []string{"id", "name"}, BuildCSVHeaders(f.sp))

			row, ok := RowFromItem(itm, f.sp)
			require.True(t, ok)
			assert.Equal(t, []string{itm.ID().String(), tt.topName}, row)
		})
	}
}

func TestMapFromItem_DoesNotFallBackToNestedFields(t *testing.T) {
	t.Parallel()

	for _, tt := range fieldResolutionCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFieldResolutionFixture(t)
			itm, _ := f.buildItem(tt.topName, tt.topGeo, tt.groupFirst)

			m := MapFromItem(itm, f.sp, nil, nil)

			if tt.topName == "" {
				assert.NotContains(t, m, "name")
			} else {
				assert.Equal(t, tt.topName, m["name"])
			}
			if tt.topGeo == "" {
				assert.NotContains(t, m, "location")
			} else {
				assert.Equal(t, map[string]any{"type": "Point", "coordinates": []any{float64(139), float64(35)}}, m["location"])
			}

			// Nested values are still exported, inside the group and in group-value order.
			grp, ok := m["grp"].([]ItemMap)
			require.True(t, ok)
			require.Len(t, grp, 2)
			assert.Equal(t, "nested-1", grp[0]["name"])
			assert.Equal(t, "nested-2", grp[1]["name"])
			assert.Equal(t, map[string]any{"type": "Point", "coordinates": []any{float64(1), float64(1)}}, grp[0]["location"])
		})
	}
}

func TestGeoJSON_DoesNotFallBackToNestedFields(t *testing.T) {
	t.Parallel()

	for _, tt := range fieldResolutionCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFieldResolutionFixture(t)
			itm, _ := f.buildItem(tt.topName, tt.topGeo, tt.groupFirst)

			feature, ok := featureFromItem(itm, f.sp, f.topGeo.ID(), nil)
			if tt.topGeo == "" {
				// Empty top-level geometry: the item is skipped, nested geometry is never used.
				assert.False(t, ok)
				return
			}
			require.True(t, ok)
			require.NotNil(t, feature.Geometry)
			b, err := json.Marshal(feature.Geometry)
			require.NoError(t, err)
			assert.JSONEq(t, topPoint, string(b))

			props := feature.Properties
			require.NotNil(t, props)
			name, hasName := props.Get("name")
			assert.True(t, hasName)
			assert.Equal(t, tt.topName, name)

			grpRaw, ok := props.Get("grp")
			require.True(t, ok)
			grp, ok := grpRaw.([]*orderedmap.OrderedMap)
			require.True(t, ok)
			require.Len(t, grp, 2)
			n1, _ := grp[0].Get("name")
			n2, _ := grp[1].Get("name")
			assert.Equal(t, "nested-1", n1)
			assert.Equal(t, "nested-2", n2)
		})
	}

	t.Run("empty top-level name is not filled from the group", func(t *testing.T) {
		t.Parallel()

		f := newFieldResolutionFixture(t)
		itm, _ := f.buildItem("", topPoint, true)

		feature, ok := featureFromItem(itm, f.sp, f.topGeo.ID(), nil)
		require.True(t, ok)
		_, hasName := feature.Properties.Get("name")
		assert.False(t, hasName)
	})
}
