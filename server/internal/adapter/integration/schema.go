package integration

import (
	"context"
	"errors"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/integrationapi"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearthx/i18n"
	"github.com/reearth/reearthx/rerror"
)

var (
	ErrMultipleReference   = errors.New("multiple reference is not supported")
	ErrNotImplemented      = errors.New("not implemented")
	ErrInvalidTypeProperty = rerror.NewE(i18n.T("invalid type property"))
)

func (s *Server) FieldCreate(ctx context.Context, request FieldCreateRequestObject) (FieldCreateResponseObject, error) {
	uc := adapter.Usecases(ctx)
	op := adapter.Operator(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, nil)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return FieldCreate404Response{}, err
		}
		return FieldCreate400Response{}, err
	}

	sch, err := uc.Schema.FindByID(ctx, request.SchemaId, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return FieldCreate400Response{}, err
		}
		return FieldCreate400Response{}, err
	}

	m, err := uc.Model.FindBySchema(ctx, sch.ID(), op)
	if err != nil {
		return FieldCreate400Response{}, err
	}

	if m.Project() != wp.Project.ID() {
		return FieldCreate400Response{}, rerror.ErrNotFound
	}

	tp, dv, err := FromSchemaTypeProperty(*request.Body.Type, *request.Body.Multiple)
	if err != nil {
		return nil, err
	}

	param := interfaces.CreateFieldParam{
		ModelID:      m.ID().Ref(),
		SchemaID:     sch.ID(),
		Type:         integrationapi.FromValueType(request.Body.Type),
		Name:         *request.Body.Key,
		Description:  nil,
		Key:          *request.Body.Key,
		Multiple:     *request.Body.Multiple,
		Unique:       false,
		Required:     *request.Body.Required,
		IsTitle:      false,
		TypeProperty: tp,
		DefaultValue: dv,
	}
	f, err := uc.Schema.CreateField(ctx, param, op)
	if err != nil {
		return FieldCreate400Response{}, err
	}

	return FieldCreate200JSONResponse(integrationapi.NewSchemaField(f)), err
}

func (s *Server) FieldUpdate(ctx context.Context, request FieldUpdateRequestObject) (FieldUpdateResponseObject, error) {
	uc := adapter.Usecases(ctx)
	op := adapter.Operator(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, nil)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return FieldUpdate404Response{}, err
		}
		return FieldUpdate400Response{}, err
	}

	sch, err := uc.Schema.FindByID(ctx, request.SchemaId, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return FieldUpdate400Response{}, err
		}
		return FieldUpdate400Response{}, err
	}

	m, err := uc.Model.FindBySchema(ctx, sch.ID(), op)
	if err != nil {
		return FieldUpdate400Response{}, err
	}

	if m.Project() != wp.Project.ID() {
		return FieldUpdate404Response{}, rerror.ErrNotFound
	}

	idOrKey := (*string)(&request.FieldIdOrKey)
	f := sch.FieldByIDOrKey(id.FieldIDFromRef(idOrKey), id.NewKeyFromPtr(idOrKey))
	if f == nil {
		return FieldUpdate404Response{}, rerror.ErrNotFound
	}

	// partial update: only the values sent in the body are changed
	param := interfaces.UpdateFieldParam{
		FieldID:  f.ID(),
		ModelID:  m.ID().Ref(),
		SchemaID: sch.ID(),
		Type:     fieldUpdateType(request.Body.Type, f.Type()),
		Key:      request.Body.Key,
		Multiple: request.Body.Multiple,
		Required: request.Body.Required,
	}
	f, err = uc.Schema.UpdateField(ctx, param, op)
	if err != nil {
		return FieldUpdate400Response{}, err
	}

	return FieldUpdate200JSONResponse(integrationapi.NewSchemaField(f)), err
}

// fieldUpdateType converts the type sent in a FieldUpdate body to a value.Type.
// The current type is accepted both as the API enum (e.g. "date") and as the raw
// type the API returns for a field (e.g. "datetime").
func fieldUpdateType(t *integrationapi.ValueType, current value.Type) *value.Type {
	if t == nil {
		return nil
	}
	if *t == integrationapi.ToValueType(current) || string(*t) == string(current) {
		return &current
	}
	vt := integrationapi.FromValueType(t)
	return &vt
}

