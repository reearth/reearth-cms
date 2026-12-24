package integration

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/integrationapi"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func Test_convertFields(t *testing.T) {
	t.Parallel()

	tag1 := schema.NewTag("xyz", schema.TagColorVolcano)
	tag2 := schema.NewTag("日本語", schema.TagColorOrange)
	tf := lo.Must(schema.NewFieldTag(schema.TagList{tag1, tag2}))
	gID := id.NewGroupID()

	tagField := schema.NewField(tf.TypeProperty()).NewID().Key(id.NewKey("tag")).MustBuild()
	textField := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("text")).MustBuild()
	titleField := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("title")).
		DefaultValue(value.TypeText.Value("default title").AsMultiple()).MustBuild()
	groupField := schema.NewField(schema.NewGroup(gID).TypeProperty()).NewID().Key(id.NewKey("section")).MustBuild()
	subField := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("sub")).
		DefaultValue(value.TypeText.Value("default sub").AsMultiple()).MustBuild()
	metaField := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("meta")).
		DefaultValue(value.TypeText.Value("default meta").AsMultiple()).MustBuild()

	wid, pid := id.NewWorkspaceID(), id.NewProjectID()
	newSchema := func(fields ...*schema.Field) *schema.Schema {
		return schema.New().NewID().Workspace(wid).Project(pid).Fields(fields).MustBuild()
	}
	sp := schema.NewPackage(
		newSchema(tagField, textField, titleField, groupField),
		newSchema(metaField),
		map[id.GroupID]*schema.Schema{gID: newSchema(subField)},
		nil,
	)

	clientIG := id.NewItemGroupID()
	byID := func(sf *schema.Field, v any) integrationapi.Field {
		return integrationapi.Field{Id: sf.ID().Ref(), Value: v}
	}
	byKey := func(sf *schema.Field, v any) integrationapi.Field {
		return integrationapi.Field{Key: lo.ToPtr(sf.Key().String()), Value: v}
	}
	// input is what convertFields gives for sf: the resolved ID, and the key when the client sent one
	input := func(sf *schema.Field, withKey bool, v any, ig *id.ItemGroupID) item.FieldInput {
		in := item.FieldInput{Field: sf.ID().Ref(), Value: v, Group: ig}
		if withKey {
			in.Key = sf.Key().Ref()
		}
		return in
	}

	tests := []struct {
		name          string
		fields        []integrationapi.Field
		appendDefault bool
		isMeta        bool
		// want gets the item group convertFields created for groupField, or the zero ID if it created none
		want func(newIG id.ItemGroupID) item.FieldInputList
	}{
		{
			name: "no fields",
			want: func(id.ItemGroupID) item.FieldInputList { return item.FieldInputList{} },
		},
		{
			name:   "field by id",
			fields: []integrationapi.Field{byID(textField, "a")},
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{input(textField, false, "a", nil)}
			},
		},
		{
			name:   "field by key only gets the resolved id",
			fields: []integrationapi.Field{byKey(textField, "a")},
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{input(textField, true, "a", nil)}
			},
		},
		{
			name:   "field by id and key",
			fields: []integrationapi.Field{{Id: textField.ID().Ref(), Key: lo.ToPtr("text"), Value: "a"}},
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{input(textField, true, "a", nil)}
			},
		},
		{
			name: "unknown fields are skipped",
			fields: []integrationapi.Field{
				{Id: id.NewFieldID().Ref(), Value: "a"},
				{Key: lo.ToPtr("unknown"), Value: "b"},
				byKey(textField, "c"),
			},
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{input(textField, true, "c", nil)}
			},
		},
		{
			name:   "tag names are replaced with their ids",
			fields: []integrationapi.Field{byKey(tagField, "日本語"), byID(tagField, "xyz")},
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{input(tagField, true, tag2.ID(), nil), input(tagField, false, tag1.ID(), nil)}
			},
		},
		{
			name:   "group of a field is kept",
			fields: []integrationapi.Field{{Key: lo.ToPtr("sub"), Value: "a", Group: clientIG.Ref()}},
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{input(subField, true, "a", &clientIG)}
			},
		},
		{
			name:   "defaults are not appended without appendDefault",
			fields: []integrationapi.Field{byKey(textField, "a")},
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{input(textField, true, "a", nil)}
			},
		},
		{
			name:          "appendDefault: defaults and a new group instance with its defaults",
			appendDefault: true,
			want: func(newIG id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{
					input(titleField, true, "default title", nil),
					input(groupField, true, newIG, nil),
					input(subField, true, "default sub", &newIG),
				}
			},
		},
		{
			name:          "appendDefault: no default for a field set by id",
			fields:        []integrationapi.Field{byID(titleField, "custom")},
			appendDefault: true,
			want: func(newIG id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{
					input(titleField, false, "custom", nil),
					input(groupField, true, newIG, nil),
					input(subField, true, "default sub", &newIG),
				}
			},
		},
		{
			name:          "appendDefault: no default for a field set by key only",
			fields:        []integrationapi.Field{byKey(titleField, "custom")},
			appendDefault: true,
			want: func(newIG id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{
					input(titleField, true, "custom", nil),
					input(groupField, true, newIG, nil),
					input(subField, true, "default sub", &newIG),
				}
			},
		},
		{
			name:          "appendDefault: no new group instance for a group field the client set",
			fields:        []integrationapi.Field{byKey(groupField, clientIG.String())},
			appendDefault: true,
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{
					input(groupField, true, clientIG.String(), nil),
					input(titleField, true, "default title", nil),
				}
			},
		},
		{
			name:          "appendDefault, meta: defaults of the meta schema only",
			appendDefault: true,
			isMeta:        true,
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{input(metaField, true, "default meta", nil)}
			},
		},
		{
			name:          "appendDefault, meta: no default for a field set by key only",
			fields:        []integrationapi.Field{byKey(metaField, "custom")},
			appendDefault: true,
			isMeta:        true,
			want: func(id.ItemGroupID) item.FieldInputList {
				return item.FieldInputList{input(metaField, true, "custom", nil)}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := convertFields(&tc.fields, sp, tc.appendDefault, tc.isMeta)

			var newIG id.ItemGroupID
			for _, in := range got {
				if ig, ok := in.Value.(id.ItemGroupID); ok && in.Field != nil && *in.Field == groupField.ID() {
					newIG = ig
				}
			}
			assert.Equal(t, tc.want(newIG), got)
		})
	}
}
