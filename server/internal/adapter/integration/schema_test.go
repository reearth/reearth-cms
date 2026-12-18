package integration

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/integrationapi"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/stretchr/testify/assert"
)

func TestFieldCreateValueType(t *testing.T) {
	tests := []struct {
		name    string
		input   *integrationapi.FieldCreateType
		want    integrationapi.ValueType
		wantErr error
	}{
		{name: "nil", input: nil, wantErr: ErrInvalidTypeProperty},
		{name: "text", input: new(integrationapi.FieldCreateTypeText), want: integrationapi.ValueTypeText},
		{name: "date", input: new(integrationapi.FieldCreateTypeDate), want: integrationapi.ValueTypeDate},
		{name: "checkbox", input: new(integrationapi.FieldCreateTypeCheckbox), want: integrationapi.ValueTypeCheckbox},
		{name: "geometry", input: new(integrationapi.FieldCreateTypeGeometry), want: integrationapi.ValueTypeGeometry},
		{name: "richText", input: new(integrationapi.FieldCreateType("richText")), wantErr: ErrInvalidTypeProperty},
		{name: "reference", input: new(integrationapi.FieldCreateType("reference")), wantErr: ErrInvalidTypeProperty},
		{name: "group", input: new(integrationapi.FieldCreateType("group")), wantErr: ErrInvalidTypeProperty},
		{name: "unknown", input: new(integrationapi.FieldCreateType("unknown")), wantErr: ErrInvalidTypeProperty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := fieldCreateValueType(tt.input)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFromSchemaTypeProperty(t *testing.T) {
	tests := []struct {
		input   integrationapi.ValueType
		want    value.Type
		wantErr error
	}{
		{input: integrationapi.ValueTypeText, want: value.TypeText},
		{input: integrationapi.ValueTypeTextArea, want: value.TypeTextArea},
		{input: integrationapi.ValueTypeRichText, want: value.TypeRichText},
		{input: integrationapi.ValueTypeMarkdown, want: value.TypeMarkdown},
		{input: integrationapi.ValueTypeAsset, want: value.TypeAsset},
		{input: integrationapi.ValueTypeDate, want: value.TypeDateTime},
		{input: integrationapi.ValueTypeBool, want: value.TypeBool},
		{input: integrationapi.ValueTypeCheckbox, want: value.TypeCheckbox},
		{input: integrationapi.ValueTypeSelect, want: value.TypeSelect},
		{input: integrationapi.ValueTypeTag, want: value.TypeTag},
		{input: integrationapi.ValueTypeInteger, want: value.TypeInteger},
		{input: integrationapi.ValueTypeNumber, want: value.TypeNumber},
		{input: integrationapi.ValueTypeUrl, want: value.TypeURL},
		{input: integrationapi.ValueTypeGeometryObject, want: value.TypeGeometryObject},
		{input: integrationapi.ValueTypeGeometryEditor, want: value.TypeGeometryEditor},
		{input: integrationapi.ValueTypeGeometry, want: value.TypeGeometry},
		{input: integrationapi.ValueTypeReference, wantErr: ErrNotImplemented},
		{input: integrationapi.ValueTypeGroup, wantErr: ErrNotImplemented},
		{input: integrationapi.ValueType("unknown"), wantErr: ErrInvalidTypeProperty},
	}
	for _, tt := range tests {
		t.Run(string(tt.input), func(t *testing.T) {
			t.Parallel()
			tp, dv, err := FromSchemaTypeProperty(tt.input)
			assert.Nil(t, dv)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, tp)
				return
			}
			assert.NoError(t, err)
			if assert.NotNil(t, tp) {
				assert.Equal(t, tt.want, tp.Type())
			}
		})
	}
}
