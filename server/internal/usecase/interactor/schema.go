package interactor

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/asset"
	"github.com/reearth/reearth-cms/server/pkg/exporters"
	"github.com/reearth/reearth-cms/server/pkg/group"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/rbac"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/types"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/samber/lo"
)

type Schema struct {
	repos    *repo.Container
	gateways *gateway.Container
}

func NewSchema(r *repo.Container, g *gateway.Container) interfaces.Schema {
	return &Schema{
		repos:    r,
		gateways: g,
	}
}

// checkPermissions enforces a Cerbos check on the schema resource for the given
// workspaces. When no workspace is supplied there is nothing to authorize
// (e.g. an empty result set), so the check is skipped.
func (i Schema) checkPermissions(ctx context.Context, action rbac.Action, workspaceIDs ...id.WorkspaceID) error {
	if len(workspaceIDs) == 0 {
		return nil
	}
	return doCheckPermission(ctx, i.gateways, rbac.ResourceSchema, action, lo.Uniq(workspaceIDs)...)
}

func (i Schema) FindByID(ctx context.Context, id id.SchemaID, _ *usecase.Operator) (*schema.Schema, error) {
	s, err := i.repos.Schema.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionRead, s.Workspace()); err != nil {
		return nil, err
	}
	return s, nil
}

func (i Schema) FindByIDs(ctx context.Context, ids []id.SchemaID, _ *usecase.Operator) (schema.List, error) {
	sList, err := i.repos.Schema.FindByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionList, sList.Workspaces()...); err != nil {
		return nil, err
	}
	return sList, nil
}

func (i Schema) FindByModel(ctx context.Context, mID id.ModelID, _ *usecase.Operator) (*schema.Package, error) {
	m, err := i.repos.Model.FindByID(ctx, mID)
	if err != nil {
		return nil, err
	}

	sIDs := id.SchemaIDList{m.Schema()}
	if m.Metadata() != nil {
		sIDs = append(sIDs, *m.Metadata())
	}
	sList, err := i.repos.Schema.FindByIDs(ctx, sIDs)
	if err != nil {
		return nil, err
	}
	s := sList.Schema(new(m.Schema()))
	if s == nil {
		return nil, nil
	}

	if err := i.checkPermissions(ctx, rbac.ActionRead, s.Workspace()); err != nil {
		return nil, err
	}

	groups, err := i.repos.Group.FindByIDs(ctx, s.Groups())
	if err != nil {
		return nil, err
	}

	sl, err := i.repos.Schema.FindByIDs(ctx, groups.SchemaIDs().Add(s.ReferencedSchemas()...))
	if err != nil {
		return nil, err
	}
	gsm := lo.SliceToMap(groups, func(g *group.Group) (id.GroupID, *schema.Schema) {
		return g.ID(), sl.Schema(new(g.Schema()))
	})
	rs := lo.Map(s.ReferencedSchemas(), func(s schema.ID, _ int) *schema.Schema {
		return sl.Schema(&s)
	})

	return schema.NewPackage(s, sList.Schema(m.Metadata()), gsm, rs), nil
}

func (i Schema) FindByGroup(ctx context.Context, gID id.GroupID, _ *usecase.Operator) (*schema.Schema, error) {
	g, err := i.repos.Group.FindByID(ctx, gID)
	if err != nil {
		return nil, err
	}

	s, err := i.repos.Schema.FindByID(ctx, g.Schema())
	if err != nil {
		return nil, err
	}

	if err := i.checkPermissions(ctx, rbac.ActionRead, s.Workspace()); err != nil {
		return nil, err
	}

	return s, nil
}

func (i Schema) FindByGroups(ctx context.Context, gIDs id.GroupIDList, op *usecase.Operator) (schema.List, error) {
	groups, err := i.repos.Group.FindByIDs(ctx, gIDs)
	if err != nil {
		return nil, err
	}

	schemas, err := i.repos.Schema.FindByIDs(ctx, groups.SchemaIDs())
	if err != nil {
		return nil, err
	}

	if err := i.checkPermissions(ctx, rbac.ActionList, schemas.Workspaces()...); err != nil {
		return nil, err
	}

	return schemas, nil
}

