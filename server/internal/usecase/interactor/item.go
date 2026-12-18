package interactor

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/event"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/rbac"
	"github.com/reearth/reearth-cms/server/pkg/request"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/reearth/reearthx/log"
	"github.com/reearth/reearthx/rerror"
	"github.com/reearth/reearthx/usecasex"
	"github.com/samber/lo"
)

type Item struct {
	repos       *repo.Container
	gateways    *gateway.Container
	ignoreEvent bool
}

func NewItem(r *repo.Container, g *gateway.Container) *Item {
	return &Item{
		repos:    r,
		gateways: g,
	}
}

func (i Item) authz() gateway.Authorization {
	if i.gateways == nil {
		return nil
	}
	return i.gateways.Authorization
}

// checkPermissions enforces a Cerbos check on the item resource for the workspaces
// owning the given projects. When no project is supplied there is nothing to
// authorize (e.g. an empty result set), so the check is skipped.
func (i Item) checkPermissions(ctx context.Context, action rbac.Action, projectIDs id.ProjectIDList) error {
	if len(projectIDs) == 0 {
		return nil
	}
	projects, err := i.repos.Project.FindByIDs(ctx, projectIDs)
	if err != nil {
		return err
	}
	return doCheckPermission(ctx, i.gateways, rbac.ResourceItem, action, lo.Uniq(projects.Workspaces())...)
}

func (i Item) FindByID(ctx context.Context, itemID id.ItemID, ref *version.Ref, _ *usecase.Operator) (item.Versioned, error) {
	itm, err := i.repos.Item.FindByID(ctx, itemID, ref)
	if err != nil {
		return nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionRead, id.ProjectIDList{itm.Value().Project()}); err != nil {
		return nil, err
	}
	return itm, nil
}

func (i Item) FindPublicByID(ctx context.Context, itemID id.ItemID, _ *usecase.Operator) (item.Versioned, error) {
	return i.repos.Item.FindByID(ctx, itemID, version.Public.Ref())
}

func (i Item) FindPublicByIDs(ctx context.Context, ids id.ItemIDList, _ *usecase.Operator) (item.VersionedList, error) {
	return i.repos.Item.FindByIDs(ctx, ids, version.Public.Ref())
}

func (i Item) FindByIDs(ctx context.Context, ids id.ItemIDList, _ *usecase.Operator) (item.VersionedList, error) {
	items, err := i.repos.Item.FindByIDs(ctx, ids, nil)
	if err != nil {
		return nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionList, items.Projects()); err != nil {
		return nil, err
	}
	return items, nil
}

func (i Item) ItemStatus(ctx context.Context, itemsIds id.ItemIDList, _ *usecase.Operator) (map[id.ItemID]item.Status, error) {
	requests, err := i.repos.Request.FindByItems(ctx, itemsIds, nil)
	if err != nil {
		return nil, err
	}
	items, err := i.repos.Item.FindAllVersionsByIDs(ctx, itemsIds)
	if err != nil {
		return nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionList, items.Projects()); err != nil {
		return nil, err
	}
	res := map[id.ItemID]item.Status{}
	for _, itemId := range itemsIds {
		s := item.StatusDraft
		latest, _ := lo.Find(items, func(v item.Versioned) bool {
			return v.Value().ID() == itemId && v.Refs().Has(version.Latest)
		})
		hasPublicVersion := lo.ContainsBy(items, func(v item.Versioned) bool {
			return v.Value().ID() == itemId && v.Refs().Has(version.Public)
		})
		if hasPublicVersion {
			s = s.Wrap(item.StatusPublic)
		}
		hasApprovedRequest, hasWaitingRequest := false, false
		for _, r := range requests {
			if !r.Items().IDs().Has(itemId) {
				continue
			}
			switch r.State() {
			case request.StateApproved:
				hasApprovedRequest = true
			case request.StateWaiting:
				hasWaitingRequest = true
			}
			if hasApprovedRequest && hasWaitingRequest {
				break
			}
		}

		if hasPublicVersion && !latest.Refs().Has(version.Public) {
			s = s.Wrap(item.StatusChanged)
		}
		if hasWaitingRequest {
			s = s.Wrap(item.StatusReview)
		}
		res[itemId] = s
	}
	return res, nil
}

func (i Item) FindPublicByModel(ctx context.Context, modelID id.ModelID, p *usecasex.Pagination, _ *usecase.Operator) (item.List, *usecasex.PageInfo, error) {
	items, pi, err := i.repos.Item.FindByModel(ctx, modelID, version.Public.Ref(), nil, p)
	if err != nil {
		return nil, nil, err
	}

	return items.Unwrap(), pi, nil
}

func (i Item) FindBySchema(ctx context.Context, schemaID id.SchemaID, ref *version.Ref, sort *usecasex.Sort, p *usecasex.Pagination, _ *usecase.Operator) (item.VersionedList, *usecasex.PageInfo, error) {
	items, pi, err := i.repos.Item.FindBySchema(ctx, schemaID, ref, sort, p)
	if err != nil {
		return nil, nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionList, items.Projects()); err != nil {
		return nil, nil, err
	}
	return items, pi, nil
}

