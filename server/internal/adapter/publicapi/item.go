package publicapi

import (
	"context"
	"errors"
	"io"
	"slices"
	"time"

	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/asset"
	"github.com/reearth/reearth-cms/server/pkg/exporters"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/reearth/reearthx/rerror"
	"github.com/reearth/reearthx/usecasex"
	"github.com/samber/lo"
)

var unsupportedTypes = []value.Type{
	value.TypeAsset,
	value.TypeReference,
	value.TypeTag,
	value.TypeGroup,
	value.TypeGeometryEditor,
	value.TypeGeometryObject,
	value.TypeGeometry,
}

func (c *Controller) GetItem(ctx context.Context, wsAlias, pAlias, mKey, i string) (Item, error) {
	wpm, err := c.loadWPMContext(ctx, wsAlias, pAlias, mKey)
	if err != nil {
		return Item{}, err
	}

	if mKey == "" {
		return Item{}, rerror.ErrNotFound
	}

	iid, err := id.ItemIDFrom(i)
	if err != nil {
		return Item{}, rerror.ErrNotFound
	}

	it, err := c.usecases.Item.FindPublicByID(ctx, iid, nil)
	if err != nil {
		if errors.Is(err, rerror.ErrNotFound) {
			return Item{}, rerror.ErrNotFound
		}
		return Item{}, err
	}

	itv := it.Value()
	if itv.Model() != wpm.Model.ID() {
		return Item{}, rerror.ErrNotFound
	}

	sp, err := c.usecases.Schema.FindByModel(ctx, wpm.Model.ID(), nil)
	if err != nil {
		return Item{}, err
	}

	var assets asset.List
	if wpm.PublicAssets {
		assets, err = c.usecases.Asset.FindByIDs(ctx, itv.AssetIDs(), nil)
		if err != nil {
			return Item{}, err
		}
	}

	return NewItem(itv, sp, assets, getReferencedItems(ctx, itv, sp, wpm.PublicModels, wpm.PublicAssets)), nil
}

func (c *Controller) GetPublicItems(ctx context.Context, wsAlias, pAlias, mKey, ext string, p *usecasex.Pagination, w io.Writer) error {
	wpm, err := c.loadWPMContext(ctx, wsAlias, pAlias, mKey)
	if err != nil {
		return err
	}

	sp, err := c.usecases.Schema.FindByModel(ctx, wpm.Model.ID(), nil)
	if err != nil {
		return err
	}

	format := exporters.FormatJSON
	switch ext {
	case "json":
		format = exporters.FormatJSON
	case "geojson":
		format = exporters.FormatGeoJSON
	case "csv":
		format = exporters.FormatCSV
	}

	err = c.usecases.Item.Export(ctx, interfaces.ExportItemParams{
		ModelID:       wpm.Model.ID(),
		SchemaPackage: *sp,
		Format:        format,
		Options: exporters.ExportOptions{
			Ref:              version.Public.Ref(),
			IncludeAssets:    wpm.PublicAssets,
			IncludeGeometry:  true,
			GeometryField:    nil,
			Pagination:       p,
			IncludeRefModels: wpm.PublicModels,
		},
	}, w, nil)
	if err != nil {
		return err
	}

	return nil
}

func getReferencedItems(ctx context.Context, i *item.Item, sp *schema.Package, publicModels id.ModelIDList, prp bool) []Item {
	uc := adapter.Usecases(ctx)

	if i == nil {
		return nil
	}

	// Step 1: Collect referenced item IDs, only from reference fields whose target model is public
	refItemIDs := i.RefItemsIDsByModels(*sp, publicModels)

	if len(refItemIDs) == 0 {
		return nil
	}

	// Step 2: Batch load all referenced items
	referencedItems, err := uc.Item.FindPublicByIDs(ctx, refItemIDs, nil)
	if err != nil {
		return nil
	}
	// A stored reference may point at an item outside the field's target model, so check the loaded item's model too.
	// Writes validate references now, but values stored earlier stay until the reference-field-model migration removes them.
	// TODO: remove this filter after reference-field-model has run with --wet-run in production.
	// https://www.notion.so/42816e0fb16581b1980ec65c15186611
	referencedItems = lo.Filter(referencedItems, func(ii item.Versioned, _ int) bool {
		return publicModels.Has(ii.Value().Model())
	})
	if len(referencedItems) == 0 {
		return nil
	}

	// Step 3: Batch load all assets if needed
	var assetsMap asset.Map
	if prp {
		var allAssetIDs asset.IDList
		for _, ii := range referencedItems {
			refSchema := sp.SchemaByModel(ii.Value().Model())
			if refSchema == nil {
				continue
			}
			refPkg := schema.NewPackage(refSchema, nil, nil, nil)
			allAssetIDs = allAssetIDs.AddUniq(ii.Value().AssetIDsBySchema(*refPkg)...)
		}
		if len(allAssetIDs) > 0 {
			assets, err := uc.Asset.FindByIDs(ctx, allAssetIDs, nil)
			if err == nil {
				assetsMap = assets.Map()
			}
		}
	}

	// Step 4: Build result from loaded data
	vi := make([]Item, 0, len(referencedItems))
	for _, ii := range referencedItems {
		refSchema := sp.SchemaByModel(ii.Value().Model())
		if refSchema == nil {
			continue
		}

		// Create a simple schema package for the referenced item
		refSchemaPackage := schema.NewPackage(refSchema, nil, nil, nil)

		var itemAssets asset.List
		if prp && assetsMap != nil {
			for _, aid := range ii.Value().AssetIDs() {
				if a, exists := assetsMap[aid]; exists {
					itemAssets = append(itemAssets, a)
				}
			}
		}

		vi = append(vi, NewItem(ii.Value(), refSchemaPackage, itemAssets, nil))
	}

	return vi
}

