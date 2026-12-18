package integration

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"io"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/pkg/exporters"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/schema"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/asset"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/integrationapi"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/reearth/reearthx/log"
	"github.com/reearth/reearthx/rerror"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
)

func (s *Server) ItemFilter(ctx context.Context, request ItemFilterRequestObject) (ItemFilterResponseObject, error) {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemFilter404Response{}, err
		}
		return ItemFilter400Response{}, err
	}

	sp, err := uc.Schema.FindByModel(ctx, wp.Model.ID(), op)
	if err != nil {
		return ItemFilter400Response{}, err
	}

	p := fromPagination(request.Params.Page, request.Params.PerPage)

	q := item.NewQuery(sp.Schema().Project(), wp.Model.ID(), sp.Schema().ID().Ref(), lo.FromPtr(request.Params.Keyword), fromRef(request.Params.Ref))

	if request.Params.Sort != nil {
		s := fromSort(*sp, integrationapi.SortParam(*request.Params.Sort), (*integrationapi.SortDirParam)(request.Params.Dir))
		q = q.WithSort(s)
	}
	items, pi, err := uc.Item.Search(ctx, *sp, q, p, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemFilter404Response{}, err
		}
		return ItemFilter400Response{}, err
	}

	assets, err := getAssetsFromItems(ctx, items, request.Params.Asset)
	if err != nil {
		return ItemFilter500Response{}, err
	}
	ac := assetContext(ctx, assets, request.Params.Asset)
	metaSchemas, metaItems := getMetaSchemasAndItems(ctx, items)

	res, err := util.TryMap(items, func(i item.Versioned) (integrationapi.VersionedItem, error) {
		metaItem, _ := lo.Find(metaItems, func(itm item.Versioned) bool {
			return itm.Value().ID() == lo.FromPtr(i.Value().MetadataItem())
		})
		var metaSchema *schema.Schema
		if metaItem != nil {
			metaSchema, _ = lo.Find(metaSchemas, func(s *schema.Schema) bool {
				return metaItem.Value().Schema() == s.ID()
			})
		}
		return integrationapi.NewVersionedItem(i, sp.Schema(), ac, getReferencedItems(ctx, i.Value().RefItemsIDs(*sp), sp, ac), metaSchema, metaItem, sp.GroupSchemas()), nil
	})
	if err != nil {
		return ItemFilter400Response{}, err
	}
	if err := fillItemStatus(ctx, res); err != nil {
		return ItemFilter500Response{}, err
	}
	return ItemFilter200JSONResponse{
		Items:      &res,
		Page:       new(Page(*p.Offset)),
		PerPage:    new(int(p.Offset.Limit)),
		TotalCount: new(int(pi.TotalCount)),
	}, nil
}

func (s *Server) ItemFilterPost(ctx context.Context, request ItemFilterPostRequestObject) (ItemFilterPostResponseObject, error) {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemFilterPost404Response{}, err
		}
		return ItemFilterPost400Response{}, err
	}

	sp, err := uc.Schema.FindByModel(ctx, wp.Model.ID(), op)
	if err != nil {
		return ItemFilterPost400Response{}, err
	}

	p := fromPagination(request.Params.Page, request.Params.PerPage)

	q := item.NewQuery(sp.Schema().Project(), wp.Model.ID(), sp.Schema().ID().Ref(), lo.FromPtr(request.Params.Keyword), fromRef(request.Params.Ref))

	if request.Params.Sort != nil {
		s := fromSort(*sp, integrationapi.SortParam(*request.Params.Sort), (*integrationapi.SortDirParam)(request.Params.Dir))
		q = q.WithSort(s)
	}

	if request.Body != nil && request.Body.Filter != nil {
		c := fromCondition(*sp, *request.Body.Filter)
		if c != nil {
			q = q.WithFilter(c)
		}
	}

	items, pi, err := uc.Item.Search(ctx, *sp, q, p, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemFilterPost404Response{}, err
		}
		return ItemFilterPost400Response{}, err
	}

	assets, err := getAssetsFromItems(ctx, items, request.Params.Asset)
	if err != nil {
		return ItemFilterPost500Response{}, err
	}
	ac := assetContext(ctx, assets, request.Params.Asset)
	metaSchemas, metaItems := getMetaSchemasAndItems(ctx, items)

	res, err := util.TryMap(items, func(i item.Versioned) (integrationapi.VersionedItem, error) {
		metaItem, _ := lo.Find(metaItems, func(itm item.Versioned) bool {
			return itm.Value().ID() == lo.FromPtr(i.Value().MetadataItem())
		})
		var metaSchema *schema.Schema
		if metaItem != nil {
			metaSchema, _ = lo.Find(metaSchemas, func(s *schema.Schema) bool {
				return metaItem.Value().Schema() == s.ID()
			})
		}
		return integrationapi.NewVersionedItem(i, sp.Schema(), ac, getReferencedItems(ctx, i.Value().RefItemsIDs(*sp), sp, ac), metaSchema, metaItem, sp.GroupSchemas()), nil
	})
	if err != nil {
		return ItemFilterPost400Response{}, err
	}
	if err := fillItemStatus(ctx, res); err != nil {
		return ItemFilterPost500Response{}, err
	}
	return ItemFilterPost200JSONResponse{
		Items:      &res,
		Page:       new(Page(*p.Offset)),
		PerPage:    new(int(p.Offset.Limit)),
		TotalCount: new(int(pi.TotalCount)),
	}, nil
}

