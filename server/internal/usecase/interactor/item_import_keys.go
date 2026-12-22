package interactor

import (
	"fmt"
	"maps"
	"slices"

	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/samber/lo"
)

// maxImportReportKeys caps the number of distinct property keys an import reports. The report is
// returned in the response and stored on the background job, so a file whose records carry many
// different keys must not make it grow with the file.
const maxImportReportKeys = 1000

// importKeyReport collects the property keys found in the records of a JSON or GeoJSON import,
// so the import result can say which keys were saved to a field and which were not, the same
// way the CSV column report does for headers.
type importKeyReport map[string]struct{}

// add records the property keys of one record. For GeoJSON these are the keys of the feature's
// "properties" object. The reserved "id" key carries the item identifier and is not reported.
// Once maxImportReportKeys keys are collected, new keys are no longer recorded.
func (r importKeyReport) add(record map[string]any, isGeoJSON bool) {
	props := record
	if isGeoJSON {
		props, _ = record["properties"].(map[string]any)
	}
	for k := range props {
		if k == "id" || len(r) >= maxImportReportKeys {
			continue
		}
		r[k] = struct{}{}
	}
}

// columns reports each collected key, sorted by name, as matched or skipped. Keys are matched
// against the model's top-level schema only: imported values are saved as top-level fields, so a
// key that names only a group or metadata field is dropped on save and is reported as skipped.
func (r importKeyReport) columns(s *schema.Schema) []interfaces.ImportColumnResult {
	return lo.Map(slices.Sorted(maps.Keys(r)), func(k string, _ int) interfaces.ImportColumnResult {
		key := id.NewKey(k)
		if key.IsValid() {
			if f := s.FieldByIDOrKey(nil, &key); f != nil {
				return matchedImportColumn(k, f)
			}
		}
		return skippedPropertyColumn(k)
	})
}

func skippedPropertyColumn(key string) interfaces.ImportColumnResult {
	return interfaces.ImportColumnResult{
		Header: key,
		Status: interfaces.ImportColumnStatusSkipped,
		Reason: new(fmt.Sprintf("no matching schema field for property '%s'", key)),
	}
}