func (i Item) FindByAssets(ctx context.Context, list id.AssetIDList, _ *usecase.Operator) (map[id.AssetID]item.VersionedList, error) {
	itms, err := i.repos.Item.FindByAssets(ctx, list, nil)
	if err != nil {
		return nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionList, itms.Projects()); err != nil {
		return nil, err
	}
	res := map[id.AssetID]item.VersionedList{}
	for _, aid := range list {
		for _, itm := range itms {
			if itm.Value().AssetIDs().Has(aid) && !slices.Contains(res[aid], itm) {
				res[aid] = append(res[aid], itm)
			}
		}
	}
	return res, nil
}

func (i Item) FindVersionByID(ctx context.Context, itemID id.ItemID, ver version.VersionOrRef, _ *usecase.Operator) (item.Versioned, error) {
	itm, err := i.repos.Item.FindVersionByID(ctx, itemID, ver)
	if err != nil {
		return nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionRead, id.ProjectIDList{itm.Value().Project()}); err != nil {
		return nil, err
	}
	return itm, nil
}

func (i Item) FindAllVersionsByID(ctx context.Context, itemID id.ItemID, _ *usecase.Operator) (item.VersionedList, error) {
	items, err := i.repos.Item.FindAllVersionsByID(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionRead, items.Projects()); err != nil {
		return nil, err
	}
	return items, nil
}

func (i Item) Search(ctx context.Context, sp schema.Package, q *item.Query, p *usecasex.Pagination, _ *usecase.Operator) (item.VersionedList, *usecasex.PageInfo, error) {
	items, pi, err := i.repos.Item.Search(ctx, sp, q, p)
	if err != nil {
		return nil, nil, err
	}
	if err := i.checkPermissions(ctx, rbac.ActionList, items.Projects()); err != nil {
		return nil, nil, err
	}
	return items, pi, nil
}

func (i Item) IsItemReferenced(ctx context.Context, itemID id.ItemID, correspondingFieldID id.FieldID, _ *usecase.Operator) (bool, error) {
	itm, err := i.repos.Item.FindByID(ctx, itemID, nil)
	if err != nil {
		return false, err
	}

	if err := i.checkPermissions(ctx, rbac.ActionRead, id.ProjectIDList{itm.Value().Project()}); err != nil {
		return false, err
	}

	s, err := i.repos.Schema.FindByID(ctx, itm.Value().Schema())
	if err != nil {
		return false, err
	}

	if itm == nil || s == nil {
		return false, nil
	}

	for _, f := range s.FieldsByType(value.TypeReference) {
		fr, ok := schema.FieldReferenceFromTypeProperty(f.TypeProperty())
		if !ok {
			continue
		}
		if fr.CorrespondingFieldID() != nil && *fr.CorrespondingFieldID() == correspondingFieldID {
			itmf := itm.Value().Field(f.ID())
			if itmf == nil {
				continue
			}
			vr, ok := itmf.Value().First().ValueReference()
			if ok && !vr.IsEmpty() {
				return true, nil
			}
		}
	}

	return false, nil
}