func (s *Server) ItemsAsGeoJSON(ctx context.Context, request ItemsAsGeoJSONRequestObject) (ItemsAsGeoJSONResponseObject, error) {
	op, uc := adapter.Operator(ctx), adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemsAsGeoJSON404Response{}, err
		}
		return ItemsAsGeoJSON400Response{}, err
	}

	sp, err := uc.Schema.FindByModel(ctx, wp.Model.ID(), op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemsAsGeoJSON404Response{}, err
		}
		return ItemsAsGeoJSON400Response{}, err
	}

	req := interfaces.ExportItemParams{
		ModelID: wp.Model.ID(),
		Format:  exporters.FormatGeoJSON,
		Options: exporters.ExportOptions{
			IncludeAssets: true,
			Ref:           fromRef(request.Params.Ref),
		},
		SchemaPackage: *sp,
	}

	r, w := io.Pipe()
	go func() {
		err = uc.Item.Export(ctx, req, w, op)
		_ = w.CloseWithError(err)
	}()

	return ItemsAsGeoJSON200ApplicationoctetStreamResponse{
		Body:          r,
		ContentLength: 0,
	}, nil
}

func (s *Server) ItemsAsCSV(ctx context.Context, request ItemsAsCSVRequestObject) (ItemsAsCSVResponseObject, error) {
	op, uc := adapter.Operator(ctx), adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemsAsCSV404Response{}, err
		}
		return ItemsAsCSV400Response{}, err
	}

	sp, err := uc.Schema.FindByModel(ctx, wp.Model.ID(), op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemsAsCSV404Response{}, err
		}
		return ItemsAsCSV400Response{}, err
	}

	pagination := fromPagination(request.Params.Page, request.Params.PerPage)
	vl, _, err := uc.Item.FindBySchema(ctx, sp.Schema().ID(), fromRef(request.Params.Ref), nil, pagination, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemsAsCSV404Response{}, err
		}
		return ItemsAsCSV400Response{}, err
	}

	pr, err := exporters.CSVFromItems(vl.Unwrap(), sp)
	if err != nil {
		return ItemsAsCSV400Response{}, err
	}

	return ItemsAsCSV200TextcsvResponse{
		Body: sliceToReader(pr),
	}, nil
}

func (s *Server) ItemCreate(ctx context.Context, request ItemCreateRequestObject) (ItemCreateResponseObject, error) {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemCreate404Response{}, err
		}
		return nil, err
	}

	res, err := createItem(ctx, uc, wp.Model, request.Body.Fields, request.Body.MetadataFields, op)
	if err != nil {
		return nil, err
	}
	return ItemCreate200JSONResponse(*res), nil
}

