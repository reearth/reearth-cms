package interactor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/job"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/rbac"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/task"
	"github.com/reearth/reearth-cms/server/pkg/utils"
	"github.com/reearth/reearthx/log"
	"github.com/reearth/reearthx/rerror"
	"github.com/samber/lo"
)

var chunkSize = 1 * 1000

// chunkByteLimit closes an async import chunk early once this many input bytes have been read,
// so files with few but large records (e.g. detailed GeoJSON polygons) are not decoded all at once
var chunkByteLimit int64 = 8 << 20

// region ImportRes

type ImportRes interfaces.ImportItemsResponse

func NewImportRes() ImportRes {
	return ImportRes{
		Total:     0,
		Inserted:  0,
		Updated:   0,
		Ignored:   0,
		NewFields: nil,
		Columns:   nil,
	}
}

func (ir *ImportRes) ItemInserted() {
	ir.Inserted++
	ir.Total++
}

func (ir *ImportRes) ItemUpdated() {
	ir.Updated++
	ir.Total++
}

func (ir *ImportRes) ItemSkipped() {
	ir.Ignored++
	ir.Total++
}

func (ir *ImportRes) FieldAdded(f *schema.Field) {
	ir.NewFields = append(ir.NewFields, f)
}

func (ir *ImportRes) SetColumns(columns []interfaces.ImportColumnResult) {
	ir.Columns = columns
}

func (ir *ImportRes) Into() interfaces.ImportItemsResponse {
	return interfaces.ImportItemsResponse{
		Total:     ir.Total,
		Inserted:  ir.Inserted,
		Updated:   ir.Updated,
		Ignored:   ir.Ignored,
		NewFields: ir.NewFields,
		Columns:   ir.Columns,
	}
}

// endregion

func (i Item) Import(ctx context.Context, param interfaces.ImportItemsParam, operator *usecase.Operator) (interfaces.ImportItemsResponse, error) {
	res := NewImportRes()
	if operator.AcOperator.User == nil && operator.Integration == nil {
		return res.Into(), interfaces.ErrInvalidOperator
	}

	s := param.SP.Schema()
	if !operator.IsWritableWorkspace(s.Workspace()) {
		return res.Into(), interfaces.ErrOperationDenied
	}
	if err := doCheckPermission(ctx, i.gateways, rbac.ResourceItem, rbac.ActionImport, s.Workspace()); err != nil {
		return res.Into(), err
	}

	lr := &io.LimitedReader{R: param.Reader, N: interfaces.MaxImportFileSize + 1}
	param.Reader = lr

	prj, err := i.repos.Project.FindByID(ctx, s.Project())
	if err != nil {
		return res.Into(), err
	}

	m, err := i.repos.Model.FindByID(ctx, param.ModelID)
	if err != nil {
		return res.Into(), err
	}

	// Handle CSV format separately
	if param.Format == interfaces.ImportFormatTypeCSV {
		return i.importCSV(ctx, prj, m, s, param, &res, operator)
	}

	// guess schema fields from first object
	if param.MutateSchema {
		rr := utils.NewReplyReader(param.Reader)
		guessedFields, err := s.GuessSchemaFieldFromJson(rr.Partial, param.Format == interfaces.ImportFormatTypeGeoJSON, false)
		if err != nil {
			return res.Into(), fmt.Errorf("error guessing schema fields: %v", err)
		}
		param.Reader = rr.Full

		fields, err := i.updateSchema(ctx, s, createFieldParamsFrom(guessedFields, s.ID()))
		if err != nil {
			return res.Into(), fmt.Errorf("error saving schema fields: %v", err)
		}

		for _, f := range fields {
			res.FieldAdded(f)
		}
	}

	decoder := json.NewDecoder(param.Reader)

	// For FeatureCollection, skip to the features array
	if param.Format == interfaces.ImportFormatTypeGeoJSON {
		// Skip tokens until we find "features"
		for {
			token, err := decoder.Token()
			if err != nil {
				if lr.N == 0 {
					return res.Into(), interfaces.ErrImportFileTooLarge
				}
				return res.Into(), fmt.Errorf("error reading token: %v", err)
			}
			if str, ok := token.(string); ok && str == "features" {
				break
			}
		}
	}

	// Read the opening bracket of array
	if t, err := decoder.Token(); err != nil || t != json.Delim('[') {
		if err != nil {
			if lr.N == 0 {
				return res.Into(), interfaces.ErrImportFileTooLarge
			}
			return res.Into(), fmt.Errorf("error reading array start: %v", err)
		}
		return res.Into(), fmt.Errorf("expected array start, got %v", t)
	}

	isGeoJSON := param.Format == interfaces.ImportFormatTypeGeoJSON
	keys := importKeyReport{}
	count, totalCount, jsonChunk := 0, 0, make([]map[string]any, 0)
	for decoder.More() {
		count++
		totalCount++

		// Check max record limit
		if totalCount > interfaces.MaxImportRecordCount {
			return res.Into(), interfaces.ErrImportTooManyRecords
		}

		var obj map[string]any
		if err := decoder.Decode(&obj); err != nil {
			if lr.N == 0 {
				return res.Into(), interfaces.ErrImportFileTooLarge
			}
			return res.Into(), fmt.Errorf("error decoding JSON object: %v", err)
		}
		if lr.N == 0 {
			return res.Into(), interfaces.ErrImportFileTooLarge
		}
		keys.add(obj, isGeoJSON)
		jsonChunk = append(jsonChunk, obj)

		if count == chunkSize || !decoder.More() {
			items, err := itemsParamsFrom(jsonChunk, isGeoJSON, param.GeoField, param.SP)
			if err != nil {
				return res.Into(), err
			}
			err = i.saveChunk(ctx, prj, m, s, param, items, &res, operator)
			if err != nil {
				return res.Into(), err
			}
			log.Printf("chunk with %d items saved.", count)
			count, jsonChunk = 0, nil
		}
	}
	res.SetColumns(keys.columns(s))
	return res.Into(), nil
}