func (i Item) Create(ctx context.Context, param interfaces.CreateItemParam, operator *usecase.Operator) (item.Versioned, error) {
	if operator.AcOperator.User == nil && operator.Integration == nil && !operator.Anonymous {
		return nil, interfaces.ErrInvalidOperator
	}

	sp, err := NewSchema(i.repos, i.gateways).FindByModel(ctx, param.ModelID, operator)
	if err != nil {
		return nil, err
	}
	var s *schema.Schema
	if ms := sp.Schema(); ms != nil && ms.ID() == param.SchemaID {
		s = ms
	} else if mms := sp.MetaSchema(); mms != nil && mms.ID() == param.SchemaID {
		s = mms
	}
	if s == nil {
		return nil, rerror.ErrNotFound
	}

	return Run1(ctx, operator, i.repos,
		Usecase().
			WithPermission(i.authz(), rbac.ResourceItem, rbac.ActionCreate, s.Workspace()).
			Transaction(),
		func(ctx context.Context) (item.Versioned, error) {
			m, err := i.repos.Model.FindByID(ctx, param.ModelID)
			if err != nil {
				return nil, err
			}
			//if m.Schema() != param.SchemaID {
			//	return nil, interfaces.ErrInvalidSchema
			//}

			if !operator.Anonymous && !operator.IsWritableWorkspace(s.Workspace()) {
				return nil, interfaces.ErrOperationDenied
			}

			isMetadata := m.Metadata() != nil && param.SchemaID == *m.Metadata()

			ib := item.New().
				ForSchemaPackage(sp).
				NewID().
				Schema(s.ID()).
				IsMetadata(isMetadata).
				Project(s.Project()).
				Model(m.ID()).
				AttachDefault()

			if operator.AcOperator.User != nil {
				ib = ib.User(*operator.AcOperator.User)
			}
			if operator.Integration != nil {
				ib = ib.Integration(*operator.Integration)
			}
			if operator.Anonymous {
				ib = ib.Anonymous(true)
			}

			var mi item.Versioned
			if param.MetadataID != nil {
				mi, err = i.repos.Item.FindByID(ctx, *param.MetadataID, nil)
				if err != nil {
					return nil, err
				}
				if m.Metadata() == nil || *m.Metadata() != mi.Value().Schema() {
					return nil, interfaces.ErrMetadataMismatch
				}
				ib = ib.MetadataItem(param.MetadataID)
			}

			it, err := ib.Build()
			if err != nil {
				return nil, err
			}

			_, fieldErrs, err := it.ApplyInput(param.Fields, sp)
			if err != nil {
				return nil, err
			}
			// default values are checked for uniqueness too, so all the item's fields are passed
			uniqueErrs, err := i.uniqueFieldErrors(ctx, it.Fields(), sp, m.ID(), nil, fieldErrs.Keys())
			if err != nil {
				return nil, err
			}
			refErrs, err := i.referenceFieldErrors(ctx, it.Fields(), param.Fields, sp, nil, fieldErrs.Keys())
			if err != nil {
				return nil, err
			}
			if errs := slices.Concat(fieldErrs, uniqueErrs, refErrs); !errs.Empty() {
				return nil, errs
			}

			if err = i.handleReferenceFields(ctx, *s, it, item.Fields{}); err != nil {
				return nil, err
			}

			if operator.Anonymous {
				if err := i.repos.Item.SaveDraft(ctx, it); err != nil {
					return nil, err
				}
			} else if err := i.repos.Item.Save(ctx, it); err != nil {
				return nil, err
			}

			if mi != nil {
				mi.Value().SetOriginalItem(it.ID())
				if operator.Anonymous {
					if err := i.repos.Item.SaveDraft(ctx, mi.Value()); err != nil {
						return nil, err
					}
				} else if err := i.repos.Item.Save(ctx, mi.Value()); err != nil {
					return nil, err
				}
			}

			vi, err := i.repos.Item.FindByID(ctx, it.ID(), nil)
			if err != nil {
				return nil, err
			}

			if isMetadata {
				return vi, nil
			}

			refItems, err := i.getReferencedItems(ctx, vi.Value(), *sp)
			if err != nil {
				return nil, err
			}

			prj, err := i.repos.Project.FindByID(ctx, s.Project())
			if err != nil {
				return nil, err
			}

			if err := i.event(ctx, Event{
				Project:   prj,
				Workspace: s.Workspace(),
				Type:      event.ItemCreate,
				Object:    vi,
				WebhookObject: item.ItemModelSchema{
					Item:            vi.Value(),
					Model:           m,
					Schema:          s,
					GroupSchemas:    sp.GroupSchemas(),
					ReferencedItems: refItems,
				},
				Operator: operator.Operator(),
			}); err != nil {
				return nil, err
			}

			return vi, nil
		})
}

func (i Item) LastModifiedByModel(ctx context.Context, model id.ModelID, _ *usecase.Operator) (time.Time, error) {
	return i.repos.Item.LastModifiedByModel(ctx, model)
}

func (i Item) Update(ctx context.Context, param interfaces.UpdateItemParam, operator *usecase.Operator) (item.Versioned, error) {
	if operator.AcOperator.User == nil && operator.Integration == nil {
		return nil, interfaces.ErrInvalidOperator
	}
	if len(param.Fields) == 0 {
		return nil, interfaces.ErrItemFieldRequired
	}

	target, err := i.repos.Item.FindByID(ctx, param.ItemID, nil)
	if err != nil {
		return nil, err
	}
	wid, err := workspaceIDForProject(ctx, i.repos, target.Value().Project())
	if err != nil {
		return nil, err
	}

	return Run1(ctx, operator, i.repos,
		Usecase().
			WithPermission(i.authz(), rbac.ResourceItem, rbac.ActionUpdate, wid).
			Transaction(),
		func(ctx context.Context) (item.Versioned, error) {
			itm, err := i.repos.Item.FindByID(ctx, param.ItemID, nil)
			if err != nil {
				return nil, err
			}
			itv := itm.Value()
			if !operator.CanUpdate(itv) {
				return nil, interfaces.ErrOperationDenied
			}

			m, err := i.repos.Model.FindByID(ctx, itv.Model())
			if err != nil {
				return nil, err
			}

			if param.Version != nil && itm.Version() != *param.Version {
				return nil, interfaces.ErrItemConflicted
			}

			sp, err := NewSchema(i.repos, i.gateways).FindByModel(ctx, m.ID(), operator)
			if err != nil {
				return nil, err
			}
			s := sp.SchemaByID(itv.Schema())
			if s == nil {
				return nil, rerror.ErrNotFound
			}

			oldItem := itv.Clone()
			oldFields := itv.Fields()

			changed, fieldErrs, err := itv.ApplyInput(param.Fields, sp)
			if err != nil {
				return nil, err
			}
			// only the fields sent in the request are checked for uniqueness; stored values are not re-checked
			uniqueErrs, err := i.uniqueFieldErrors(ctx, changed, sp, itv.Model(), oldItem, fieldErrs.Keys())
			if err != nil {
				return nil, err
			}
			refErrs, err := i.referenceFieldErrors(ctx, changed, param.Fields, sp, oldItem, fieldErrs.Keys())
			if err != nil {
				return nil, err
			}
			if errs := slices.Concat(fieldErrs, uniqueErrs, refErrs); !errs.Empty() {
				return nil, errs
			}

			if operator.AcOperator.User != nil {
				itv.SetUpdatedByUser(*operator.AcOperator.User)
			} else if operator.Integration != nil {
				itv.SetUpdatedByIntegration(*operator.Integration)
			}

			var mi item.Versioned
			if param.MetadataID != nil {
				mi, err = i.repos.Item.FindByID(ctx, *param.MetadataID, nil)
				if err != nil {
					return nil, err
				}
				if m.Metadata() == nil || *m.Metadata() != mi.Value().Schema() {
					return nil, interfaces.ErrMetadataMismatch
				}
				itv.SetMetadataItem(*param.MetadataID)
				if mi.Value().OriginalItem() == nil {
					mi.Value().SetOriginalItem(itv.ID())
					if err = i.repos.Item.Save(ctx, mi.Value()); err != nil {
						return nil, err
					}
				}
			}

			if err := i.repos.Item.Save(ctx, itv); err != nil {
				return nil, err
			}

			// re-fetch item so the new version is returned
			itm, err = i.repos.Item.FindByID(ctx, param.ItemID, nil)
			if err != nil {
				return nil, err
			}

			if err = i.handleReferenceFields(ctx, *s, itm.Value(), oldFields); err != nil {
				return nil, err
			}

			refItems, err := i.getReferencedItems(ctx, itm.Value(), *sp)
			if err != nil {
				return nil, err
			}

			prj, err := i.repos.Project.FindByID(ctx, s.Project())
			if err != nil {
				return nil, err
			}

			if err := i.event(ctx, Event{
				Project:   prj,
				Workspace: s.Workspace(),
				Type:      event.ItemUpdate,
				Object:    itm,
				WebhookObject: item.ItemModelSchema{
					Item:            itv,
					Model:           m,
					Schema:          s,
					GroupSchemas:    sp.GroupSchemas(),
					ReferencedItems: refItems,
					Changes:         item.CompareFields(itv.Fields(), oldFields),
				},
				Operator: operator.Operator(),
			}); err != nil {
				return nil, err
			}

			return itm, nil
		})
}