func (s *Server) ItemUpdate(ctx context.Context, request ItemUpdateRequestObject) (ItemUpdateResponseObject, error) {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemUpdate404Response{}, err
		}
		return nil, err
	}

	i, err := uc.Item.FindByID(ctx, request.ItemId, nil, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemUpdate404Response{}, err
		}
		return nil, err
	}

	if i.Value().Model() != wp.Model.ID() {
		return ItemUpdate404Response{}, rerror.ErrNotFound
	}

	// Optimistic concurrency control: the version is checked here, before the
	// metadata item is written, so that a stale request changes nothing. It is
	// checked again inside the transaction that updates the item itself.
	var expectedVersion *version.Version
	if v := request.Body.Version; v != nil {
		expectedVersion = version.Version(*v).Ref()
		if i.Version() != *expectedVersion {
			return itemUpdateConflict(), nil
		}
	}

	sp, err := uc.Schema.FindByModel(ctx, i.Value().Model(), op)
	if err != nil {
		return nil, err
	}

	var metaItem item.Versioned
	var metaItemID *id.ItemID
	if sp.MetaSchema() != nil && request.Body.MetadataFields != nil {
		metaFields := convertFields(request.Body.MetadataFields, sp, false, true)
		if i.Value().MetadataItem() == nil {

			cpMeta := interfaces.CreateItemParam{
				SchemaID: sp.MetaSchema().ID(),
				Fields:   metaFields,
				ModelID:  i.Value().Model(),
			}

			metaItem, err = uc.Item.Create(ctx, cpMeta, op)
			if err != nil {
				return nil, err
			}
		} else {
			metaItem, err = uc.Item.FindByID(ctx, *i.Value().MetadataItem(), nil, op)
			if err != nil {
				return nil, err
			}

			upMeta := interfaces.UpdateItemParam{
				ItemID: metaItem.Value().ID(),
				Fields: metaFields,
			}
			metaItem, err = uc.Item.Update(ctx, upMeta, op)
			if err != nil {
				if errors.Is(err, rerror.ErrNotFound) {
					return ItemUpdate404Response{}, err
				}
				return nil, err
			}
		}
		metaItemID = metaItem.Value().ID().Ref()
	}

	if request.Body.Fields != nil {
		input := interfaces.UpdateItemParam{
			ItemID:     request.ItemId,
			Fields:     convertFields(request.Body.Fields, sp, false, false),
			MetadataID: metaItemID,
			// Creating or updating the metadata item above saves only the
			// metadata item, so the item is still at the version the client
			// read unless someone else has changed it in the meantime.
			Version: expectedVersion,
		}
		i, err = uc.Item.Update(ctx, input, op)
		if err != nil {
			if errors.Is(err, rerror.ErrNotFound) {
				return ItemUpdate404Response{}, err
			}
			if errors.Is(err, interfaces.ErrItemConflicted) {
				return itemUpdateConflict(), nil
			}
			return nil, err
		}
	}

	assets, err := getAssetsFromItems(ctx, item.VersionedList{i}, request.Body.Asset)
	if err != nil {
		return ItemUpdate500Response{}, err
	}
	ac := assetContext(ctx, assets, request.Body.Asset)

	res := integrationapi.VersionedItems{integrationapi.NewVersionedItem(i, sp.Schema(), ac, getReferencedItems(ctx, i.Value().RefItemsIDs(*sp), sp, ac), sp.MetaSchema(), metaItem, sp.GroupSchemas())}
	fillItemStatusAfterWrite(ctx, res)
	return ItemUpdate200JSONResponse(res[0]), nil
}

// itemUpdateConflict is the 409 response of ItemUpdate. Its body has the same
// shape as the errors written by the HTTP error handler: {"error": message}.
func itemUpdateConflict() ItemUpdate409JSONResponse {
	return ItemUpdate409JSONResponse{ConflictErrorJSONResponse{
		Error: interfaces.ErrItemConflicted.Error(),
	}}
}