func createFieldParamsFrom(guessedFields []schema.GuessFieldData, sId id.SchemaID) []interfaces.CreateFieldParam {
	return lo.Map(guessedFields, func(gf schema.GuessFieldData, _ int) interfaces.CreateFieldParam {
		return interfaces.CreateFieldParam{
			ModelID:     nil,
			SchemaID:    sId,
			Type:        gf.Type,
			Name:        gf.Name,
			Description: new("auto created by json/geoJson import"),
			Key:         gf.Key,
			// type property is not supported in import
			TypeProperty: nil,
		}
	})
}

func (i Item) TriggerImportJob(ctx context.Context, aId id.AssetID, mId id.ModelID, format, strategy, geoFieldKey string, mutateSchema bool, operator *usecase.Operator) error {
	if operator.AcOperator.User == nil && operator.Integration == nil {
		return interfaces.ErrInvalidOperator
	}

	m, err := i.repos.Model.FindByID(ctx, mId)
	if err != nil {
		return err
	}
	if err := i.checkPermissions(ctx, rbac.ActionImport, id.ProjectIDList{m.Project()}); err != nil {
		return err
	}

	if i.gateways.TaskRunner == nil {
		log.Info("item: import skipped because task runner is not configured")
		return nil
	}

	taskPayload := task.ImportPayload{
		ModelId:          mId.String(),
		AssetId:          aId.String(),
		Format:           format,
		GeometryFieldKey: geoFieldKey,
		Strategy:         strategy,
		MutateSchema:     mutateSchema,
	}
	if operator.AcOperator.User != nil {
		taskPayload.UserId = operator.AcOperator.User.String()
	}
	if operator.Integration != nil {
		taskPayload.IntegrationId = operator.Integration.String()
	}

	if err := i.gateways.TaskRunner.Run(ctx, taskPayload.Payload()); err != nil {
		return fmt.Errorf("failed to trigger import event: %w", err)
	}

	log.Info("item: successfully triggered import event")
	return nil
}