func (i Item) Delete(ctx context.Context, itemID id.ItemID, sp schema.Package, operator *usecase.Operator) error {
	_, err := i.BatchDelete(ctx, []id.ItemID{itemID}, sp, operator)
	if errors.Is(err, interfaces.ErrPartialNotFound) {
		return rerror.ErrNotFound
	}
	return err
}

func (i Item) Unpublish(ctx context.Context, itemIDs id.ItemIDList, operator *usecase.Operator) (item.VersionedList, error) {
	if operator.AcOperator.User == nil && operator.Integration == nil {
		return nil, interfaces.ErrInvalidOperator
	}
	if len(itemIDs) == 0 {
		return nil, interfaces.ErrItemMissing
	}

	var events []Event
	items, err := Run1(ctx, operator, i.repos, Usecase().Transaction(), func(ctx context.Context) (item.VersionedList, error) {
		items, err := i.repos.Item.FindByIDs(ctx, itemIDs, nil)
		if err != nil {
			return nil, err
		}

		// check all items were found
		if len(items) != len(itemIDs) {
			return nil, interfaces.ErrItemMissing
		}

		// check all items on the same models
		s := lo.CountBy(items, func(itm item.Versioned) bool {
			return itm.Value().Model() == items[0].Value().Model()
		})
		if s != len(items) {
			return nil, interfaces.ErrItemsShouldBeOnSameModel
		}

		m, err := i.repos.Model.FindByID(ctx, items[0].Value().Model())
		if err != nil {
			return nil, err
		}

		prj, err := i.repos.Project.FindByID(ctx, m.Project())
		if err != nil {
			return nil, err
		}

		sch, err := i.repos.Schema.FindByID(ctx, m.Schema())
		if err != nil {
			return nil, err
		}

		if err := doCheckPermission(ctx, i.gateways, rbac.ResourceItem, rbac.ActionUnpublish, prj.Workspace()); err != nil {
			return nil, err
		}

		if !operator.IsWritableWorkspace(prj.Workspace()) {
			return nil, interfaces.ErrInvalidOperator
		}

		// only items with a public version change; the others are already unpublished
		published, err := i.repos.Item.FindByIDs(ctx, itemIDs, version.Public.Ref())
		if err != nil {
			return nil, err
		}
		changedIDs := published.Unwrap().IDs()

		// remove public ref from the changed items in a single write
		if err := i.repos.Item.BulkUpdateRef(ctx, changedIDs, version.Public, nil); err != nil {
			return nil, err
		}

		updated, err := i.repos.Item.FindByIDs(ctx, itemIDs, nil)
		if err != nil {
			return nil, err
		}

		changed := lo.Filter(updated, func(itm item.Versioned, _ int) bool {
			return changedIDs.Has(itm.Value().ID())
		})
		if len(changed) == 0 {
			return updated, nil
		}

		// resolve all referenced items across the whole batch in one query
		sp, err := NewSchema(i.repos, i.gateways).FindByModel(ctx, m.ID(), operator)
		if err != nil {
			return nil, err
		}
		refItemsByID, err := i.batchReferencedItems(ctx, changed, *sp)
		if err != nil {
			return nil, err
		}

		events = make([]Event, 0, len(changed))
		for _, itm := range changed {
			events = append(events, Event{
				Project:   prj,
				Workspace: prj.Workspace(),
				Type:      event.ItemUnpublish,
				Object:    itm,
				WebhookObject: item.ItemModelSchema{
					Item:            itm.Value(),
					Model:           m,
					Schema:          sch,
					ReferencedItems: refItemsByID[itm.Value().ID()],
				},
				Operator: operator.Operator(),
			})
		}

		return updated, nil
	})
	if err != nil {
		return nil, err
	}

	// dispatch events/webhooks outside the transaction; the unpublish is already committed,
	// so a dispatch failure is logged instead of failing the request
	if len(events) > 0 {
		if err := i.events(ctx, events); err != nil {
			log.Errorfc(ctx, "item.Unpublish: failed to dispatch events: %v", err)
		}
	}

	return items, nil
}