func (i Schema) Export(ctx context.Context, param interfaces.ExportSchemaParam, op *usecase.Operator) (*types.JSONSchema, error) {
	m, err := i.repos.Model.FindByID(ctx, param.ModelID)
	if err != nil {
		return nil, err
	}
	sp, err := i.FindByModel(ctx, param.ModelID, op)
	if err != nil {
		return nil, err
	}
	target := exporters.JSONSchemaExportTargetSchema
	if param.Target == interfaces.SchemaExportTargetMetadata {
		target = exporters.JSONSchemaExportTargetMetadataSchema
	}
	return new(exporters.NewJSONSchema(m, sp, target)), nil
}

func (i Schema) CreateField(ctx context.Context, param interfaces.CreateFieldParam, op *usecase.Operator) (*schema.Field, error) {
	return Run1(ctx, op, i.repos, Usecase().Transaction(), func(ctx context.Context) (*schema.Field, error) {
		s, err := i.repos.Schema.FindByID(ctx, param.SchemaID)
		if err != nil {
			return nil, err
		}

		if !op.IsWritableProject(s.Project()) {
			return nil, interfaces.ErrOperationDenied
		}

		if err := i.checkPermissions(ctx, rbac.ActionUpdate, s.Workspace()); err != nil {
			return nil, err
		}

		if param.Key == "" || s.HasFieldByKey(param.Key) {
			return nil, schema.ErrInvalidKey
		}

		if param.Type == value.TypeReference && param.Multiple {
			return nil, interfaces.ErrMultipleReference
		}

		f, err := schema.NewField(param.TypeProperty).
			NewID().
			Unique(param.Unique).
			Multiple(param.Multiple).
			Required(param.Required).
			Name(param.Name).
			Description(lo.FromPtr(param.Description)).
			Key(id.NewKey(param.Key)).
			DefaultValue(param.DefaultValue).
			Build()
		if err != nil {
			return nil, err
		}

		if param.Type == value.TypeReference {
			err = i.createCorrespondingField(ctx, s, f, param)
			if err != nil {
				return nil, err
			}
		}

		if param.Type == value.TypeGroup {
			var g *schema.FieldGroup
			param.TypeProperty.Match(schema.TypePropertyMatch{
				Group: func(f *schema.FieldGroup) {
					g = f
				},
			})
			_, err = i.repos.Group.FindByID(ctx, g.Group())
			if err != nil {
				return nil, err
			}
		}

		s.AddField(f)

		if err := setTitleField(&param.IsTitle, s, f.ID().Ref()); err != nil {
			return nil, err
		}

		if err := i.repos.Schema.Save(ctx, s); err != nil {
			return nil, err
		}

		return f, nil
	})
}

func (i Schema) createCorrespondingField(ctx context.Context, s *schema.Schema, f *schema.Field, param interfaces.CreateFieldParam) error {
	rInput, _ := schema.FieldReferenceFromTypeProperty(param.TypeProperty)
	// if the corresponding field is not passed it's not two-way
	if rInput.CorrespondingField() == nil {
		return nil
	}

	rs := s
	if s.ID() != rInput.Schema() {
		s, err := i.repos.Schema.FindByID(ctx, rInput.Schema())
		if err != nil {
			return err
		}
		rs = s
	}

	if rs.HasFieldByKey(rInput.CorrespondingField().Key) {
		return interfaces.ErrReferencedFiledKeyExists
	}

	cf, err := schema.CreateCorrespondingField(s.ID(), *param.ModelID, f, *rInput.CorrespondingField())
	if err != nil {
		return err
	}

	rs.AddField(cf)

	if err := i.repos.Schema.Save(ctx, rs); err != nil {
		return err
	}

	return nil
}

func (i Schema) UpdateField(ctx context.Context, param interfaces.UpdateFieldParam, op *usecase.Operator) (*schema.Field, error) {
	return Run1(ctx, op, i.repos, Usecase().Transaction(), func(ctx context.Context) (*schema.Field, error) {
		s, err := i.repos.Schema.FindByID(ctx, param.SchemaID)
		if err != nil {
			return nil, err
		}

		if !op.IsWritableProject(s.Project()) {
			return nil, interfaces.ErrOperationDenied
		}

		if err := i.checkPermissions(ctx, rbac.ActionUpdate, s.Workspace()); err != nil {
			return nil, err
		}

		f := s.Field(param.FieldID)
		if f == nil {
			return nil, interfaces.ErrFieldNotFound
		}

		if param.Key != nil && *param.Key != f.Key().String() && s.HasFieldByKey(*param.Key) {
			return nil, id.ErrDuplicatedKey
		}

		// the reference and group checks only apply when the type property is being changed
		if f.Type() == value.TypeReference && param.TypeProperty != nil {
			err := i.updateCorrespondingField(ctx, s, f, param)
			if err != nil {
				return nil, err
			}
		}

		if f.Type() == value.TypeGroup && param.TypeProperty != nil {
			var g *schema.FieldGroup
			param.TypeProperty.Match(schema.TypePropertyMatch{
				Group: func(f *schema.FieldGroup) {
					g = f
				},
			})
			if g == nil {
				return nil, interfaces.ErrInvalidTypeProperty
			}
			_, err = i.repos.Group.FindByID(ctx, g.Group())
			if err != nil {
				return nil, err
			}
		}

		if err := updateField(param, f); err != nil {
			return nil, err
		}

		if err := setTitleField(param.IsTitle, s, f.ID().Ref()); err != nil {
			return nil, err
		}

		if err := i.repos.Schema.Save(ctx, s); err != nil {
			return nil, err
		}

		return f, nil
	})
}