func (s *Server) FieldDelete(ctx context.Context, request FieldDeleteRequestObject) (FieldDeleteResponseObject, error) {
	uc := adapter.Usecases(ctx)
	op := adapter.Operator(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, nil)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return FieldDelete404Response{}, err
		}
		return FieldDelete400Response{}, err
	}

	sch, err := uc.Schema.FindByID(ctx, request.SchemaId, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return FieldDelete400Response{}, err
		}
		return FieldDelete400Response{}, err
	}

	m, err := uc.Model.FindBySchema(ctx, sch.ID(), op)
	if err != nil {
		return FieldDelete400Response{}, err
	}

	if m.Project() != wp.Project.ID() {
		return FieldDelete404Response{}, rerror.ErrNotFound
	}

	idOrKey := (*string)(&request.FieldIdOrKey)
	f := sch.FieldByIDOrKey(id.FieldIDFromRef(idOrKey), id.NewKeyFromPtr(idOrKey))
	if f == nil {
		return FieldDelete400Response{}, rerror.ErrNotFound
	}

	err = uc.Schema.DeleteField(ctx, sch.ID(), f.ID(), op)
	if err != nil {
		return FieldDelete400Response{}, err
	}

	return FieldDelete200JSONResponse{
		Id: f.ID().Ref(),
	}, err
}

func FromSchemaTypeProperty(t integrationapi.ValueType, multiple bool) (tpRes *schema.TypeProperty, dv *value.Multiple, err error) {
	switch t {
	case integrationapi.ValueTypeText:
		tpRes = schema.NewText(nil).TypeProperty()
	case integrationapi.ValueTypeTextArea:
		tpRes = schema.NewTextArea(nil).TypeProperty()
	case integrationapi.ValueTypeRichText:
		tpRes = schema.NewRichText(nil).TypeProperty()
	case integrationapi.ValueTypeMarkdown:
		tpRes = schema.NewMarkdown(nil).TypeProperty()
	case integrationapi.ValueTypeAsset:
		tpRes = schema.NewAsset().TypeProperty()
	case integrationapi.ValueTypeDate:
		tpRes = schema.NewDateTime().TypeProperty()
	case integrationapi.ValueTypeBool:
		tpRes = schema.NewBool().TypeProperty()
	case integrationapi.ValueTypeCheckbox:
		tpRes = schema.NewCheckbox().TypeProperty()
	case integrationapi.ValueTypeSelect:
		// TODO: Select values
		res := schema.NewSelect(nil)
		tpRes = res.TypeProperty()
	case integrationapi.ValueTypeTag:
		// TODO: Tag values
		res, err := schema.NewFieldTag(nil)
		if err != nil {
			return nil, nil, err
		}
		tpRes = res.TypeProperty()
	case integrationapi.ValueTypeInteger:
		tpi, _ := schema.NewInteger(nil, nil)
		tpRes = tpi.TypeProperty()
	case integrationapi.ValueTypeNumber:
		tpi, _ := schema.NewNumber(nil, nil)
		tpRes = tpi.TypeProperty()
	case integrationapi.ValueTypeReference:
		if multiple {
			return nil, nil, ErrMultipleReference
		}
		return nil, nil, ErrNotImplemented
	case integrationapi.ValueTypeGroup:
		return nil, nil, ErrNotImplemented
	case integrationapi.ValueTypeUrl:
		tpRes = schema.NewURL().TypeProperty()
	case integrationapi.ValueTypeGeometryObject:
		tpRes = schema.NewGeometryObject(schema.GeometryAllSupportedTypes()).TypeProperty()
	case integrationapi.ValueTypeGeometryEditor:
		tpRes = schema.NewGeometryEditor(nil).TypeProperty()
	case integrationapi.ValueTypeGeometry:
		tpRes = schema.NewGeometry().TypeProperty()
	default:
		return nil, nil, ErrInvalidTypeProperty
	}
	return
}
