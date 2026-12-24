package main

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/samber/lo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// referenceFieldModelClearDangling also removes values that point at an item that doesn't exist.
// They are only counted for now: readers already skip them, and the public API filter only needs wrong-model values gone.
const referenceFieldModelClearDangling = false

const referenceFieldModelBatchSize = 1000

// ReferenceFieldModel removes reference field values that point at an item of another model than the field's target model,
// in every version of every item. A field left without values is removed, like item.ClearField does.
// Values that point at an item that doesn't exist are counted, and removed only when referenceFieldModelClearDangling is set.
//
// Dry run only reports the counts.
func ReferenceFieldModel(ctx context.Context, dbURL, dbName string, wetRun bool) error {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(dbURL))
	if err != nil {
		return fmt.Errorf("db: failed to init client err: %w", err)
	}
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			fmt.Printf("Warning: failed to disconnect client: %v\n", err)
		}
	}()

	_, err = referenceFieldModel(ctx, client.Database(dbName), wetRun, referenceFieldModelClearDangling)
	return err
}

type referenceFieldModelResult struct {
	WrongModel int // values that point at an item of another model
	Dangling   int // values that point at an item that doesn't exist
	Versions   int // item version documents with at least one value to remove
	Items      int // distinct items with at least one such version
}

func (r *referenceFieldModelResult) add(o referenceFieldModelResult) {
	r.WrongModel += o.WrongModel
	r.Dangling += o.Dangling
	r.Versions += o.Versions
	r.Items += o.Items
}

type referenceFieldModelItem struct {
	OID     primitive.ObjectID `bson:"_id"`
	ID      string             `bson:"id"`
	Project string             `bson:"project"`
	Schema  string             `bson:"schema"`
	Fields  []bson.M           `bson:"fields"`
}

func referenceFieldModel(ctx context.Context, db *mongo.Database, wetRun, clearDangling bool) (referenceFieldModelResult, error) {
	fmt.Println("=== Reference Field Model ===")

	targets, err := referenceFieldTargets(ctx, db.Collection("schema"))
	if err != nil {
		return referenceFieldModelResult{}, err
	}
	if len(targets) == 0 {
		fmt.Println("no reference fields found")
		return referenceFieldModelResult{}, nil
	}

	if err := printGroupsWithReferenceFields(ctx, db.Collection("group"), targets); err != nil {
		return referenceFieldModelResult{}, err
	}

	itemCol := db.Collection("item")
	cur, err := itemCol.Find(ctx,
		bson.M{
			"schema": bson.M{"$in": slices.Collect(maps.Keys(targets))},
			"fields": bson.M{"$elemMatch": bson.M{"f": bson.M{"$in": referenceFieldIDs(targets)}, "v.t": "reference"}},
		},
		options.Find().
			SetProjection(bson.M{"_id": 1, "id": 1, "project": 1, "schema": 1, "fields": 1}).
			// walk the _id index so a document updated by a wet run isn't returned again
			SetSort(bson.M{"_id": 1}).
			SetBatchSize(referenceFieldModelBatchSize),
	)
	if err != nil {
		return referenceFieldModelResult{}, fmt.Errorf("failed to find items: %w", err)
	}
	defer func() { _ = cur.Close(ctx) }()

	itemModelMap := map[string]string{} // item id -> model id; "" when the item doesn't exist
	processedItems := map[string]struct{}{}
	projects := map[string]*referenceFieldModelResult{}

	process := func(batch []referenceFieldModelItem) error {
		if err := loadItemModels(ctx, itemCol, batch, targets, itemModelMap); err != nil {
			return err
		}

		var updates []mongo.WriteModel
		for _, it := range batch {
			logPrefix := fmt.Sprintf("remove project=%s item=%s version=%s", it.Project, it.ID, it.OID.Hex())
			fields, res := cleanReferenceFields(it.Fields, targets[it.Schema], itemModelMap, clearDangling, logPrefix)
			if res.Versions > 0 {
				if _, ok := processedItems[it.ID]; !ok {
					processedItems[it.ID] = struct{}{}
					res.Items = 1
				}
				updates = append(updates, mongo.NewUpdateOneModel().
					SetFilter(bson.M{"_id": it.OID}).
					SetUpdate(bson.M{"$set": bson.M{"fields": fields}}))
			}
			if res == (referenceFieldModelResult{}) {
				continue
			}
			if projects[it.Project] == nil {
				projects[it.Project] = &referenceFieldModelResult{}
			}
			projects[it.Project].add(res)
		}

		if wetRun && len(updates) > 0 {
			return executeBatch(ctx, itemCol, updates)
		}
		return nil
	}

	batch := make([]referenceFieldModelItem, 0, referenceFieldModelBatchSize)
	for cur.Next(ctx) {
		var it referenceFieldModelItem
		if err := cur.Decode(&it); err != nil {
			return referenceFieldModelResult{}, fmt.Errorf("failed to decode item: %w", err)
		}
		batch = append(batch, it)
		if len(batch) == referenceFieldModelBatchSize {
			if err := process(batch); err != nil {
				return referenceFieldModelResult{}, err
			}
			batch = batch[:0]
		}
	}
	if err := cur.Err(); err != nil {
		return referenceFieldModelResult{}, fmt.Errorf("cursor error: %w", err)
	}
	if len(batch) > 0 {
		if err := process(batch); err != nil {
			return referenceFieldModelResult{}, err
		}
	}

	var total referenceFieldModelResult
	for _, p := range slices.Sorted(maps.Keys(projects)) {
		r := projects[p]
		fmt.Printf("project %s: wrong model: %d, dangling: %d, versions to update: %d, items: %d\n", p, r.WrongModel, r.Dangling, r.Versions, r.Items)
		total.add(*r)
	}
	fmt.Printf("total: wrong model: %d, dangling: %d (cleared: %t), versions to update: %d, items: %d\n",
		total.WrongModel, total.Dangling, clearDangling, total.Versions, total.Items)
	if !wetRun {
		fmt.Println("dry run: no changes made")
	}
	return total, nil
}

