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
	ErrNotImplemented      = rerror.NewE(i18n.T("not implemented"))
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

	vt, err := fieldCreateValueType(request.Body.Type)
	if err != nil {
		return FieldCreate400Response{}, err
	}

	tp, dv, err := FromSchemaTypeProperty(vt)
	if err != nil {
		return FieldCreate400Response{}, err
	}

	param := interfaces.CreateFieldParam{
		ModelID:      m.ID().Ref(),
		SchemaID:     sch.ID(),
		Type:         integrationapi.FromValueType(&vt),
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

// fieldCreateValueType checks the type of a FieldCreate request against the
// fieldCreateType enum. No request validator runs in front of the Integration
// API, so the enum is enforced here.
func fieldCreateValueType(t *integrationapi.FieldCreateType) (integrationapi.ValueType, error) {
	if t == nil || !t.Valid() {
		return "", ErrInvalidTypeProperty
	}
	return integrationapi.ValueType(*t), nil
}

func FromSchemaTypeProperty(t integrationapi.ValueType) (tpRes *schema.TypeProperty, dv *value.Multiple, err error) {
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