func (s *Server) ItemDelete(ctx context.Context, request ItemDeleteRequestObject) (ItemDeleteResponseObject, error) {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemDelete404Response{}, err
		}
		return ItemDelete400Response{}, err
	}

	i, err := uc.Item.FindByID(ctx, request.ItemId, nil, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemDelete400Response{}, err
		}
		return ItemDelete400Response{}, err
	}

	if i.Value().Model() != wp.Model.ID() {
		return ItemDelete400Response{}, rerror.ErrNotFound
	}

	sp, err := uc.Schema.FindByModel(ctx, i.Value().Model(), op)
	if err != nil {
		return ItemDelete400Response{}, err
	}

	err = uc.Item.Delete(ctx, request.ItemId, *sp, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemDelete400Response{}, err
		}
		return ItemDelete400Response{}, err
	}
	return ItemDelete200JSONResponse{
		Id: request.ItemId.Ref(),
	}, nil
}

func (s *Server) ItemGet(ctx context.Context, request ItemGetRequestObject) (ItemGetResponseObject, error) {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemGet404Response{}, err
		}
		return ItemGet400Response{}, err
	}

	i, err := uc.Item.FindByID(ctx, request.ItemId, fromRef(request.Params.Ref), op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemGet404Response{}, err
		}
		return nil, err
	}

	if i.Value().Model() != wp.Model.ID() {
		return ItemGet404Response{}, rerror.ErrNotFound
	}

	sp, err := uc.Schema.FindByModel(ctx, i.Value().Model(), op)
	if err != nil {
		return ItemGet400Response{}, err
	}

	assets, err := getAssetsFromItems(ctx, item.VersionedList{i}, request.Params.Asset)
	if err != nil {
		return ItemGet500Response{}, err
	}
	ac := assetContext(ctx, assets, request.Params.Asset)

	msList, miList := getMetaSchemasAndItems(ctx, item.VersionedList{i})

	var mi item.Versioned
	var ms *schema.Schema
	if len(miList) > 0 {
		mi = miList[0]
	}
	if len(msList) > 0 {
		ms = msList[0]
	}

	schm := sp.Schema()
	if i.Value().Schema() != schm.ID() {
		schm = sp.MetaSchema()
	}

	res := integrationapi.VersionedItems{integrationapi.NewVersionedItem(i, schm, ac, getReferencedItems(ctx, i.Value().RefItemsIDs(*sp), sp, ac), ms, mi, sp.GroupSchemas())}
	if err := fillItemStatus(ctx, res); err != nil {
		return ItemGet500Response{}, err
	}
	return ItemGet200JSONResponse(res[0]), nil
}

func (s *Server) ItemPublish(ctx context.Context, request ItemPublishRequestObject) (ItemPublishResponseObject, error) {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemPublish404Response{}, err
		}
		return ItemPublish400Response{}, err
	}

	i, err := uc.Item.FindByID(ctx, request.ItemId, nil, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemPublish404Response{}, err
		}
		return ItemPublish400Response{}, err
	}

	if i.Value().Model() != wp.Model.ID() {
		return ItemPublish404Response{}, rerror.ErrNotFound
	}

	vl, err := uc.Item.Publish(ctx, id.ItemIDList{request.ItemId}, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) || errors.Is(err, interfaces.ErrItemMissing) {
			return ItemPublish404Response{}, rerror.ErrNotFound
		}
		return ItemPublish400Response{}, err
	}

	if len(vl) == 0 {
		return ItemPublish404Response{}, rerror.ErrNotFound
	}

	i = vl[0]

	sp, err := uc.Schema.FindByModel(ctx, i.Value().Model(), op)
	if err != nil {
		return ItemPublish404Response{}, err
	}

	assets, err := getAssetsFromItems(ctx, item.VersionedList{i}, request.Params.Asset)
	if err != nil {
		return ItemPublish400Response{}, err
	}
	ac := assetContext(ctx, assets, request.Params.Asset)

	msList, miList := getMetaSchemasAndItems(ctx, item.VersionedList{i})

	var mi item.Versioned
	var ms *schema.Schema
	if len(miList) > 0 {
		mi = miList[0]
	}
	if len(msList) > 0 {
		ms = msList[0]
	}

	schm := sp.Schema()
	if i.Value().Schema() != schm.ID() {
		schm = sp.MetaSchema()
	}

	res := integrationapi.VersionedItems{integrationapi.NewVersionedItem(i, schm, ac, getReferencedItems(ctx, i.Value().RefItemsIDs(*sp), sp, ac), ms, mi, sp.GroupSchemas())}
	fillItemStatusAfterWrite(ctx, res)
	return ItemPublish200JSONResponse(res[0]), nil
}