func (i Item) Publish(ctx context.Context, itemIDs id.ItemIDList, operator *usecase.Operator) (item.VersionedList, error) {
	if operator.AcOperator.User == nil && operator.Integration == nil {
		return nil, interfaces.ErrInvalidOperator
	}

	var events []Event
	updated, err := Run1(ctx, operator, i.repos, Usecase().Transaction(), func(ctx context.Context) (item.VersionedList, error) {
		items, err := i.repos.Item.FindByIDs(ctx, itemIDs, nil)
		if err != nil {
			return nil, err
		}

		// check all items were found
		if len(items) == 0 || len(items) != len(itemIDs) {
			return nil, interfaces.ErrItemMissing
		}

		m, err := i.repos.Model.FindByID(ctx, items[0].Value().Model())
		if err != nil {
			return nil, err
		}

		prj, err := i.repos.Project.FindByID(ctx, m.Project())
		if err != nil {
			return nil, err
		}

		// permissions are checked on one workspace below, so every item must belong to it
		pids := items.Unwrap().Projects()
		projects, err := i.repos.Project.FindByIDs(ctx, pids)
		if err != nil {
			return nil, err
		}
		if len(projects) != len(pids) {
			return nil, interfaces.ErrItemMissing
		}
		if len(lo.Uniq(append(projects.Workspaces(), prj.Workspace()))) != 1 {
			return nil, interfaces.ErrItemsShouldBeOnSameWorkspace
		}

		sch, err := i.repos.Schema.FindByID(ctx, m.Schema())
		if err != nil {
			return nil, err
		}

		if err := doCheckPermission(ctx, i.gateways, rbac.ResourceItem, rbac.ActionPublish, prj.Workspace()); err != nil {
			return nil, err
		}

		if !operator.IsWritableWorkspace(prj.Workspace()) {
			return nil, interfaces.ErrInvalidOperator
		}

		// only items whose latest version is not public change; the others are already published
		changedIDs := id.ItemIDList(lo.FilterMap(items, func(itm item.Versioned, _ int) (id.ItemID, bool) {
			return itm.Value().ID(), !itm.Refs().Has(version.Public)
		}))

		// add public ref to the changed items in a single write
		if err := i.repos.Item.BulkUpdateRef(ctx, changedIDs, version.Public, version.Latest.OrVersion().Ref()); err != nil {
			return nil, err
		}

		updated, err := i.repos.Item.FindByIDs(ctx, itemIDs, nil)
		if err != nil {
			return nil, err
		}

		changed := lo.Filter(updated, func(itm item.Versioned, _ int) bool {
			return changedIDs.Has(itm.Value().ID())
		})
		if len(changed) == 0 {
			return updated, nil
		}

		// resolve all referenced items across the whole batch in one query
		sp, err := NewSchema(i.repos, i.gateways).FindByModel(ctx, m.ID(), operator)
		if err != nil {
			return nil, err
		}
		refItemsByID, err := i.batchReferencedItems(ctx, changed, *sp)
		if err != nil {
			return nil, err
		}

		events = make([]Event, 0, len(changed))
		for _, itm := range changed {
			events = append(events, Event{
				Project:   prj,
				Workspace: prj.Workspace(),
				Type:      event.ItemPublish,
				Object:    itm,
				WebhookObject: item.ItemModelSchema{
					Item:            itm.Value(),
					Model:           m,
					Schema:          sch,
					ReferencedItems: refItemsByID[itm.Value().ID()],
				},
				Operator: operator.Operator(),
			})
		}

		return updated, nil
	})
	if err != nil {
		return nil, err
	}

	// dispatch events/webhooks outside the transaction; the publish is already committed,
	// so a dispatch failure is logged instead of failing the request
	if len(events) > 0 {
		if err := i.events(ctx, events); err != nil {
			log.Errorfc(ctx, "item.Publish: failed to dispatch events: %v", err)
		}
	}

	return updated, nil
}

