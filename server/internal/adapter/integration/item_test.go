package integration

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/integrationapi"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func Test_convertMetaFields(t *testing.T) {
	type args struct {
		fields []integrationapi.Field
		s      *schema.Package
	}
	tag1 := schema.NewTag("xyz", schema.TagColorVolcano)
	tag2 := schema.NewTag("日本語", schema.TagColorOrange)
	tf, _ := schema.NewFieldTag(schema.TagList{tag1, tag2})

	sf1 := schema.NewField(tf.TypeProperty()).NewID().Key(id.NewKey("sf-1")).MustBuild()
	sf2 := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("sf-1")).MustBuild()
	var vi any = "日本語"
	var vi2 any = "xyz"
	s := schema.New().NewID().Fields(schema.FieldList{sf1, sf2}).Project(id.NewProjectID()).Workspace(id.NewWorkspaceID()).MustBuild()
	sp := schema.NewPackage(s, nil, nil, nil)

	tests := []struct {
		name string
		args args
		want item.FieldInputList
	}{
		{
			name: "test japanese tag",
			args: args{
				fields: []integrationapi.Field{{
					Id:    sf1.ID().Ref(),
					Key:   new(sf1.Key().String()),
					Type:  lo.ToPtr(integrationapi.ValueTypeTag),
					Value: vi,
				}},
				s: sp,
			},
			want: item.FieldInputList{
				{
					Field: sf1.ID().Ref(),
					Key:   sf1.Key().Ref(),
					Value: tag2.ID(),
				},
			},
		},
		{
			name: "test all",
			args: args{
				fields: []integrationapi.Field{
					{
						Key:   new(sf1.Key().String()),
						Value: vi2,
					},
					{
						Key:   new(sf2.Key().String()),
						Value: any("xxx"),
					},
				},
				s: sp,
			},
			want: item.FieldInputList{
				{
					Key:   sf1.Key().Ref(),
					Value: tag1.ID(),
				},
				{
					Key: sf2.Key().Ref(),
					// Type:  value.TypeTag,
					Value: "xxx",
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, convertFields(&tc.args.fields, tc.args.s, true, false))
		})
	}
}

func Test_convertFields_ResolvesInputsAgainstTheirSchema(t *testing.T) {
	t.Parallel()

	red := schema.NewTag("red", schema.TagColorRed)
	tagType := lo.Must(schema.NewFieldTag(schema.TagList{red}))
	gid := id.NewGroupID()

	// "tags" is a text field at top level and a tag field inside the group.
	topTags := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("tags")).MustBuild()
	groupField := schema.NewField(schema.NewGroup(gid).TypeProperty()).NewID().Key(id.NewKey("address")).MustBuild()
	groupTags := schema.NewField(tagType.TypeProperty()).NewID().Key(id.NewKey("tags")).MustBuild()
	city := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("city")).MustBuild()
	note := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("note")).MustBuild()

	ws, pid := id.NewWorkspaceID(), id.NewProjectID()
	s := schema.New().NewID().Workspace(ws).Project(pid).Fields(schema.FieldList{topTags, groupField}).MustBuild()
	gs := schema.New().NewID().Workspace(ws).Project(pid).Fields(schema.FieldList{groupTags, city}).MustBuild()
	ms := schema.New().NewID().Workspace(ws).Project(pid).Fields(schema.FieldList{note}).MustBuild()
	sp := schema.NewPackage(s, ms, map[id.GroupID]*schema.Schema{gid: gs}, nil)

	ig := id.NewItemGroupID()

	tests := []struct {
		name   string
		fields []integrationapi.Field
		isMeta bool
		want   item.FieldInputList
	}{
		{
			name: "group input whose key also exists at top level converts tags with the group field",
			fields: []integrationapi.Field{
				{Key: new("address"), Value: any(ig.String())},
				{Key: new("tags"), Group: ig.Ref(), Value: any("red")},
			},
			want: item.FieldInputList{
				{Key: id.NewKey("address").Ref(), Value: ig.String()},
				{Key: id.NewKey("tags").Ref(), Group: ig.Ref(), Value: red.ID()},
			},
		},
		{
			name: "group input without its group field in the request resolves against the group schemas",
			fields: []integrationapi.Field{
				{Key: new("tags"), Group: ig.Ref(), Value: any("red")},
			},
			want: item.FieldInputList{
				{Key: id.NewKey("tags").Ref(), Group: ig.Ref(), Value: red.ID()},
			},
		},
		{
			name: "group input with a key that exists only outside its group is passed on unconverted to be refused",
			fields: []integrationapi.Field{
				{Key: new("address"), Group: ig.Ref(), Value: any("x")},
				{Key: new("note"), Group: ig.Ref(), Value: any("n")},
			},
			want: item.FieldInputList{
				{Key: id.NewKey("address").Ref(), Group: ig.Ref(), Value: "x"},
				{Key: id.NewKey("note").Ref(), Group: ig.Ref(), Value: "n"},
			},
		},
		{
			name: "group input with a key that exists in no schema is dropped",
			fields: []integrationapi.Field{
				{Key: new("missing"), Group: ig.Ref(), Value: any("x")},
			},
			want: item.FieldInputList{},
		},
		{
			name: "top-level input with the shared key stays a top-level text value",
			fields: []integrationapi.Field{
				{Key: new("tags"), Value: any("red")},
			},
			want: item.FieldInputList{
				{Key: id.NewKey("tags").Ref(), Value: "red"},
			},
		},
		{
			name: "top-level input with a group-only or metadata-only key is dropped",
			fields: []integrationapi.Field{
				{Key: new("city"), Value: any("Tokyo")},
				{Key: new("note"), Value: any("n")},
			},
			want: item.FieldInputList{},
		},
		{
			name:   "metadata input resolves against the metadata schema only",
			isMeta: true,
			fields: []integrationapi.Field{
				{Key: new("note"), Value: any("n")},
				{Key: new("tags"), Value: any("red")},
			},
			want: item.FieldInputList{
				{Key: id.NewKey("note").Ref(), Value: "n"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fields := tt.fields
			assert.Equal(t, tt.want, convertFields(&fields, sp, false, tt.isMeta))
		})
	}
}