func setTitleField(isTitle *bool, s *schema.Schema, fid *id.FieldID) error {
	if isTitle == nil || s == nil || fid == nil {
		return nil
	}

	if *isTitle {
		// Set title field if isTitle is true
		if err := s.SetTitleField(fid.Ref()); err != nil {
			return err
		}
	} else if s.TitleField() != nil && *s.TitleField() == *fid {
		// Unset title field if isTitle is false and the current field is the title field
		if err := s.SetTitleField(nil); err != nil {
			return err
		}
	}

	return nil
}

func (i Schema) updateCorrespondingField(ctx context.Context, s *schema.Schema, f *schema.Field, param interfaces.UpdateFieldParam) error {
	oldFr, _ := schema.FieldReferenceFromTypeProperty(f.TypeProperty())
	newFr, ok := schema.FieldReferenceFromTypeProperty(param.TypeProperty)
	if !ok || oldFr == nil {
		return interfaces.ErrInvalidTypeProperty
	}

	// check if reference direction is changed
	if (oldFr.CorrespondingFieldID() == nil) != (newFr.CorrespondingField() == nil) {
		return interfaces.ErrReferenceDirectionChanged
	}

	// if it's not two-way reference no need to update
	if newFr.CorrespondingField() == nil {
		return nil
	}

	if oldFr.Model() != newFr.Model() || oldFr.Schema() != newFr.Schema() {
		return interfaces.ErrReferenceModelChanged
	}

	rs := s
	if s.ID() != newFr.Schema() {
		s, err := i.repos.Schema.FindByID(ctx, newFr.Schema())
		if err != nil {
			return err
		}
		rs = s
	}

	rf := rs.Field(*oldFr.CorrespondingFieldID())
	if rf == nil {
		return interfaces.ErrFieldNotFound
	}
	if err := updateField(interfaces.UpdateFieldParam{
		ModelID:     newFr.Model().Ref(),
		SchemaID:    newFr.Schema(),
		FieldID:     *oldFr.CorrespondingFieldID(),
		Name:        &newFr.CorrespondingField().Title,
		Description: &newFr.CorrespondingField().Description,
		Key:         &newFr.CorrespondingField().Key,
		Required:    &newFr.CorrespondingField().Required,
	}, rf); err != nil {
		return err
	}
	if err := i.repos.Schema.Save(ctx, rs); err != nil {
		return err
	}

	return nil
}

func (i Schema) DeleteField(ctx context.Context, schemaId id.SchemaID, fieldID id.FieldID, operator *usecase.Operator) error {
	return Run0(ctx, operator, i.repos, Usecase().Transaction(),
		func(ctx context.Context) error {
			s, err := i.repos.Schema.FindByID(ctx, schemaId)
			if err != nil {
				return err
			}

			if !operator.IsWritableProject(s.Project()) {
				return interfaces.ErrOperationDenied
			}

			if err := i.checkPermissions(ctx, rbac.ActionUpdate, s.Workspace()); err != nil {
				return err
			}

			f := s.Field(fieldID)
			if f == nil {
				return interfaces.ErrFieldNotFound
			}
			if f.Type() == value.TypeReference {
				err := i.deleteCorrespondingField(ctx, s, f)
				if err != nil {
					return err
				}
			}

			s.RemoveField(fieldID)
			return i.repos.Schema.Save(ctx, s)
		})
}

