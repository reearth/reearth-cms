package interactor

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"time"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/job"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearthx/log"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

func newCSVReader(r io.Reader) (*csv.Reader, *io.LimitedReader) {
	lr := &io.LimitedReader{R: r, N: interfaces.MaxImportFileSize + 1}
	return csv.NewReader(transform.NewReader(lr, unicode.BOMOverride(transform.Nop))), lr
}

// importCSV handles CSV format import (synchronous)
func (i Item) importCSV(ctx context.Context, prj *project.Project, m *model.Model, s *schema.Schema, param interfaces.ImportItemsParam, res *ImportRes, operator *usecase.Operator) (interfaces.ImportItemsResponse, error) {
	reader, lr := newCSVReader(param.Reader)

	// Read header row
	headers, err := reader.Read()
	if err != nil {
		if err == io.EOF {
			// Empty file - just headers or nothing
			return res.Into(), nil
		}
		return res.Into(), fmt.Errorf("error reading CSV header: %v", err)
	}

	// Build field map from headers to schema fields
	fieldMap, columns := buildFieldMap(headers, param.SP)
	res.SetColumns(columns)

	count, totalCount := 0, 0
	csvChunk := make([]map[string]any, 0)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return res.Into(), fmt.Errorf("error reading CSV row: %v", err)
		}

		if lr.N == 0 {
			return res.Into(), interfaces.ErrImportFileTooLarge
		}

		count++
		totalCount++

		if totalCount > interfaces.MaxImportRecordCount {
			return res.Into(), interfaces.ErrImportTooManyRecords
		}

		row := csvRowToMap(headers, record, fieldMap)
		csvChunk = append(csvChunk, row)

		if count == chunkSize {
			items, err := itemsParamsFrom(csvChunk, false, nil, param.SP)
			if err != nil {
				return res.Into(), err
			}
			err = i.saveChunk(ctx, prj, m, s, param, items, res, operator)
			if err != nil {
				return res.Into(), err
			}
			log.Printf("chunk with %d items saved.", count)
			count = 0
			csvChunk = nil
		}
	}

	// Process remaining records
	if len(csvChunk) > 0 {
		items, err := itemsParamsFrom(csvChunk, false, nil, param.SP)
		if err != nil {
			return res.Into(), err
		}
		err = i.saveChunk(ctx, prj, m, s, param, items, res, operator)
		if err != nil {
			return res.Into(), err
		}
		log.Printf("chunk with %d items saved.", len(csvChunk))
	}

	return res.Into(), nil
}

// importCSVWithProgress handles CSV format import with progress tracking (async)
func (i Item) importCSVWithProgress(ctx context.Context, j *job.Job, prj *project.Project, m *model.Model, s *schema.Schema, param interfaces.ImportItemsParam, src io.ReadSeeker, res *ImportRes, operator *usecase.Operator) (interfaces.ImportItemsResponse, error) {
	reader, lr := newCSVReader(src)

	// Read header row
	headers, err := reader.Read()
	if err != nil {
		if err == io.EOF {
			return res.Into(), nil
		}
		return res.Into(), fmt.Errorf("error reading CSV header: %v", err)
	}

	// Build field map from headers to schema fields
	fieldMap, columns := buildFieldMap(headers, param.SP)
	res.SetColumns(columns)

	// First pass: count rows without keeping them in memory
	totalCount := 0
	for {
		_, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return res.Into(), fmt.Errorf("error reading CSV row: %v", err)
		}
		if lr.N == 0 {
			return res.Into(), interfaces.ErrImportFileTooLarge
		}
		totalCount++
		if totalCount > interfaces.MaxImportRecordCount {
			return res.Into(), interfaces.ErrImportTooManyRecords
		}
	}

	// Second pass: rewind and save rows chunk by chunk
	if err := rewind(src); err != nil {
		return res.Into(), err
	}
	reader, _ = newCSVReader(src)
	if _, err := reader.Read(); err != nil { // re-consume the header row
		return res.Into(), fmt.Errorf("error reading CSV header: %v", err)
	}

	processed, csvChunk, chunkStart := 0, make([]map[string]any, 0), reader.InputOffset()
	for {
		// Check for cancellation before reading a new chunk
		if len(csvChunk) == 0 {
			if _, err := i.activeImportJob(ctx, j.ID()); err != nil {
				return res.Into(), err
			}
		}

		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return res.Into(), fmt.Errorf("error reading CSV row: %v", err)
		}
		csvChunk = append(csvChunk, csvRowToMap(headers, record, fieldMap))

		if len(csvChunk) == chunkSize || reader.InputOffset()-chunkStart >= chunkByteLimit {
			if err := i.saveChunkWithProgress(ctx, j.ID(), prj, m, s, param, csvChunk, processed, totalCount, res, operator); err != nil {
				return res.Into(), err
			}
			processed += len(csvChunk)
			csvChunk, chunkStart = nil, reader.InputOffset()
		}
	}

	// Process remaining records
	if len(csvChunk) > 0 {
		if err := i.saveChunkWithProgress(ctx, j.ID(), prj, m, s, param, csvChunk, processed, totalCount, res, operator); err != nil {
			return res.Into(), err
		}
	}

	return res.Into(), nil
}