func (i Item) ImportAsync(ctx context.Context, param interfaces.ImportItemsAsyncParam, operator *usecase.Operator) (id.JobID, error) {
	if operator.AcOperator.User == nil && operator.Integration == nil {
		return id.JobID{}, interfaces.ErrInvalidOperator
	}

	s := param.SP.Schema()
	if !operator.IsWritableWorkspace(s.Workspace()) {
		return id.JobID{}, interfaces.ErrOperationDenied
	}
	if err := doCheckPermission(ctx, i.gateways, rbac.ResourceItem, rbac.ActionImport, s.Workspace()); err != nil {
		return id.JobID{}, err
	}

	// Buffer the file content before starting the goroutine.
	// The original reader (from HTTP multipart) will be invalid after the request completes.
	// LimitReader enforces the 100 MB cap regardless of the Content-Length header.
	lr := io.LimitReader(param.Reader, interfaces.MaxImportFileSize+1)
	fileData, err := io.ReadAll(lr)
	if err != nil {
		return id.JobID{}, fmt.Errorf("failed to read import file: %w", err)
	}
	if int64(len(fileData)) > interfaces.MaxImportFileSize {
		return id.JobID{}, interfaces.ErrImportFileTooLarge
	}

	// Create import payload
	geoFieldKey := ""
	if param.GeoField != nil {
		geoFieldKey = *param.GeoField
	}
	payload := &job.ImportPayload{
		ModelID:      param.ModelID.String(),
		Format:       string(param.Format),
		Strategy:     string(param.Strategy),
		GeoFieldKey:  geoFieldKey,
		MutateSchema: param.MutateSchema,
	}
	payloadJSON, err := payload.ToJSON()
	if err != nil {
		return id.JobID{}, fmt.Errorf("failed to serialize import payload: %w", err)
	}

	// Create job
	jb := job.New().
		NewID().
		Type(job.TypeImport).
		Project(s.Project()).
		Payload(payloadJSON)

	if operator.AcOperator.User != nil {
		jb = jb.User(*operator.AcOperator.User)
	}
	if operator.Integration != nil {
		jb = jb.Integration(*operator.Integration)
	}

	j, err := jb.Build()
	if err != nil {
		return id.JobID{}, fmt.Errorf("failed to create job: %w", err)
	}

	// Save job
	if err := i.repos.Job.Save(ctx, j); err != nil {
		return id.JobID{}, fmt.Errorf("failed to save job: %w", err)
	}

	// Create a new param with buffered reader for the goroutine
	asyncParam := param
	asyncParam.Reader = bytes.NewReader(fileData)

	// Launch background processing
	go i.runImportJob(j.ID(), asyncParam, operator)

	log.Infof("item: import job %s created", j.ID())
	return j.ID(), nil
}

func (i Item) runImportJob(jobID id.JobID, param interfaces.ImportItemsAsyncParam, operator *usecase.Operator) {
	ctx := context.Background()

	// Load job and mark as in progress
	j, err := i.repos.Job.FindByID(ctx, jobID)
	if err != nil {
		log.Errorf("item: import job %s failed to load: %v", jobID, err)
		return
	}

	j.Start()
	if err := i.repos.Job.Save(ctx, j); err != nil {
		log.Errorf("item: import job %s failed to update status: %v", jobID, err)
		return
	}

	// Publish initial IN_PROGRESS state
	if i.gateways.JobPubSub != nil {
		_ = i.gateways.JobPubSub.Publish(ctx, jobID, j.State())
	}

	// Convert async param to sync param
	syncParam := interfaces.ImportItemsParam(param)

	// Run the import with progress tracking
	res, err := i.importWithProgress(ctx, j, syncParam, operator)
	if err != nil {
		// Check if cancelled
		j, _ = i.repos.Job.FindByID(ctx, jobID)
		if j != nil && j.IsCancelled() {
			// Publish CANCELLED state
			if i.gateways.JobPubSub != nil {
				_ = i.gateways.JobPubSub.Publish(ctx, jobID, j.State())
			}
			log.Infof("item: import job %s was cancelled", jobID)
			return
		}

		// Mark as failed
		if j != nil {
			j.Fail(err.Error())
			if saveErr := i.repos.Job.Save(ctx, j); saveErr != nil {
				log.Errorf("item: import job %s failed to save error: %v", jobID, saveErr)
			}
			// Publish FAILED state
			if i.gateways.JobPubSub != nil {
				_ = i.gateways.JobPubSub.Publish(ctx, jobID, j.State())
			}
		}
		log.Errorf("item: import job %s failed: %v", jobID, err)
		return
	}

	// Mark as completed
	result := &job.ImportResult{
		Total:    res.Total,
		Inserted: res.Inserted,
		Updated:  res.Updated,
		Ignored:  res.Ignored,
		Columns:  toJobImportColumns(res.Columns),
	}
	resultJSON, _ := result.ToJSON()

	j, _ = i.repos.Job.FindByID(ctx, jobID)
	if j != nil {
		j.Complete(resultJSON)
		if err := i.repos.Job.Save(ctx, j); err != nil {
			log.Errorf("item: import job %s failed to save completion: %v", jobID, err)
		}
		// Publish COMPLETED state
		if i.gateways.JobPubSub != nil {
			_ = i.gateways.JobPubSub.Publish(ctx, jobID, j.State())
		}
	}

	// Cleanup subscription
	if i.gateways.JobPubSub != nil {
		i.gateways.JobPubSub.Unsubscribe(jobID)
	}

	log.Infof("item: import job %s completed: total=%d inserted=%d updated=%d ignored=%d",
		jobID, res.Total, res.Inserted, res.Updated, res.Ignored)
}