func (i Schema) deleteCorrespondingField(ctx context.Context, s *schema.Schema, f *schema.Field) error {
	fr, _ := schema.FieldReferenceFromTypeProperty(f.TypeProperty())
	if fr.CorrespondingFieldID() == nil {
		return nil
	}

	rs := s
	if s.ID() != fr.Schema() {
		s, err := i.repos.Schema.FindByID(ctx, fr.Schema())
		if err != nil {
			return err
		}
		rs = s
	}

	rs.RemoveField(*fr.CorrespondingFieldID())
	if err := i.repos.Schema.Save(ctx, rs); err != nil {
		return err
	}

	return nil
}

func (i Schema) UpdateFields(ctx context.Context, sid id.SchemaID, params []interfaces.UpdateFieldParam, operator *usecase.Operator) (schema.FieldList, error) {
	return Run1(ctx, operator, i.repos, Usecase().Transaction(), func(ctx context.Context) (schema.FieldList, error) {
		s, err := i.repos.Schema.FindByID(ctx, sid)
		if err != nil {
			return nil, err
		}
		if !operator.IsWritableProject(s.Project()) {
			return nil, interfaces.ErrOperationDenied
		}

		if err := i.checkPermissions(ctx, rbac.ActionUpdate, s.Workspace()); err != nil {
			return nil, err
		}

		for _, param := range params {
			f := s.Field(param.FieldID)
			if f == nil {
				return nil, interfaces.ErrFieldNotFound
			}
			err = updateField(param, f)
			if err != nil {
				return nil, err
			}
		}
		if err := i.repos.Schema.Save(ctx, s); err != nil {
			return nil, err
		}

		return s.Fields(), nil
	})
}

func updateField(param interfaces.UpdateFieldParam, f *schema.Field) error {
	if f.Type() == value.TypeReference && lo.FromPtr(param.Multiple) {
		return interfaces.ErrMultipleReference
	}

	if param.Multiple != nil {
		f.SetMultiple(*param.Multiple)
	}

	if param.TypeProperty != nil {
		if param.DefaultValue != nil {
			_ = f.SetDefaultValue(nil)
		}
		if err := f.SetTypeProperty(param.TypeProperty); err != nil {
			return err
		}
	}

	if param.DefaultValue != nil {
		if err := f.SetDefaultValue(param.DefaultValue); err != nil {
			return err
		}
	}

	if param.Key != nil {
		if err := f.SetKey(id.NewKey(*param.Key)); err != nil {
			return err
		}
	}

	if param.Name != nil {
		f.SetName(*param.Name)
	}

	if param.Description != nil {
		f.SetDescription(*param.Description)
	}

	if param.Order != nil {
		f.SetOrder(*param.Order)
	}

	if param.Required != nil {
		f.SetRequired(*param.Required)
	}

	if param.Unique != nil {
		f.SetUnique(*param.Unique)
	}

	return nil
}

func (i Schema) GetSchemasAndGroupSchemasByIDs(ctx context.Context, list id.SchemaIDList, _ *usecase.Operator) (schemas schema.List, groupSchemas schema.List, err error) {
	schemas, err = i.repos.Schema.FindByIDs(ctx, list)
	if err != nil {
		return
	}
	if err = i.checkPermissions(ctx, rbac.ActionList, schemas.Workspaces()...); err != nil {
		return
	}
	var gIds id.GroupIDList
	for _, s := range schemas {
		sg := lo.Filter(s.Fields(), func(f *schema.Field, _ int) bool {
			return f.Type() == value.TypeGroup
		})
		gIds = lo.Map(sg, func(sf *schema.Field, _ int) id.GroupID {
			var g id.GroupID
			sf.TypeProperty().Match(schema.TypePropertyMatch{
				Group: func(f *schema.FieldGroup) {
					g = f.Group()
				},
			})
			return g
		})
	}
	groups, err1 := i.repos.Group.FindByIDs(ctx, gIds)
	if err1 != nil {
		return nil, nil, err1
	}

	gsl, err1 := i.repos.Schema.FindByIDs(ctx, groups.SchemaIDs())
	if err1 != nil {
		return nil, nil, err1
	}
	groupSchemas = append(groupSchemas, gsl...)
	return
}