type PostItemResponse struct {
	ID        string         `json:"id"`
	CreatedAt time.Time      `json:"$createdAt"`
	Fields    map[string]any `json:"fields"`
}

type PostItemResult struct {
	Item        *PostItemResponse
	FieldErrors schema.FieldValidationErrors
	Err         error
}

func hasUnsupportedRequiredTypes(s *schema.Schema) bool {
	for _, f := range s.Fields() {
		if f.Required() && slices.Contains(unsupportedTypes, f.Type()) {
			return true
		}
	}
	return false
}

func fieldsFromBody(body map[string]any, s *schema.Schema) item.FieldInputList {
	params := make(item.FieldInputList, 0, len(body))
	for _, f := range s.Fields() {
		if slices.Contains(unsupportedTypes, f.Type()) {
			continue
		}

		key := f.Key()
		v, ok := body[key.String()]
		if !ok {
			continue
		}
		params = append(params, item.FieldInput{
			Field: f.ID().Ref(),
			Key:   key.Ref(),
			Value: v,
		})
	}
	return params
}

// PostItem creates a Draft item from the pre-validated WPM context and body.
// Posting access must be verified by the caller (ValidatePostingAccess) before calling this.
func (c *Controller) PostItem(ctx context.Context, wpm *WPMContext, body map[string]any) PostItemResult {
	if wpm.SchemaPackage == nil {
		return PostItemResult{Err: rerror.ErrNotFound}
	}

	if hasUnsupportedRequiredTypes(wpm.SchemaPackage.Schema()) {
		return PostItemResult{Err: ErrUnsupportedFieldType}
	}

	op := getOperator(ctx)
	it, err := c.usecases.Item.Create(ctx, interfaces.CreateItemParam{
		SchemaID: wpm.SchemaPackage.Schema().ID(),
		ModelID:  wpm.Model.ID(),
		Fields:   fieldsFromBody(body, wpm.SchemaPackage.Schema()),
	}, op)
	if err != nil {
		if fve, ok := errors.AsType[schema.FieldValidationErrors](err); ok {
			return PostItemResult{FieldErrors: fve}
		}
		return PostItemResult{Err: err}
	}

	itv := it.Value()
	return PostItemResult{Item: &PostItemResponse{
		ID:        itv.ID().String(),
		CreatedAt: itv.ID().Timestamp(),
		Fields:    NewItemFields(itv.Fields(), wpm.SchemaPackage.Schema().Fields(), nil, nil, nil),
	}}
}

// ValidatePostingAccess checks that posting is enabled for the project and
// model to post, and that the request origin is allowed by the project's
// posting settings. Requests without an Origin header come from non-browser
// clients and skip the origin check entirely.
func (c *Controller) ValidatePostingAccess(ctx context.Context, wsAlias, pAlias, mKey, origin string) (*WPMContext, error) {
	wpm, err := c.loadWPMContextForWrite(ctx, wsAlias, pAlias, mKey)
	if err != nil {
		return nil, err
	}
	if !wpm.Project.Accessibility().PostingEnabled() {
		return nil, ErrProjectPostingDisabled
	}
	if !wpm.Model.PostingEnabled() {
		return nil, ErrModelPostingDisabled
	}
	if !isBrowserRequest(origin) {
		return wpm, nil
	}
	return wpm, wpm.Project.Accessibility().Posting().CheckOrigin(origin)
}
