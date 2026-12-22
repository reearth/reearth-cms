package integration

import (
	"github.com/reearth/reearth-cms/server/pkg/group"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/integrationapi"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/item/view"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/usecasex"
	"github.com/samber/lo"
)

const maxPerPage = 100
const defaultPerPage int64 = 50

func fromRef[T ~string](ref *T) *version.Ref {
	if ref == nil {
		return nil
	}
	return version.Ref(*ref).Ref()
}

func fromPagination(page, perPage *integrationapi.PageParam) *usecasex.Pagination {
	p := int64(1)
	if page != nil && *page > 0 {
		p = int64(*page)
	}

	pp := defaultPerPage
	if perPage != nil {
		if ppr := *perPage; 1 <= ppr {
			if ppr > maxPerPage {
				pp = int64(maxPerPage)
			} else {
				pp = int64(ppr)
			}
		}
	}

	return usecasex.OffsetPagination{
		Offset: (p - 1) * pp,
		Limit:  pp,
	}.Wrap()
}

func Page(p usecasex.OffsetPagination) int {
	if p.Limit == 0 {
		return 0
	}
	return int(p.Offset/int64(p.Limit)) + 1
}

func fromItemFieldInput(f integrationapi.Field, _ *schema.Field) item.FieldInput {
	var v = f.Value
	if f.Value != nil {
		v = f.Value
	}

	var k *id.Key
	if f.Key != nil {
		k = id.NewKey(*f.Key).Ref()
	}

	return item.FieldInput{
		Field: f.Id,
		Key:   k,
		Value: v,
		Group: f.Group,
	}
}

func convertFields(fields *[]integrationapi.Field, sp *schema.Package, appendDefault, isMeta bool) (res item.FieldInputList) {
	res = item.FieldInputList{}
	if fields == nil {
		fields = &[]integrationapi.Field{}
	}

	groups := inputItemGroups(*fields, sp, isMeta)
	for _, field := range *fields {
		sf := inputSchemaField(sp, field, isMeta, groups)
		if sf == nil {
			// A group input naming a field that exists only outside its group is passed on
			// unconverted, so Item.ApplyInput refuses it with a not-found error instead of the
			// request succeeding without that value.
			if field.Group != nil && sp.FieldByIDOrKey(field.Id, id.NewKeyFromPtr(field.Key)) != nil {
				res = append(res, fromItemFieldInput(field, nil))
			}
			continue
		}

		if sf.Type() == value.TypeTag {
			tagNameToId(sf, &field)
		}

		res = append(res, fromItemFieldInput(field, sf))
	}

	if !appendDefault {
		return res
	}

	if isMeta {
		res = appendDefaultValues(sp.MetaSchema(), res, nil)
	} else {
		res = appendDefaultValues(sp.Schema(), res, nil)

		res = appendGroupFieldsDefaultValue(sp, res)
	}
	return res
}

// inputSchemaField resolves a field input against the schema its value is saved to: the model
// schema (or the metadata schema for metadata inputs) for a top-level input, and the input's
// group schema for an input inside a group. A key that exists both at top level and in a group
// therefore resolves to the field the value is actually written to.
func inputSchemaField(sp *schema.Package, in integrationapi.Field, isMeta bool, groups map[id.ItemGroupID]*schema.Schema) *schema.Field {
	key := id.NewKeyFromPtr(in.Key)
	if in.Group == nil {
		if isMeta {
			return sp.MetaSchema().FieldByIDOrKey(in.Id, key)
		}
		return sp.Schema().FieldByIDOrKey(in.Id, key)
	}
	if gs, ok := groups[*in.Group]; ok {
		return gs.FieldByIDOrKey(in.Id, key)
	}
	// The request does not say which group this item group belongs to, e.g. an update that only
	// changes values inside an existing group. Field IDs are unique across group schemas, so an ID
	// resolves exactly; a key-only input whose key exists in several groups resolves to one of them.
	// Item.ApplyInput still saves the value to the right group either way; only the tag name to
	// ID conversion depends on this choice.
	for _, gs := range sp.GroupSchemas() {
		if f := gs.FieldByIDOrKey(in.Id, key); f != nil {
			return f
		}
	}
	return nil
}