func (s *Server) ItemUnpublish(ctx context.Context, request ItemUnpublishRequestObject) (ItemUnpublishResponseObject, error) {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	wp, err := s.loadWPContext(ctx, request.WorkspaceIdOrAlias, request.ProjectIdOrAlias, &request.ModelIdOrKey)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemUnpublish404Response{}, err
		}
		return ItemUnpublish400Response{}, err
	}

	i, err := uc.Item.FindByID(ctx, request.ItemId, nil, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return ItemUnpublish404Response{}, err
		}
		return ItemUnpublish400Response{}, err
	}

	if i.Value().Model() != wp.Model.ID() {
		return ItemUnpublish404Response{}, rerror.ErrNotFound
	}

	vl, err := uc.Item.Unpublish(ctx, id.ItemIDList{request.ItemId}, op)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) || errors.Is(err, interfaces.ErrItemMissing) {
			return ItemUnpublish404Response{}, rerror.ErrNotFound
		}
		return ItemUnpublish400Response{}, err
	}

	if len(vl) == 0 {
		return ItemUnpublish404Response{}, rerror.ErrNotFound
	}

	i = vl[0]

	sp, err := uc.Schema.FindByModel(ctx, i.Value().Model(), op)
	if err != nil {
		return ItemUnpublish404Response{}, err
	}

	assets, err := getAssetsFromItems(ctx, item.VersionedList{i}, request.Params.Asset)
	if err != nil {
		return ItemUnpublish400Response{}, err
	}
	ac := assetContext(ctx, assets, request.Params.Asset)

	msList, miList := getMetaSchemasAndItems(ctx, item.VersionedList{i})

	var mi item.Versioned
	var ms *schema.Schema
	if len(miList) > 0 {
		mi = miList[0]
	}
	if len(msList) > 0 {
		ms = msList[0]
	}

	schm := sp.Schema()
	if i.Value().Schema() != schm.ID() {
		schm = sp.MetaSchema()
	}

	res := integrationapi.VersionedItems{integrationapi.NewVersionedItem(i, schm, ac, getReferencedItems(ctx, i.Value().RefItemsIDs(*sp), sp, ac), ms, mi, sp.GroupSchemas())}
	fillItemStatusAfterWrite(ctx, res)
	return ItemUnpublish200JSONResponse(res[0]), nil
}

func createItem(ctx context.Context, uc *interfaces.Container, m *model.Model, fields, metaFields *[]integrationapi.Field, op *usecase.Operator) (*integrationapi.VersionedItem, error) {
	sp, err := uc.Schema.FindByModel(ctx, m.ID(), op)
	if err != nil {
		return nil, err
	}

	var metaItem item.Versioned
	var metaItemID *id.ItemID
	if m.Metadata() != nil {
		metaFields := convertFields(metaFields, sp, true, true)
		cpMeta := interfaces.CreateItemParam{
			SchemaID: sp.MetaSchema().ID(),
			Fields:   metaFields,
			ModelID:  m.ID(),
		}

		metaItem, err = uc.Item.Create(ctx, cpMeta, op)
		if err != nil {
			return nil, err
		}
		metaItemID = metaItem.Value().ID().Ref()
	}

	cp := interfaces.CreateItemParam{
		SchemaID:   sp.Schema().ID(),
		Fields:     convertFields(fields, sp, true, false),
		MetadataID: metaItemID,
		ModelID:    m.ID(),
	}

	i, err := uc.Item.Create(ctx, cp, op)
	if err != nil {
		return nil, err
	}

	assets, err := getAssetsFromItems(ctx, item.VersionedList{i}, lo.ToPtr(integrationapi.All))
	if err != nil {
		return nil, err
	}
	ac := assetContext(ctx, assets, lo.ToPtr(integrationapi.All))

	res := integrationapi.VersionedItems{integrationapi.NewVersionedItem(i, sp.Schema(), ac, getReferencedItems(ctx, i.Value().RefItemsIDs(*sp), sp, ac), sp.MetaSchema(), metaItem, sp.GroupSchemas())}
	fillItemStatusAfterWrite(ctx, res)
	return &res[0], nil
}

