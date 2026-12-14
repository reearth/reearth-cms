package interfaces

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/pkg/exporters"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/reearth/reearthx/i18n"
	"github.com/reearth/reearthx/rerror"
	"github.com/reearth/reearthx/usecasex"
)

const (
	MaxImportFileSize    = 100 * 1024 * 1024 // 100 MB
	MaxImportRecordCount = 50_000
)

var (
	ErrItemFieldRequired            = rerror.NewE(i18n.T("item field required"))
	ErrDuplicatedItemValue          = rerror.NewE(i18n.T("duplicated value"))
	ErrInvalidReference             = rerror.NewE(i18n.T("referenced item does not exist in the field's target model"))
	ErrFieldValueExist              = rerror.NewE(i18n.T("field value exist"))
	ErrItemsShouldBeOnSameModel     = rerror.NewE(i18n.T("items should be on the same model"))
	ErrItemsShouldBeOnSameWorkspace = rerror.NewE(i18n.T("items should be on the same workspace"))
	ErrItemMissing                  = rerror.NewE(i18n.T("one or more items not found"))
	ErrItemConflicted               = rerror.NewE(i18n.T("item has been changed before you change it"))
	ErrMetadataMismatch             = rerror.NewE(i18n.T("metadata item and schema mismatch"))
	ErrImportFileTooLarge           = rerror.NewE(i18n.T("import file is too large (max 100MB)"))
	ErrImportTooManyRecords         = rerror.NewE(i18n.T("import file contains too many records (max 50,000)"))
)

type CreateItemParam struct {
	SchemaID   schema.ID
	ModelID    model.ID
	MetadataID *item.ID
	Fields     item.FieldInputList
}

type UpdateItemParam struct {
	ItemID     item.ID
	MetadataID *item.ID
	Fields     item.FieldInputList
	Version    *version.Version
}

type ImportFormatType string

const (
	ImportFormatTypeGeoJSON ImportFormatType = "geoJson"
	ImportFormatTypeJSON    ImportFormatType = "json"
	ImportFormatTypeCSV     ImportFormatType = "csv"
)

func ImportFormatTypeFromString(s string) ImportFormatType {
	switch strings.ToLower(s) {
	case "geojson":
		return ImportFormatTypeGeoJSON
	case "json":
		return ImportFormatTypeJSON
	case "csv":
		return ImportFormatTypeCSV
	default:
		return ""
	}
}

type ImportStrategyType string

const (
	ImportStrategyTypeInsert ImportStrategyType = "insert"
	ImportStrategyTypeUpdate ImportStrategyType = "update"
	ImportStrategyTypeUpsert ImportStrategyType = "upsert"
)

func ImportStrategyTypeFromString(s string) ImportStrategyType {
	switch s {
	case "insert":
		return ImportStrategyTypeInsert
	case "update":
		return ImportStrategyTypeUpdate
	case "upsert":
		return ImportStrategyTypeUpsert
	default:
		return ""
	}
}

type ImportItemParam struct {
	ItemId     *id.ItemID
	MetadataID *item.ID
	Fields     item.FieldInputList
}

type ImportItemsParam struct {
	ModelID      id.ModelID
	SP           schema.Package
	Strategy     ImportStrategyType
	Format       ImportFormatType
	MutateSchema bool
	Reader       io.Reader
	GeoField     *string // field key or id
}

type ImportColumnStatus string

const (
	ImportColumnStatusMatched ImportColumnStatus = "matched"
	ImportColumnStatusSkipped ImportColumnStatus = "skipped"
)

// ImportColumnResult reports whether a column of the imported file was mapped to a schema field.
// Reason is set only for skipped columns, SchemaFieldKey only for matched ones.
type ImportColumnResult struct {
	Header         string
	Status         ImportColumnStatus
	SchemaFieldKey *string
	Reason         *string
}

type ImportItemsResponse struct {
	Total     int
	Inserted  int
	Updated   int
	Ignored   int
	NewFields schema.FieldList
	Columns   []ImportColumnResult
}

type ImportItemsAsyncParam struct {
	ModelID      id.ModelID
	SP           schema.Package
	Strategy     ImportStrategyType
	Format       ImportFormatType
	MutateSchema bool
	Reader       io.Reader
	GeoField     *string
}

type ExportItemParams struct {
	ModelID       id.ModelID
	Format        exporters.ExportFormat
	Options       exporters.ExportOptions
	SchemaPackage schema.Package
}

type Item interface {
	FindByID(context.Context, id.ItemID, *version.Ref, *usecase.Operator) (item.Versioned, error)
	FindPublicByID(context.Context, id.ItemID, *usecase.Operator) (item.Versioned, error)
	FindPublicByIDs(context.Context, id.ItemIDList, *usecase.Operator) (item.VersionedList, error)
	FindByIDs(context.Context, id.ItemIDList, *usecase.Operator) (item.VersionedList, error)
	FindByAssets(context.Context, id.AssetIDList, *usecase.Operator) (map[id.AssetID]item.VersionedList, error)
	FindBySchema(context.Context, id.SchemaID, *version.Ref, *usecasex.Sort, *usecasex.Pagination, *usecase.Operator) (item.VersionedList, *usecasex.PageInfo, error)
	FindPublicByModel(context.Context, id.ModelID, *usecasex.Pagination, *usecase.Operator) (item.List, *usecasex.PageInfo, error)
	FindVersionByID(context.Context, id.ItemID, version.VersionOrRef, *usecase.Operator) (item.Versioned, error)
	FindAllVersionsByID(context.Context, id.ItemID, *usecase.Operator) (item.VersionedList, error)
	Search(context.Context, schema.Package, *item.Query, *usecasex.Pagination, *usecase.Operator) (item.VersionedList, *usecasex.PageInfo, error)
	Export(context.Context, ExportItemParams, io.Writer, *usecase.Operator) error
	ItemStatus(context.Context, id.ItemIDList, *usecase.Operator) (map[id.ItemID]item.Status, error)
	LastModifiedByModel(context.Context, id.ModelID, *usecase.Operator) (time.Time, error)
	IsItemReferenced(context.Context, id.ItemID, id.FieldID, *usecase.Operator) (bool, error)
	Create(context.Context, CreateItemParam, *usecase.Operator) (item.Versioned, error)
	Update(context.Context, UpdateItemParam, *usecase.Operator) (item.Versioned, error)
	Delete(context.Context, id.ItemID, schema.Package, *usecase.Operator) error
	BatchDelete(context.Context, id.ItemIDList, schema.Package, *usecase.Operator) (id.ItemIDList, error)
	Publish(context.Context, id.ItemIDList, *usecase.Operator) (item.VersionedList, error)
	Unpublish(context.Context, id.ItemIDList, *usecase.Operator) (item.VersionedList, error)
	Import(context.Context, ImportItemsParam, *usecase.Operator) (ImportItemsResponse, error)
	ImportAsync(context.Context, ImportItemsAsyncParam, *usecase.Operator) (id.JobID, error)
	TriggerImportJob(context.Context, id.AssetID, id.ModelID, string, string, string, bool, *usecase.Operator) error
}