func (i Schema) CreateFields(ctx context.Context, sId id.SchemaID, createFieldsParams []interfaces.CreateFieldParam, op *usecase.Operator) (schema.FieldList, error) {
	return Run1(ctx, op, i.repos, Usecase().Transaction(),
		func(ctx context.Context) (_ schema.FieldList, err error) {
			s, err := i.repos.Schema.FindByID(ctx, sId)
			if err != nil {
				return nil, err
			}
			if !op.IsWritableProject(s.Project()) {
				return nil, interfaces.ErrOperationDenied
			}

			if err := i.checkPermissions(ctx, rbac.ActionUpdate, s.Workspace()); err != nil {
				return nil, err
			}

			if len(createFieldsParams) == 0 {
				return nil, nil
			}

			// delete current fields if any
			for _, field := range s.Fields() {
				if field.Type() == value.TypeReference {
					if err := i.deleteCorrespondingField(ctx, s, field); err != nil {
						return nil, err
					}
				}
				s.RemoveField(field.ID())
			}

			// create new fields
			for _, createFieldParam := range createFieldsParams {
				if s.HasFieldByKey(createFieldParam.Key) {
					return nil, id.ErrDuplicatedKey
				}

				if createFieldParam.Type == value.TypeReference && createFieldParam.Multiple {
					return nil, interfaces.ErrMultipleReference
				}

				newField, err := schema.NewField(createFieldParam.TypeProperty).
					NewID().
					Unique(createFieldParam.Unique).
					Multiple(createFieldParam.Multiple).
					Required(createFieldParam.Required).
					Name(createFieldParam.Name).
					Description(lo.FromPtr(createFieldParam.Description)).
					Key(id.NewKey(createFieldParam.Key)).
					DefaultValue(createFieldParam.DefaultValue).
					Build()
				if err != nil {
					return nil, err
				}

				if createFieldParam.Type == value.TypeReference {
					err = i.createCorrespondingField(ctx, s, newField, createFieldParam)
					if err != nil {
						return nil, err
					}
				}

				if createFieldParam.Type == value.TypeGroup {
					var g *schema.FieldGroup
					createFieldParam.TypeProperty.Match(schema.TypePropertyMatch{
						Group: func(f *schema.FieldGroup) {
							g = f
						},
					})
					_, err = i.repos.Group.FindByID(ctx, g.Group())
					if err != nil {
						return nil, err
					}
				}

				s.AddField(newField)

				if err := setTitleField(&createFieldParam.IsTitle, s, newField.ID().Ref()); err != nil {
					return nil, err
				}
			}

			if err := i.repos.Schema.Save(ctx, s); err != nil {
				return nil, err
			}

			return s.Fields(), nil
		})
}

func (i Schema) GuessSchemaFieldsByAsset(ctx context.Context, assetID id.AssetID, modelID id.ModelID, operator *usecase.Operator) (*interfaces.GuessSchemaFieldsData, error) {
	if operator.AcOperator.User == nil && operator.Integration == nil {
		return &interfaces.GuessSchemaFieldsData{}, interfaces.ErrInvalidOperator
	}

	assetData, err := i.repos.Asset.FindByID(ctx, assetID)
	if err != nil {
		return &interfaces.GuessSchemaFieldsData{}, err
	}

	assetFileData, err := i.repos.AssetFile.FindByID(ctx, assetID)
	if err != nil {
		return &interfaces.GuessSchemaFieldsData{}, err
	}

	isJSON := assetFileData.ContentType() == asset.JSONContentType
	isGeoJSON := assetFileData.ContentType() == asset.GeoJSONContentType
	if !isJSON && !isGeoJSON {
		return &interfaces.GuessSchemaFieldsData{}, interfaces.ErrInvalidContentTypeForSchemaConversion
	}

	// read file
	file, _, err := i.gateways.File.ReadAsset(ctx, assetData.UUID(), assetFileData.Path(), nil)
	if err != nil {
		return &interfaces.GuessSchemaFieldsData{}, err
	}

	m, err := i.repos.Model.FindByID(ctx, modelID)
	if err != nil {
		return &interfaces.GuessSchemaFieldsData{}, err
	}

	s, err := i.repos.Schema.FindByID(ctx, m.Schema())
	if err != nil {
		return &interfaces.GuessSchemaFieldsData{}, err
	}

	if err := i.checkPermissions(ctx, rbac.ActionRead, s.Workspace()); err != nil {
		return &interfaces.GuessSchemaFieldsData{}, err
	}

	predictedFields, err := s.GuessSchemaFieldFromJson(file, isGeoJSON, true)
	if err != nil {
		return &interfaces.GuessSchemaFieldsData{}, err
	}

	fields := make([]interfaces.GuessSchemaField, 0, len(predictedFields))

	for _, f := range predictedFields {
		fields = append(fields, interfaces.GuessSchemaField{
			Name: f.Name,
			Key:  f.Key,
			Type: string(f.Type),
		})
	}

	return &interfaces.GuessSchemaFieldsData{
		Fields:     fields,
		TotalCount: len(fields),
	}, nil
}