func assetContext(ctx context.Context, m asset.Map, asset *integrationapi.AssetEmbedding) *integrationapi.AssetContext {
	return &integrationapi.AssetContext{
		Map: m,
		All: asset != nil && *asset == integrationapi.AssetEmbedding("all"),
	}
}

func getAssetsFromItems(ctx context.Context, items item.VersionedList, ap *integrationapi.AssetEmbedding) (asset.Map, error) {
	if ap == nil || *ap == "false" {
		return nil, nil
	}

	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	assets := lo.Uniq(lo.FlatMap(items, func(v item.Versioned, _ int) []id.AssetID {
		return v.Value().AssetIDs()
	}))

	res, err := uc.Asset.FindByIDs(ctx, assets, op)
	return res.Map(), err
}

func getReferencedItems(ctx context.Context, refItemIDs item.IDList, sp *schema.Package, ac *integrationapi.AssetContext) *integrationapi.VersionedItems {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	if len(refItemIDs) == 0 {
		return nil
	}

	vi, err := uc.Item.FindByIDs(ctx, refItemIDs, op)
	if err != nil {
		return nil
	}

	assets, err := uc.Asset.FindByIDs(ctx, vi.Unwrap().AssetIDs(*sp), op)
	if err != nil {
		return nil
	}
	ac.Add(assets)

	items := lo.Map(vi, func(ii item.Versioned, _ int) integrationapi.VersionedItem {
		return integrationapi.NewVersionedItem(ii, sp.SchemaByID(ii.Value().Schema()), ac, nil, nil, nil, nil)
	})

	return &items
}

// fillItemStatusAfterWrite is fillItemStatus for responses to a committed write.
// The write has already happened, so a failed lookup leaves Status unset and is
// only logged: an error response would make clients retry a create, or believe
// a publish or unpublish did not happen.
func fillItemStatusAfterWrite(ctx context.Context, items integrationapi.VersionedItems) {
	if err := fillItemStatus(ctx, items); err != nil {
		log.Warnfc(ctx, "integration: failed to look up item status after write: %v", err)
	}
}

// fillItemStatus sets Status on the given items and their referenced items
// with a single status lookup.
func fillItemStatus(ctx context.Context, items integrationapi.VersionedItems) error {
	var ids id.ItemIDList
	for _, i := range items {
		ids = append(ids, lo.FromPtr(i.Id))
		for _, r := range lo.FromPtr(i.ReferencedItems) {
			ids = append(ids, lo.FromPtr(r.Id))
		}
	}
	ids = lo.Uniq(ids)
	if len(ids) == 0 {
		return nil
	}

	statuses, err := adapter.Usecases(ctx).Item.ItemStatus(ctx, ids, adapter.Operator(ctx))
	if err != nil {
		return err
	}

	for k := range items {
		items[k].Status = integrationapi.ToItemStatus(statuses[lo.FromPtr(items[k].Id)])
		for r := range lo.FromPtr(items[k].ReferencedItems) {
			ri := &(*items[k].ReferencedItems)[r]
			ri.Status = integrationapi.ToItemStatus(statuses[lo.FromPtr(ri.Id)])
		}
	}
	return nil
}

func getMetaSchemasAndItems(ctx context.Context, itemList item.VersionedList) (schema.List, item.VersionedList) {
	op := adapter.Operator(ctx)
	uc := adapter.Usecases(ctx)

	miIDs := util.Map(itemList, func(itm item.Versioned) id.ItemID {
		return lo.FromPtr(itm.Value().MetadataItem())
	})

	mi, err := uc.Item.FindByIDs(ctx, miIDs, op)
	if err != nil {
		return nil, nil
	}

	msIDs := util.Map(mi, func(i item.Versioned) id.SchemaID {
		return i.Value().Schema()
	})

	ms, err := uc.Schema.FindByIDs(ctx, msIDs, op)
	if err != nil {
		return nil, nil
	}

	return ms, mi
}

func sliceToReader(data [][]string) io.Reader {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	for _, record := range data {
		if err := writer.Write(record); err != nil {
			// Handle error appropriately in real code
			panic(err)
		}
	}
	writer.Flush()

	return &buf
}