// inputItemGroups maps each item group set by the request's top-level group field inputs to the
// schema of that field's group, so inputs inside those item groups resolve against the right group.
func inputItemGroups(fields []integrationapi.Field, sp *schema.Package, isMeta bool) map[id.ItemGroupID]*schema.Schema {
	res := map[id.ItemGroupID]*schema.Schema{}
	if isMeta {
		return res
	}
	for _, f := range fields {
		if f.Group != nil {
			continue
		}
		sf := sp.Schema().FieldByIDOrKey(f.Id, id.NewKeyFromPtr(f.Key))
		if sf == nil {
			continue
		}
		fg, ok := schema.FieldGroupFromTypeProperty(sf.TypeProperty())
		if !ok {
			continue
		}
		gs := sp.GroupSchema(fg.Group())
		if gs == nil {
			continue
		}
		for _, igID := range itemGroupIDsFrom(f.Value) {
			res[igID] = gs
		}
	}
	return res
}

// itemGroupIDsFrom reads the item group IDs of a group field input value: one ID, or a list of
// IDs for a multiple group field.
func itemGroupIDsFrom(v any) []id.ItemGroupID {
	var raw []any
	switch vv := v.(type) {
	case string:
		raw = []any{vv}
	case []any:
		raw = vv
	case []string:
		raw = lo.ToAnySlice(vv)
	}
	return lo.FilterMap(raw, func(r any, _ int) (id.ItemGroupID, bool) {
		s, ok := r.(string)
		if !ok {
			return id.ItemGroupID{}, false
		}
		igID, err := id.ItemGroupIDFrom(s)
		return igID, err == nil
	})
}

func appendGroupFieldsDefaultValue(sp *schema.Package, res item.FieldInputList) item.FieldInputList {
	gsflist := sp.Schema().FieldsByType(value.TypeGroup)
	for _, gsf := range gsflist {
		var gID id.GroupID
		gsf.TypeProperty().Match(schema.TypePropertyMatch{
			Group: func(f *schema.FieldGroup) {
				gID = f.Group()
			},
		})
		s := sp.GroupSchema(gID)
		if s == nil {
			continue
		}
		igID := id.NewItemGroupID()
		var v any = igID
		if gsf.Multiple() {
			v = []any{igID}
		}
		res = append(res, item.FieldInput{
			Field: gsf.ID().Ref(),
			Key:   gsf.Key().Ref(),
			Value: v,
			Group: nil,
		})
		res = appendDefaultValues(s, res, igID.Ref())
	}
	return res
}

func appendDefaultValues(s *schema.Schema, res item.FieldInputList, igID *id.ItemGroupID) item.FieldInputList {
	for _, sf := range s.Fields() {
		if sf.DefaultValue() == nil || sf.DefaultValue().Len() == 0 {
			continue
		}

		if res.Has(sf.ID(), igID) {
			continue
		}
		var v any
		v = sf.DefaultValue().Interface()
		if !sf.Multiple() {
			v = sf.DefaultValue().Interface()[0]
		}
		res = append(res, item.FieldInput{
			Field: sf.ID().Ref(),
			Key:   sf.Key().Ref(),
			Value: v,
			Group: igID,
		})
	}
	return res
}

// tagNameToId replaces the tag names in a tag field value with their tag IDs.
// It never fails: anything it can't map (a name not in the field's tag list,
// a value that isn't a string, a value of the wrong shape) is left as it is,
// so ParseValue rejects it with a field validation error instead of a panic.
func tagNameToId(sf *schema.Field, field *integrationapi.Field) {
	var tagList schema.TagList
	sf.TypeProperty().Match(schema.TypePropertyMatch{
		Tag: func(f *schema.FieldTag) {
			tagList = f.Tags()
		},
	})

	toID := func(v any) any {
		name, ok := v.(string)
		if !ok {
			return v
		}
		if t := tagList.FindByName(name); t != nil {
			return t.ID()
		}
		return v
	}

	// JSON arrays decode as []any, never []string.
	if vs, ok := field.Value.([]any); ok {
		field.Value = lo.Map(vs, func(v any, _ int) any { return toID(v) })
		return
	}
	field.Value = toID(field.Value)
}