func toJobImportColumns(columns []interfaces.ImportColumnResult) []job.ImportColumnResult {
	if len(columns) == 0 {
		return nil
	}
	return lo.Map(columns, func(c interfaces.ImportColumnResult, _ int) job.ImportColumnResult {
		return job.ImportColumnResult{
			Header:         c.Header,
			Status:         string(c.Status),
			SchemaFieldKey: c.SchemaFieldKey,
			Reason:         c.Reason,
		}
	})
}

func (i Item) importWithProgress(ctx context.Context, j *job.Job, param interfaces.ImportItemsParam, operator *usecase.Operator) (interfaces.ImportItemsResponse, error) {
	res := NewImportRes()

	s := param.SP.Schema()

	prj, err := i.repos.Project.FindByID(ctx, s.Project())
	if err != nil {
		return res.Into(), err
	}

	m, err := i.repos.Model.FindByID(ctx, param.ModelID)
	if err != nil {
		return res.Into(), err
	}

	// The file is read twice (count, then import), so the reader must be rewindable
	src, ok := param.Reader.(io.ReadSeeker)
	if !ok {
		return res.Into(), fmt.Errorf("import reader does not support being read twice")
	}

	// Handle CSV format separately
	if param.Format == interfaces.ImportFormatTypeCSV {
		return i.importCSVWithProgress(ctx, j, prj, m, s, param, src, &res, operator)
	}

	isGeoJSON := param.Format == interfaces.ImportFormatTypeGeoJSON

	// First pass: count items without keeping them in memory.
	// Runs before the schema is mutated so a rejected file leaves the schema untouched.
	decoder, err := openJSONArray(src, isGeoJSON)
	if err != nil {
		return res.Into(), err
	}

	totalCount := 0
	for decoder.More() {
		totalCount++
		if totalCount > interfaces.MaxImportRecordCount {
			return res.Into(), interfaces.ErrImportTooManyRecords
		}
		var obj json.RawMessage
		if err := decoder.Decode(&obj); err != nil {
			return res.Into(), fmt.Errorf("error decoding JSON object: %v", err)
		}
		// Reject non-object records here so the import fails before any chunk is saved
		if len(obj) == 0 || (obj[0] != '{' && obj[0] != 'n') {
			return res.Into(), fmt.Errorf("error decoding JSON object: record %d is not an object", totalCount)
		}
	}

	// guess schema fields from first object
	if param.MutateSchema {
		if err := rewind(src); err != nil {
			return res.Into(), err
		}
		guessedFields, err := s.GuessSchemaFieldFromJson(src, isGeoJSON, false)
		if err != nil {
			return res.Into(), fmt.Errorf("error guessing schema fields: %v", err)
		}

		fields, err := i.updateSchema(ctx, s, createFieldParamsFrom(guessedFields, s.ID()))
		if err != nil {
			return res.Into(), fmt.Errorf("error saving schema fields: %v", err)
		}

		for _, f := range fields {
			res.FieldAdded(f)
		}
	}

	// Second pass: re-read the file and save items chunk by chunk
	if err := rewind(src); err != nil {
		return res.Into(), err
	}
	decoder, err = openJSONArray(src, isGeoJSON)
	if err != nil {
		return res.Into(), err
	}

	keys := importKeyReport{}
	processed, jsonChunk, chunkStart := 0, make([]map[string]any, 0), decoder.InputOffset()
	for decoder.More() {
		// Check for cancellation before decoding a new chunk
		if len(jsonChunk) == 0 {
			if _, err := i.activeImportJob(ctx, j.ID()); err != nil {
				return res.Into(), err
			}
		}

		var obj map[string]any
		if err := decoder.Decode(&obj); err != nil {
			return res.Into(), fmt.Errorf("error decoding JSON object: %v", err)
		}
		keys.add(obj, isGeoJSON)
		jsonChunk = append(jsonChunk, obj)

		if len(jsonChunk) == chunkSize || decoder.InputOffset()-chunkStart >= chunkByteLimit || !decoder.More() {
			if err := i.saveChunkWithProgress(ctx, j.ID(), prj, m, s, param, jsonChunk, processed, totalCount, &res, operator); err != nil {
				return res.Into(), err
			}
			processed += len(jsonChunk)
			jsonChunk, chunkStart = nil, decoder.InputOffset()
		}
	}
	res.SetColumns(keys.columns(s))
	return res.Into(), nil
}