// referenceFieldTargets returns the target model of every reference field, by schema id and then field id.
// Field ids are not unique across schemas: a copied model's schema keeps the ids of the original's fields.
func referenceFieldTargets(ctx context.Context, col *mongo.Collection) (map[string]map[string]string, error) {
	cur, err := col.Find(ctx,
		bson.M{"fields.typeproperty.type": "reference"},
		options.Find().SetProjection(bson.M{"id": 1, "fields.id": 1, "fields.typeproperty": 1}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to find schemas: %w", err)
	}
	var schemas []Schema
	if err := cur.All(ctx, &schemas); err != nil {
		return nil, fmt.Errorf("failed to decode schemas: %w", err)
	}

	res := map[string]map[string]string{}
	for _, s := range schemas {
		for _, f := range s.Fields {
			if f == nil || f.TypeProperty == nil || f.TypeProperty.Type != "reference" || f.TypeProperty.Reference == nil {
				continue
			}
			if res[s.ID] == nil {
				res[s.ID] = map[string]string{}
			}
			res[s.ID][f.ID] = f.TypeProperty.Reference.Model
		}
	}
	return res, nil
}

// printGroupsWithReferenceFields prints every group whose schema has a reference field, and their number.
// Groups are not meant to have reference fields, so this migration doesn't clean the values of those fields.
// They must be handled before the public API stops filtering wrong-model references.
func printGroupsWithReferenceFields(ctx context.Context, col *mongo.Collection, targets map[string]map[string]string) error {
	cur, err := col.Find(ctx,
		bson.M{"schema": bson.M{"$in": slices.Collect(maps.Keys(targets))}},
		options.Find().SetProjection(bson.M{"id": 1, "project": 1, "schema": 1}).SetSort(bson.M{"_id": 1}),
	)
	if err != nil {
		return fmt.Errorf("failed to find groups: %w", err)
	}
	var groups []struct {
		ID      string `bson:"id"`
		Project string `bson:"project"`
		Schema  string `bson:"schema"`
	}
	if err := cur.All(ctx, &groups); err != nil {
		return fmt.Errorf("failed to decode groups: %w", err)
	}
	for _, g := range groups {
		fmt.Printf("group with reference fields: project=%s group=%s schema=%s fields=%d\n", g.Project, g.ID, g.Schema, len(targets[g.Schema]))
	}
	fmt.Printf("groups with reference fields: %d (their values are not checked)\n", len(groups))
	return nil
}

func referenceFieldIDs(targets map[string]map[string]string) []string {
	var ids []string
	for _, fields := range targets {
		ids = append(ids, slices.Collect(maps.Keys(fields))...)
	}
	return lo.Uniq(ids)
}

// loadItemModels adds to itemModelMap the model of every item the batch references that isn't loaded yet.
func loadItemModels(ctx context.Context, itemCol *mongo.Collection, batch []referenceFieldModelItem, targets map[string]map[string]string, itemModelMap map[string]string) error {
	var ids []string
	for _, it := range batch {
		for _, f := range it.Fields {
			vals, ok := referencedItemsIDs(f, targets[it.Schema])
			if !ok {
				continue
			}
			for _, v := range vals {
				if s, ok := v.(string); ok {
					if _, loaded := itemModelMap[s]; !loaded {
						ids = append(ids, s)
					}
				}
			}
		}
	}
	ids = lo.Uniq(ids)
	if len(ids) == 0 {
		return nil
	}

	cur, err := itemCol.Aggregate(ctx, mongo.Pipeline{
		// archive markers share the item id but have no modelid
		{{Key: "$match", Value: bson.M{"id": bson.M{"$in": ids}, "modelid": bson.M{"$type": "string"}}}},
		{{Key: "$group", Value: bson.M{"_id": "$id", "model": bson.M{"$first": "$modelid"}, "metadata": bson.M{"$first": "$ismetadata"}}}},
	})
	if err != nil {
		return fmt.Errorf("failed to find referenced items: %w", err)
	}
	var found []struct {
		ID       string `bson:"_id"`
		Model    string `bson:"model"`
		Metadata bool   `bson:"metadata"`
	}
	if err := cur.All(ctx, &found); err != nil {
		return fmt.Errorf("failed to decode referenced items: %w", err)
	}

	for _, id := range ids {
		itemModelMap[id] = ""
	}
	for _, f := range found {
		// a metadata item has its model's ID but isn't a content item of it, so it never matches a target
		if f.Metadata {
			itemModelMap[f.ID] = "metadata:" + f.Model
			continue
		}
		itemModelMap[f.ID] = f.Model
	}
	return nil
}

// referencedItemsIDs returns the values of f when it is a value of a known reference field.
func referencedItemsIDs(f bson.M, fieldModelMap map[string]string) (bson.A, bool) {
	fid, _ := f["f"].(string)
	if _, ok := fieldModelMap[fid]; !ok {
		return nil, false
	}
	v, _ := f["v"].(bson.M)
	if t, _ := v["t"].(string); t != "reference" {
		return nil, false
	}
	vals, _ := v["v"].(bson.A)
	return vals, true
}

// cleanReferenceFields returns fields without the values to remove, and counts the values.
// Versions is 1 when something was removed. Each removed value is printed after logPrefix, so it can be found and restored.
func cleanReferenceFields(fields []bson.M, fieldModelMap, itemModelMap map[string]string, clearDangling bool, logPrefix string) ([]bson.M, referenceFieldModelResult) {
	var res referenceFieldModelResult
	out := make([]bson.M, 0, len(fields))
	for _, f := range fields {
		refItemsIDs, ok := referencedItemsIDs(f, fieldModelMap)
		if !ok {
			out = append(out, f)
			continue
		}
		fieldID := f["f"].(string)
		fieldModel := fieldModelMap[fieldID]

		kept := make(bson.A, 0, len(refItemsIDs))
		for _, v := range refItemsIDs {
			s, ok := v.(string)
			itemModel, loaded := itemModelMap[s]
			switch {
			case !ok || !loaded || itemModel == fieldModel:
				kept = append(kept, v)
			case itemModel == "":
				res.Dangling++
				if !clearDangling {
					kept = append(kept, v)
					break
				}
				fmt.Printf("%s field=%s value=%s reason=dangling target=%s\n", logPrefix, fieldID, s, fieldModel)
			default:
				res.WrongModel++
				fmt.Printf("%s field=%s value=%s reason=wrong-model model=%s target=%s\n", logPrefix, fieldID, s, itemModel, fieldModel)
			}
		}

		switch {
		case len(kept) == len(refItemsIDs):
			out = append(out, f)
		case len(kept) > 0:
			v := f["v"].(bson.M)
			v["v"] = kept
			out = append(out, f)
		}
		if len(kept) != len(refItemsIDs) {
			res.Versions = 1
		}
	}
	return out, res
}