// uniqueFieldErrors reports every unique field in fields whose value is already used by another item of the model.
// itm is the item being updated (nil on create): its own values and unchanged values are not reported.
// Fields in skip already have an error and are not checked.
func (i Item) uniqueFieldErrors(ctx context.Context, fields item.Fields, sp *schema.Package, mid id.ModelID, itm *item.Item, skip schema.FieldKeySet) (schema.FieldValidationErrors, error) {
	var errs schema.FieldValidationErrors
	for _, f := range fields {
		if skip.Has(f.FieldID(), f.ItemGroup()) {
			continue
		}

		sf := sp.Field(f.FieldID())
		if sf == nil || !sf.Unique() || f.Value().IsEmpty() {
			continue
		}

		if itm != nil {
			oldF := itm.Field(f.FieldID())
			if f.ItemGroup() != nil {
				oldF = itm.FieldByItemGroupAndID(f.FieldID(), *f.ItemGroup())
			}
			if oldF != nil && f.Value().Equal(oldF.Value()) {
				continue
			}
		}

		exists, err := i.repos.Item.FindByModelAndValue(ctx, mid, []repo.FieldAndValue{{Field: f.FieldID(), Value: f.Value()}}, nil)
		if err != nil {
			return nil, err
		}

		duplicated := lo.ContainsBy(exists, func(e item.Versioned) bool {
			return itm == nil || e.Value().ID() != itm.ID()
		})
		if duplicated {
			errs = append(errs, sf.ValidationError(interfaces.ErrDuplicatedItemValue, schema.FieldValidationCodeUnique).WithGroup(f.ItemGroup()))
		}
	}
	return errs, nil
}

// referenceFieldErrors reports every reference field in fields whose value is not an item of the field's target model,
// including references to items that don't exist and to metadata items of the target model.
// itm is the item being updated (nil on create): a referenced item that the same field (in the same group instance)
// already stores is not reported, so a bad reference stored before this check existed doesn't block saving the item.
// Fields in skip already have an error and are not checked.
// inputs are the field inputs the fields were parsed from, used to report the index of a value as it was sent.
func (i Item) referenceFieldErrors(ctx context.Context, fields item.Fields, inputs item.FieldInputList, sp *schema.Package, itm *item.Item, skip schema.FieldKeySet) (schema.FieldValidationErrors, error) {
	type reference struct {
		field  *item.Field
		sf     *schema.Field
		target id.ModelID
		item   id.ItemID
		index  int
	}

	var refs []reference
	for _, f := range fields {
		if skip.Has(f.FieldID(), f.ItemGroup()) {
			continue
		}
		sf := sp.Field(f.FieldID())
		if sf == nil {
			continue
		}
		fr, ok := schema.FieldReferenceFromTypeProperty(sf.TypeProperty())
		if !ok {
			continue
		}
		stored := storedReferences(itm, f)
		inputIdx := inputIndexes(inputs, sf, f.ItemGroup())
		for idx, v := range f.Value().Values() {
			iid, ok := v.ValueReference()
			if !ok || iid.IsEmpty() || stored.Has(iid) {
				continue
			}
			if idx < len(inputIdx) {
				idx = inputIdx[idx]
			}
			refs = append(refs, reference{field: f, sf: sf, target: fr.Model(), item: iid, index: idx})
		}
	}
	if len(refs) == 0 {
		return nil, nil
	}

	ids := lo.Uniq(lo.Map(refs, func(r reference, _ int) id.ItemID { return r.item }))
	found, err := i.repos.Item.FindByIDs(ctx, ids, nil)
	if err != nil {
		return nil, err
	}
	models := make(map[id.ItemID]id.ModelID, len(found))
	for _, v := range found {
		// a metadata item has its model's ID but isn't a content item of it
		if v.Value().IsMetadata() {
			continue
		}
		models[v.Value().ID()] = v.Value().Model()
	}

	var errs schema.FieldValidationErrors
	for _, r := range refs {
		if m, ok := models[r.item]; ok && m == r.target {
			continue
		}
		e := r.sf.ValidationError(interfaces.ErrInvalidReference, schema.FieldValidationCodeInvalidReference).WithGroup(r.field.ItemGroup())
		if r.sf.Multiple() {
			e = e.WithIndex(r.index)
		}
		errs = append(errs, e)
	}
	return errs, nil
}

// storedReferences returns the items that the field of itm matching f (in the same group instance) references.
func storedReferences(itm *item.Item, f *item.Field) id.ItemIDList {
	if itm == nil {
		return nil
	}
	oldF := itm.Field(f.FieldID())
	if f.ItemGroup() != nil {
		oldF = itm.FieldByItemGroupAndID(f.FieldID(), *f.ItemGroup())
	}
	if oldF == nil {
		return nil
	}
	return lo.FilterMap(oldF.Value().Values(), func(v *value.Value, _ int) (id.ItemID, bool) {
		return v.ValueReference()
	})
}

// inputIndexes returns, for each value parsed from the input sent for sf, that value's position in the input.
// Parsing drops nulls and invalid values the same way schema.Field.ParseValue does, so the positions can differ.
// It returns nil when no list was sent for sf, and the value indexes are then used as they are.
func inputIndexes(inputs item.FieldInputList, sf *schema.Field, group *id.ItemGroupID) []int {
	in, ok := lo.Find(inputs, func(in item.FieldInput) bool {
		if lo.FromPtr(in.Group) != lo.FromPtr(group) {
			return false
		}
		return in.Field != nil && *in.Field == sf.ID() || in.Key != nil && in.Key.IsValid() && *in.Key == sf.Key()
	})
	if !ok {
		return nil
	}
	raw, ok := in.Value.([]any)
	if !ok {
		return nil
	}
	_, kept, _ := value.NewMultipleStrict(sf.Type(), raw)
	return kept
}