func rewind(r io.ReadSeeker) error {
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("error rewinding import data: %v", err)
	}
	return nil
}

// activeImportJob reloads the import job, returning an error if it has been cancelled
func (i Item) activeImportJob(ctx context.Context, jID id.JobID) (*job.Job, error) {
	j, err := i.repos.Job.FindByID(ctx, jID)
	if err != nil {
		log.Warnf("item: import job %s failed to check cancellation status: %v", jID, err)
		return nil, nil
	}
	if j != nil && j.IsCancelled() {
		return nil, fmt.Errorf("job cancelled")
	}
	return j, nil
}

// saveChunkWithProgress saves one chunk of an async import and records the job's progress.
// processed is the number of records saved before this chunk.
func (i Item) saveChunkWithProgress(ctx context.Context, jID id.JobID, prj *project.Project, m *model.Model, s *schema.Schema, param interfaces.ImportItemsParam, chunk []map[string]any, processed, totalCount int, res *ImportRes, operator *usecase.Operator) error {
	items, err := itemsParamsFrom(chunk, param.Format == interfaces.ImportFormatTypeGeoJSON, param.GeoField, param.SP)
	if err != nil {
		return err
	}
	if err := i.saveChunk(ctx, prj, m, s, param, items, res, operator); err != nil {
		return err
	}

	// Publish progress
	progress := job.NewProgress(processed+len(chunk), totalCount)
	state := job.NewState(job.StatusInProgress, &progress, "")
	if i.gateways.JobPubSub != nil {
		if err := i.gateways.JobPubSub.Publish(ctx, jID, state); err != nil {
			log.Warnf("item: failed to publish job %s progress: %v", jID, err)
		}
	}

	// Update job progress on a freshly loaded job, so a cancellation made while
	// the chunk was being saved is not overwritten
	j, err := i.activeImportJob(ctx, jID)
	if err != nil {
		return err
	}
	if j != nil {
		j.SetProgress(progress)
		if err := i.repos.Job.Save(ctx, j); err != nil {
			log.Errorf("item: import job %s failed to update progress: %v", jID, err)
		}
	}

	log.Printf("chunk with %d items saved.", len(chunk))
	return nil
}

// openJSONArray returns a decoder positioned just inside the array of records
// (the top-level array for JSON, the "features" array for GeoJSON).
func openJSONArray(r io.Reader, isGeoJSON bool) (*json.Decoder, error) {
	decoder := json.NewDecoder(r)

	// For FeatureCollection, skip to the features array
	if isGeoJSON {
		for {
			token, err := decoder.Token()
			if err != nil {
				return nil, fmt.Errorf("error reading token: %v", err)
			}
			if str, ok := token.(string); ok && str == "features" {
				break
			}
		}
	}

	// Read the opening bracket of array
	if t, err := decoder.Token(); err != nil || t != json.Delim('[') {
		if err != nil {
			return nil, fmt.Errorf("error reading array start: %v", err)
		}
		return nil, fmt.Errorf("expected array start, got %v", t)
	}
	return decoder, nil
}