func fromSort(_ schema.Package, sort integrationapi.SortParam, dir *integrationapi.SortDirParam) *view.Sort {
	if dir == nil {
		dir = lo.ToPtr(integrationapi.SortDirParamAsc)
	}
	d := view.DirectionDesc
	if *dir == integrationapi.SortDirParamAsc {
		d = view.DirectionAsc
	}
	switch sort {
	case integrationapi.SortParamCreatedAt:
		return &view.Sort{
			Field: view.FieldSelector{
				Type: view.FieldTypeCreationDate,
				ID:   nil,
			},
			Direction: d,
		}
	case integrationapi.SortParamUpdatedAt:
		return &view.Sort{
			Field: view.FieldSelector{
				Type: view.FieldTypeModificationDate,
				ID:   nil,
			},
			Direction: d,
		}
	}
	return nil
}

func toProjectSort(sort *integrationapi.SortParam, dir *integrationapi.SortDirParam) *usecasex.Sort {
	reverted := dir == nil || *dir == integrationapi.SortDirParamDesc

	column := "id"
	if sort != nil {
		switch *sort {
		case integrationapi.SortParamCreatedAt:
			column = "id"
		case integrationapi.SortParamUpdatedAt:
			column = "updatedat"
		}
	}

	return &usecasex.Sort{
		Key:      column,
		Reverted: reverted,
	}
}

func toModelSort(sort *integrationapi.SortParam, dir *integrationapi.SortDirParam) *usecasex.Sort {
	reverted := dir == nil || *dir == integrationapi.SortDirParamDesc

	column := "order"
	if sort != nil {
		switch *sort {
		case integrationapi.SortParamCreatedAt:
			column = "id"
		case integrationapi.SortParamUpdatedAt:
			column = "updatedat"
		}
	}

	return &usecasex.Sort{
		Key:      column,
		Reverted: reverted,
	}
}

func toGroupSort(sort *integrationapi.SortParam, dir *integrationapi.SortDirParam) *group.Sort {
	direction := group.DirectionDesc
	if dir != nil && *dir == integrationapi.SortDirParamAsc {
		direction = group.DirectionAsc
	}

	column := group.ColumnCreatedAt
	if sort != nil {
		switch *sort {
		case integrationapi.SortParamCreatedAt:
			column = group.ColumnCreatedAt
		}
	}

	return &group.Sort{
		Column:    column,
		Direction: direction,
	}
}

func fromCondition(_ schema.Package, condition integrationapi.Condition) *view.Condition {
	if condition == (integrationapi.Condition{}) {
		return nil
	}

	result := condition.Into()
	if result == nil {
		return nil
	}

	return result
}

func fromRequestRoles(roles []integrationapi.ProjectRequestRole) ([]workspace.Role, bool) {
	if len(roles) == 0 {
		return nil, true
	}

	result := make([]workspace.Role, 0, len(roles))
	for _, r := range roles {
		role, ok := fromRequestRole(r)
		if !ok {
			return nil, false
		}
		result = append(result, *role)
	}
	return result, true
}

func fromRequestRole(r integrationapi.ProjectRequestRole) (*workspace.Role, bool) {
	switch r {
	case integrationapi.OWNER:
		return new(workspace.RoleOwner), true
	case integrationapi.MAINTAINER:
		return new(workspace.RoleMaintainer), true
	case integrationapi.WRITER:
		return new(workspace.RoleWriter), true
	case integrationapi.READER:
		return new(workspace.RoleReader), true
	default:
		return nil, false
	}
}

func fromProjectVisibility(p integrationapi.AccessibilityVisibility) *project.Visibility {
	switch p {
	case integrationapi.PUBLIC:
		return lo.ToPtr(project.VisibilityPublic)
	case integrationapi.PRIVATE:
		return lo.ToPtr(project.VisibilityPrivate)
	default:
		return nil
	}
}