func (i Item) handleReferenceFields(ctx context.Context, s schema.Schema, itm *item.Item, oldFields item.Fields) error {
	for _, sf := range s.FieldsByType(value.TypeReference) {
		newF := itm.Field(sf.ID())
		oldF := oldFields.Field(sf.ID())

		if err := i.handleReferenceField(ctx, *sf, itm.ID(), newF, oldF); err != nil {
			return err
		}
	}
	return nil
}

func (i Item) handleReferenceField(ctx context.Context, sf schema.Field, iID item.ID, newF, oldF *item.Field) error {
	fr, ok := schema.FieldReferenceFromTypeProperty(sf.TypeProperty())
	if !ok || !fr.IsTwoWay() || newF.Value().Equal(oldF.Value()) {
		return nil
	}

	items, err := i.getItemCorrespondingItems(ctx, *fr, newF, oldF)
	if err != nil {
		return err
	}

	for _, cItm := range items {
		cItm.ClearField(sf.ID())
		if fr.CorrespondingFieldID() != nil {
			cItm.ClearField(*fr.CorrespondingFieldID())
		}
		if err := i.repos.Item.Save(ctx, cItm); err != nil {
			return err
		}
	}

	refItmId, ok := newF.Value().First().ValueReference()
	if !ok || refItmId.IsEmpty() {
		return nil
	}
	refItm, _ := items.Item(refItmId)
	refItm.SetReference(*fr.CorrespondingFieldID(), iID)
	if err := i.repos.Item.Save(ctx, refItm); err != nil {
		return err
	}
	return nil
}

func (i Item) getItemCorrespondingItems(ctx context.Context, fr schema.FieldReference, newF, oldF *item.Field) (item.List, error) {
	var ci = make([]*item.Item, 0)

	oldRefId, _ := oldF.Value().First().ValueReference()
	if !oldRefId.IsEmpty() {
		oldRefItm, err := i.repos.Item.FindByID(ctx, oldRefId, nil)
		if err != nil && !errors.Is(err, rerror.ErrNotFound) {
			return nil, err
		}
		if err == nil {
			ci = append(ci, oldRefItm.Value())
		}
	}

	newRefId, _ := newF.Value().First().ValueReference()
	// if there is no change in reference field or if the field is cleared then there is no more corresponding item
	if newRefId == oldRefId || newRefId.IsEmpty() {
		return ci, nil
	}

	newRefItm, err := i.repos.Item.FindByID(ctx, newRefId, nil)
	if err != nil {
		return nil, err
	}
	ci = append(ci, newRefItm.Value())

	// if the new referenced item has reference item get it
	newRefRefF := newRefItm.Value().Field(*fr.CorrespondingFieldID())
	newRefRefId, _ := newRefRefF.Value().First().ValueReference()
	if !newRefRefId.IsEmpty() {
		newRefRefItm, err := i.repos.Item.FindByID(ctx, newRefRefId, nil)
		if err != nil && !errors.Is(err, rerror.ErrNotFound) {
			return nil, err
		}
		if err == nil {
			ci = append(ci, newRefRefItm.Value())
		}
	}
	return ci, nil
}

func (i Item) event(ctx context.Context, e Event) error {
	return i.events(ctx, []Event{e})
}

func (i Item) events(ctx context.Context, e []Event) error {
	if i.ignoreEvent {
		return nil
	}

	_, err := createEvents(ctx, i.repos, i.gateways, e)
	return err
}

func (i Item) getReferencedItems(ctx context.Context, itm *item.Item, sp schema.Package) (item.VersionedList, error) {
	return i.repos.Item.FindByIDs(ctx, itm.RefItemsIDs(sp), nil)
}

// batchReferencedItems resolves the referenced items for every item in the list
// using a single FindByIDs call, and returns a map keyed by the owning item id
// so each item only gets the items it actually references.
func (i Item) batchReferencedItems(ctx context.Context, items item.VersionedList, sp schema.Package) (map[id.ItemID]item.VersionedList, error) {
	list := items.Unwrap()

	refs, err := i.repos.Item.FindByIDs(ctx, list.RefItemsIDs(sp), nil)
	if err != nil {
		return nil, err
	}

	byID := refs.ToMap()
	result := lo.SliceToMap(list, func(itm *item.Item) (id.ItemID, item.VersionedList) {
		return itm.ID(), lo.FilterMap(itm.RefItemsIDs(sp), func(rid id.ItemID, _ int) (item.Versioned, bool) {
			r, ok := byID[rid]
			return r, ok
		})
	})
	return result, nil
}