// buildFieldMap creates a mapping from header column name to schema field, together with
// a per-header report of which columns were matched to a schema field and which were skipped.
// The reserved "id" column is left out of the report: it carries the item identifier, not field data.
// Headers are matched against the model's top-level schema fields only.
func buildFieldMap(headers []string, sp schema.Package) (map[string]*schema.Field, []interfaces.ImportColumnResult) {
	fieldMap := make(map[string]*schema.Field)
	columns := make([]interfaces.ImportColumnResult, 0, len(headers))
	for _, h := range headers {
		if h == "id" {
			continue
		}
		key := id.NewKey(h)
		if key.IsValid() {
			// CSV values are imported as top-level fields (no group), so only the model's
			// top-level schema is searched. Matching a group or meta schema field here would
			// report the column as matched while its values are silently dropped on save.
			if f := sp.Schema().FieldByIDOrKey(nil, &key); f != nil {
				fieldMap[h] = f
				columns = append(columns, matchedImportColumn(h, f))
				continue
			}
		}
		columns = append(columns, skippedCSVColumn(h))
	}
	return fieldMap, columns
}

func matchedImportColumn(header string, f *schema.Field) interfaces.ImportColumnResult {
	return interfaces.ImportColumnResult{
		Header:         header,
		Status:         interfaces.ImportColumnStatusMatched,
		SchemaFieldKey: new(f.Key().String()),
	}
}

func skippedCSVColumn(header string) interfaces.ImportColumnResult {
	return interfaces.ImportColumnResult{
		Header: header,
		Status: interfaces.ImportColumnStatusSkipped,
		Reason: new(fmt.Sprintf("no matching schema field for header '%s'", header)),
	}
}

// csvRowToMap converts a CSV row to a map with typed values
func csvRowToMap(headers []string, record []string, fieldMap map[string]*schema.Field) map[string]any {
	row := make(map[string]any)

	for i, header := range headers {
		if i >= len(record) {
			break
		}
		cellValue := record[i]

		if header == "id" {
			if cellValue != "" {
				row["id"] = cellValue
			}
			continue
		}

		if f, ok := fieldMap[header]; ok {
			typedValue := parseCSVValue(cellValue, f.Type())
			if typedValue != nil {
				row[header] = typedValue
			}
		} else {
			// Unknown field, store as string if not empty
			if cellValue != "" {
				row[header] = cellValue
			}
		}
	}

	return row
}

// parseCSVValue converts a CSV string value to the appropriate typed value
func parseCSVValue(s string, t value.Type) any {
	if s == "" {
		return nil
	}

	switch t {
	case value.TypeText, value.TypeTextArea, value.TypeRichText,
		value.TypeMarkdown, value.TypeSelect, value.TypeTag:
		return s

	case value.TypeURL:
		if u, err := url.Parse(s); err == nil {
			return u.String()
		}
		return nil

	case value.TypeInteger:
		if v, err := strconv.ParseInt(s, 10, 64); err == nil {
			return v
		}
		// Try parsing as float then truncate
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			return int64(v)
		}
		return nil

	case value.TypeNumber:
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			return v
		}
		return nil

	case value.TypeBool, value.TypeCheckbox:
		if v, err := strconv.ParseBool(s); err == nil {
			return v
		}
		return nil

	case value.TypeDateTime:
		// Try RFC3339 first (same format used in export)
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t
		}
		// Try RFC3339Nano as fallback
		if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			return t
		}
		return nil

	default:
		return s
	}
}