func (i Item) saveChunk(ctx context.Context, _ *project.Project, m *model.Model, s *schema.Schema, param interfaces.ImportItemsParam, items []interfaces.ImportItemParam, res *ImportRes, operator *usecase.Operator) error {
	itemsIds := lo.FilterMap(items, func(i interfaces.ImportItemParam, _ int) (item.ID, bool) {
		if i.ItemId != nil {
			return *i.ItemId, true
		}
		return item.ID{}, false
	})
	oldItems, err := i.repos.Item.FindByIDs(ctx, itemsIds, nil)
	if err != nil {
		return err
	}

	metaItemsIds := lo.FilterMap(items, func(i interfaces.ImportItemParam, _ int) (item.ID, bool) {
		if i.MetadataID != nil {
			return *i.MetadataID, true
		}
		return item.ID{}, false
	})
	oldMetaItems, err := i.repos.Item.FindByIDs(ctx, metaItemsIds, nil)
	if err != nil {
		return err
	}

	isMetadata := m.Metadata() != nil && s.ID() == *m.Metadata()

	type itemChanges struct {
		oldFields item.Fields
		action    interfaces.ImportStrategyType
	}
	f := func(ctx context.Context) (item.List, map[item.ID]itemChanges, error) {
		itemsToSave := item.List{}
		itemsEvent := map[item.ID]itemChanges{}

		for _, itemParam := range items {

			var oldItem *item.Item
			if itemParam.ItemId != nil {
				if itm := oldItems.Item(*itemParam.ItemId); itm != nil {
					oldItem = itm.Value()
				}
			}

			//// strategy: insert. 	item: exists  				=> ignore
			//if param.Strategy == interfaces.ImportStrategyTypeInsert && oldItem != nil {
			//	res.ItemSkipped()
			//	continue
			//}

			// strategy: update. 	item: not exists 			=> ignore
			if param.Strategy == interfaces.ImportStrategyTypeUpdate && oldItem == nil {
				res.ItemSkipped()
				continue
			}

			action := param.Strategy
			if action == interfaces.ImportStrategyTypeUpsert {
				if oldItem != nil {
					action = interfaces.ImportStrategyTypeUpdate
				} else {
					action = interfaces.ImportStrategyTypeInsert
				}
			}

			// strategy: update. 	item: exists & !permission 	=> error
			if action == interfaces.ImportStrategyTypeUpdate && !operator.CanUpdate(oldItem) {
				return nil, nil, interfaces.ErrOperationDenied
			}

			// TODO: more validation
			// 	schema: immutable. 	field: not exists 			=> ignore
			// 	schema: x. 			field: type mismatch 		=> ignore

			var it *item.Item
			if action == interfaces.ImportStrategyTypeInsert {
				ib := item.New().
					NewID().
					Schema(s.ID()).
					IsMetadata(isMetadata).
					Project(s.Project()).
					Model(m.ID())

				if operator.AcOperator.User != nil {
					ib = ib.User(*operator.AcOperator.User)
				}
				if operator.Integration != nil {
					ib = ib.Integration(*operator.Integration)
				}

				it, err = ib.Build()
				if err != nil {
					return nil, nil, err
				}
			} else {
				it = oldItem
				if operator.AcOperator.User != nil {
					it.SetUpdatedByUser(*operator.AcOperator.User)
				} else if operator.Integration != nil {
					it.SetUpdatedByIntegration(*operator.Integration)
				}

				// TODO: check if we should handel the version
				//  A: do not check
			}

			var mi item.Versioned
			if itemParam.MetadataID != nil {
				mi = oldMetaItems.Item(*itemParam.MetadataID)
				if m.Metadata() == nil || *m.Metadata() != mi.Value().Schema() {
					return nil, nil, interfaces.ErrMetadataMismatch
				}

				if it.MetadataItem() != nil && *it.MetadataItem() != *itemParam.MetadataID {
					return nil, nil, interfaces.ErrMetadataMismatch
				}
				it.SetMetadataItem(*itemParam.MetadataID)

				if mi.Value().OriginalItem() != nil && *mi.Value().OriginalItem() != it.ID() {
					return nil, nil, interfaces.ErrMetadataMismatch
				}
				mi.Value().SetOriginalItem(it.ID())
				itemsToSave = append(itemsToSave, mi.Value())
			}

			var uniqueTarget *item.Item
			if action != interfaces.ImportStrategyTypeInsert {
				uniqueTarget = it.Clone()
			}
			oldFields := it.Fields()
			if action == interfaces.ImportStrategyTypeInsert {
				it.AttachDefault(&param.SP)
			}

			changed, fieldErrs, err := it.ApplyInput(itemParam.Fields, &param.SP)
			if err != nil {
				return nil, nil, err
			}

			uniqueFields := changed
			if action == interfaces.ImportStrategyTypeInsert {
				uniqueFields = it.Fields()
			}
			uniqueErrs, err := i.uniqueFieldErrors(ctx, uniqueFields, &param.SP, m.ID(), uniqueTarget, fieldErrs.Keys())
			if err != nil {
				return nil, nil, err
			}
			if errs := slices.Concat(fieldErrs, uniqueErrs); !errs.Empty() {
				return nil, nil, errs
			}

			if err = i.handleReferenceFields(ctx, *s, it, oldFields); err != nil {
				return nil, nil, err
			}

			itemsToSave = append(itemsToSave, it)

			if isMetadata {
				continue
			}
			itemsEvent[it.ID()] = itemChanges{
				oldFields: oldFields,
				action:    action,
			}

			if action == interfaces.ImportStrategyTypeInsert {
				res.ItemInserted()
			} else {
				res.ItemUpdated()
			}
		}
		if err := i.repos.Item.SaveAll(ctx, itemsToSave); err != nil {
			return nil, nil, err
		}
		return itemsToSave, itemsEvent, nil
	}

	_, _, err = Run2(ctx, operator, i.repos, Usecase().Transaction(), f)
	if err != nil {
		return err
	}

	//  TODO: create ItemsImported event

	return err
}