func refFields(s schema.Schema, refSchemaID schema.ID) item.FieldIDList {
	return lo.FilterMap(s.FieldsByType(value.TypeReference), func(refField *schema.Field, _ int) (item.FieldID, bool) {
		var rf *schema.FieldReference
		refField.TypeProperty().Match(schema.TypePropertyMatch{
			Reference: func(f *schema.FieldReference) {
				rf = f
			},
		})
		if rf == nil || rf.Schema() != refSchemaID {
			return item.FieldID{}, false
		}
		return refField.ID(), true
	})
}

func (i Item) handleRelatedReferenceFields(ctx context.Context, itemIDs id.ItemIDList, sp schema.Package) error {
	if len(itemIDs) == 0 {
		return nil
	}

	p := usecasex.CursorPagination{First: new(int64(100))}.Wrap()
	for {
		models, pageInfo, err := i.repos.Model.FindByProject(ctx, sp.Schema().Project(), p)
		if err != nil {
			return err
		}

		sIDs := lo.Map(models, func(m *model.Model, _ int) id.SchemaID {
			return m.Schema()
		})

		schemas, err := i.repos.Schema.FindByIDs(ctx, sIDs)
		if err != nil {
			return err
		}

		for _, s := range schemas {
			if !s.ReferencedSchemas().Has(sp.Schema().ID()) {
				continue
			}
			m, ok := lo.Find(models, func(m *model.Model) bool {
				return m.Schema() == s.ID()
			})
			if !ok {
				return rerror.ErrInternalBy(fmt.Errorf("model not found for schema %s", s.ID()))
			}
			refFields(*s, sp.Schema().ID())
			err = i.clearRelatedReferenceFields(ctx, m.ID(), s, refFields(*s, sp.Schema().ID()), itemIDs)
			if err != nil {
				return err
			}
		}

		if !pageInfo.HasNextPage {
			break
		}
		p = usecasex.CursorPagination{First: new(int64(100)), After: pageInfo.EndCursor}.Wrap()
	}

	return nil
}

func (i Item) clearRelatedReferenceFields(ctx context.Context, modelID id.ModelID, _ *schema.Schema, refFieldIDs item.FieldIDList, itemIDs id.ItemIDList) error {
	if len(itemIDs) == 0 || len(refFieldIDs) == 0 {
		return nil
	}

	// loop through itemIDs in batches to avoid large queries
	batchSize := 100
	for start := 0; start < len(itemIDs); start += batchSize {
		end := min(start+batchSize, len(itemIDs))
		batchIDs := itemIDs[start:end]

		filter := lo.FlatMap(batchIDs, func(id id.ItemID, _ int) []repo.FieldAndValue {
			return lo.Map(refFieldIDs, func(fieldID item.FieldID, _ int) repo.FieldAndValue {
				return repo.FieldAndValue{
					Field: fieldID,
					Value: value.NewMultiple(value.TypeReference, []any{id}),
				}
			})
		})

		ivl, err := i.repos.Item.FindByModelAndValue(ctx, modelID, filter, nil)
		if err != nil {
			return err
		}

		updates := lo.FilterMap(ivl.Unwrap(), func(itm *item.Item, _ int) (*item.Item, bool) {
			updated := false
			for _, refFieldID := range refFieldIDs {
				updated = itm.ClearReference(refFieldID, itemIDs) || updated
			}
			return itm, updated
		})

		if err := i.repos.Item.SaveAll(ctx, updates); err != nil {
			return err
		}
	}

	return nil
}

func (i Item) BatchDelete(ctx context.Context, iIDs id.ItemIDList, sp schema.Package, operator *usecase.Operator) (result id.ItemIDList, err error) {
	if !operator.IsUserOrIntegration() {
		return nil, interfaces.ErrInvalidOperator
	}

	if len(iIDs) == 0 {
		return nil, interfaces.ErrEmptyIDsList
	}

	return Run1(ctx, operator, i.repos, Usecase().Transaction(), func(ctx context.Context) (id.ItemIDList, error) {
		vList, err := i.repos.Item.FindByIDs(ctx, iIDs, nil)
		if err != nil {
			return nil, err
		}

		if len(iIDs) != len(vList) {
			if len(vList) == 0 {
				return nil, rerror.ErrNotFound
			}
			return nil, interfaces.ErrPartialNotFound
		}

		iList := vList.Unwrap()

		if err := i.checkPermissions(ctx, rbac.ActionDelete, iList.Projects()); err != nil {
			return nil, err
		}

		// check permissions and all items are related to the same model
		for _, itm := range iList {
			if itm == nil {
				continue
			}
			if itm.Model() != iList[0].Model() {
				return nil, interfaces.ErrItemsShouldBeOnSameModel
			}
			if !operator.CanUpdate(itm) {
				return nil, interfaces.ErrOperationDenied
			}
		}

		if err := i.handleRelatedReferenceFields(ctx, iList.IDs(), sp); err != nil {
			return nil, err
		}

		err = i.repos.Item.BatchRemove(ctx, iList.MetadataIDs())
		if err != nil {
			return nil, err
		}

		err = i.repos.Item.BatchRemove(ctx, iIDs)
		if err != nil {
			return nil, err
		}

		if threadIDs := iList.ThreadIDs(); len(threadIDs) > 0 {
			if err := i.repos.Thread.RemoveByIDs(ctx, threadIDs); err != nil {
				return nil, err
			}
		}

		return iIDs, nil
	})
}