func (i Item) updateSchema(ctx context.Context, s *schema.Schema, params []interfaces.CreateFieldParam) (schema.FieldList, error) {
	var fields schema.FieldList
	for _, fieldParam := range params {
		if fieldParam.Key == "" || s.HasFieldByKey(fieldParam.Key) {
			return nil, schema.ErrInvalidKey
		}

		f, err := schema.NewFieldWithDefaultProperty(fieldParam.Type).
			NewID().
			Unique(fieldParam.Unique).
			Multiple(fieldParam.Multiple).
			Required(fieldParam.Required).
			Name(fieldParam.Name).
			Description(lo.FromPtr(fieldParam.Description)).
			Key(id.NewKey(fieldParam.Key)).
			DefaultValue(fieldParam.DefaultValue).
			Build()
		if err != nil {
			return nil, err
		}

		s.AddField(f)
		fields = append(fields, f)
	}
	err := i.repos.Schema.Save(ctx, s)
	if err != nil {
		return nil, err
	}
	log.Infof("schema %s updated, %v new field saved.", s.ID(), len(params))
	return fields, nil
}

func itemsParamsFrom(chunk []map[string]any, isGeoJson bool, geoField *string, sp schema.Package) ([]interfaces.ImportItemParam, error) {
	if isGeoJson && geoField == nil {
		return nil, rerror.ErrInvalidParams
	}
	params := make([]interfaces.ImportItemParam, 0)
	for _, o := range chunk {
		param := interfaces.ImportItemParam{}
		if isGeoJson {
			if geoField == nil {
				return nil, rerror.ErrInvalidParams
			}

			geoFieldKey := id.NewKey(*geoField)
			if !geoFieldKey.IsValid() {
				return nil, rerror.ErrInvalidParams
			}
			geoFieldId := id.FieldIDFromRef(geoField)
			// Resolve against the model's top-level schema only: the geometry is written as a
			// top-level field (Group: nil), so a field from a group or meta schema would be
			// accepted here and then silently dropped when the item is saved.
			f := sp.Schema().FieldByIDOrKey(geoFieldId, &geoFieldKey)
			if f == nil || !f.IsGeometryField() {
				return nil, rerror.ErrInvalidParams
			}

			if g := o["geometry"]; g != nil {
				v, err := json.Marshal(g)
				if err != nil {
					return nil, rerror.ErrInvalidParams
				}
				param.Fields = append(param.Fields, item.FieldInput{
					Field: f.ID().Ref(),
					Key:   f.Key().Ref(),
					Value: string(v),
					// Group is not supported
					Group: nil,
				})
			}

			// GeoJSON allows a feature without properties ("properties": null or missing):
			// import its geometry instead of dropping the whole feature.
			props, ok := o["properties"].(map[string]any)
			if !ok && o["properties"] != nil {
				continue
			}
			o = props
		}
		for k, v := range o {
			if k == "id" {
				var iId *id.ItemID
				idStr, ok := v.(string)
				if !ok {
					continue
				}
				iId = id.ItemIDFromRef(&idStr)
				if iId == nil || iId.IsEmpty() || iId.IsNil() {
					continue
				}
				param.ItemId = iId
				continue
			}
			key := id.NewKey(k)
			if !key.IsValid() {
				return nil, rerror.ErrInvalidParams
			}

			param.Fields = append(param.Fields, item.FieldInput{
				Field: nil,
				Key:   key.Ref(),
				Value: v,
				// Group is not supported
				Group: nil,
			})
		}
		params = append(params, param)
	}
	return params, nil
}
