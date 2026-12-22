package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/mongo/mongodoc"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// The value types of the Geometry Object and Geometry Editor fields, which are migrated to the Geometry field.
const (
	geometryObjectType = "geometryObject"
	geometryEditorType = "geometryEditor"
)

var geometryTypes = []string{geometryObjectType, geometryEditorType, string(value.TypeGeometry)}

// GeometryUnification converts Geometry Object and Geometry Editor fields and their values into Geometry fields.
// Values stored as GeoJSON strings become GeoJSON objects, and every Geometry value is saved with sorted keys,
// so that equal geometries are stored identically and the uniqueness query matches them.
// Members that a geometry must not have are removed, because older values were stored without this check.
// Values that do not pass the Geometry validation and duplicates in unique fields are converted and reported.
func GeometryUnification(ctx context.Context, dbURL, dbName string, wetRun bool) error {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(dbURL))
	if err != nil {
		return fmt.Errorf("db: failed to init client err: %w", err)
	}
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			fmt.Printf("Warning: failed to disconnect client: %v\n", err)
		}
	}()

	if !wetRun {
		fmt.Println("dry run: nothing is written")
	}
	sum, err := runGeometryUnification(ctx, client.Database(dbName), wetRun)
	if err != nil {
		return err
	}
	sum.print()
	return nil
}

func runGeometryUnification(ctx context.Context, db *mongo.Database, wetRun bool) (*geometrySummary, error) {
	sum := newGeometrySummary()
	fields, err := migrateGeometrySchemas(ctx, db.Collection("schema"), sum, wetRun)
	if err != nil {
		return nil, fmt.Errorf("schema migration failed: %w", err)
	}
	if err := migrateGeometryItems(ctx, db.Collection("item"), fields, sum, wetRun); err != nil {
		return nil, fmt.Errorf("item migration failed: %w", err)
	}
	return sum, nil
}

type geometrySchemaDocument struct {
	ObjectID  primitive.ObjectID `bson:"_id"`
	ID        string             `bson:"id"`
	Workspace string             `bson:"workspace"`
	Project   string             `bson:"project"`
	Fields    []struct {
		ID           string                  `bson:"id"`
		Key          string                  `bson:"key"`
		Unique       bool                    `bson:"unique"`
		DefaultValue *mongodoc.ValueDocument `bson:"defaultvalue"`
		TypeProperty struct {
			Type string `bson:"type"`
		} `bson:"typeproperty"`
	} `bson:"fields"`
}

type geometryField struct {
	schema string
	key    string
	unique bool
}

// migrateGeometrySchemas converts the fields and their default values, and returns the geometry fields by ID.
func migrateGeometrySchemas(ctx context.Context, col *mongo.Collection, sum *geometrySummary, wetRun bool) (map[string]geometryField, error) {
	fmt.Println("=== Schemas ===")

	cursor, err := col.Find(ctx, bson.M{"fields.typeproperty.type": bson.M{"$in": geometryTypes}})
	if err != nil {
		return nil, fmt.Errorf("failed to query schemas: %w", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	fields := map[string]geometryField{}
	updates := make([]mongo.WriteModel, 0)
	converted := 0

	for cursor.Next(ctx) {
		var s geometrySchemaDocument
		if err := cursor.Decode(&s); err != nil {
			return nil, fmt.Errorf("failed to decode schema: %w", err)
		}

		if u, n := geometrySchemaUpdate(s, fields, sum); u != nil {
			updates = append(updates, u)
			converted += n
		}
	}
	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	fmt.Printf("%d fields to convert, %d schemas to update\n", converted, len(updates))
	if wetRun && len(updates) > 0 {
		if err := executeBatch(ctx, col, updates); err != nil {
			return nil, err
		}
	}
	return fields, nil
}

// geometrySchemaUpdate returns the update of a schema and the number of fields it converts, or nil when nothing changes.
// It adds the geometry fields of the schema to fields.
// The update addresses fields by their position, so its filter also requires each of them to still have the same ID:
// if the fields of the schema change before the update is written, it matches nothing instead of changing other fields,
// and the next run converts the schema.
func geometrySchemaUpdate(s geometrySchemaDocument, fields map[string]geometryField, sum *geometrySummary) (mongo.WriteModel, int) {
	filter := bson.M{"_id": s.ObjectID}
	set := bson.M{}
	converted := 0
	for i, f := range s.Fields {
		if !slices.Contains(geometryTypes, f.TypeProperty.Type) {
			continue
		}
		fields[f.ID] = geometryField{schema: s.ID, key: f.Key, unique: f.Unique}

		if f.TypeProperty.Type != string(value.TypeGeometry) {
			fmt.Printf("schema %s: field %s (%s) is converted from %s\n", s.ID, f.ID, f.Key, f.TypeProperty.Type)
			set[fmt.Sprintf("fields.%d.typeproperty", i)] = bson.D{{Key: "type", Value: string(value.TypeGeometry)}}
			filter[fmt.Sprintf("fields.%d.id", i)] = f.ID
			converted++
			sum.addField(f.TypeProperty.Type, s.Project, s.Workspace)
		}

		if f.DefaultValue == nil {
			continue
		}
		res := convertGeometryValue(*f.DefaultValue)
		res.report(fmt.Sprintf("schema %s: default value of field %s (%s)", s.ID, f.ID, f.Key))
		sum.defaults.add(res)
		if res.changed {
			set[fmt.Sprintf("fields.%d.defaultvalue", i)] = res.doc
			filter[fmt.Sprintf("fields.%d.id", i)] = f.ID
		}
	}

	if len(set) == 0 {
		return nil, 0
	}
	return mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(bson.M{"$set": set}), converted
}

type geometryItemDocument struct {
	ObjectID primitive.ObjectID `bson:"_id"`
	ID       string             `bson:"id"`
	ModelID  string             `bson:"modelid"`
	Refs     []string           `bson:"__r"`
	Fields   []struct {
		F string                 `bson:"f"`
		V mongodoc.ValueDocument `bson:"v"`
	} `bson:"fields"`
}

// migrateGeometryItems converts the values of every item version and reports duplicates in the latest versions of unique fields.
func migrateGeometryItems(ctx context.Context, col *mongo.Collection, fields map[string]geometryField, sum *geometrySummary, wetRun bool) error {
	fmt.Println("=== Items ===")

	cursor, err := col.Find(ctx, bson.M{"fields.v.t": bson.M{"$in": geometryTypes}}, options.Find().SetBatchSize(1000))
	if err != nil {
		return fmt.Errorf("failed to query items: %w", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	// unique field values of the latest item versions: model, field and value -> item IDs
	uniqueValues := map[[3]string][]string{}
	batch := make([]mongo.WriteModel, 0, 1000)
	updated := 0

	for cursor.Next(ctx) {
		var it geometryItemDocument
		if err := cursor.Decode(&it); err != nil {
			return fmt.Errorf("failed to decode item: %w", err)
		}
		latest := slices.Contains(it.Refs, "latest")

		set := bson.M{}
		for i, f := range it.Fields {
			if !slices.Contains(geometryTypes, f.V.T) {
				continue
			}
			res := convertGeometryValue(f.V)
			if latest {
				// older versions are converted too, but only the latest version is reported
				res.report(fmt.Sprintf("item %s: field %s", it.ID, f.F))
				sum.latest.add(res)
				if fields[f.F].unique && res.key != "" {
					k := [3]string{it.ModelID, f.F, res.key}
					uniqueValues[k] = append(uniqueValues[k], it.ID)
				}
			}
			if res.changed {
				set[fmt.Sprintf("fields.%d.v", i)] = res.doc
				sum.itemValues++
			}
		}

		if len(set) == 0 {
			continue
		}
		updated++
		if !wetRun {
			// a dry run only counts the updates, so it does not keep them in memory
			continue
		}
		batch = append(batch, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": it.ObjectID}).
			SetUpdate(bson.M{"$set": set}))
		if wetRun && len(batch) >= 1000 {
			if err := executeBatch(ctx, col, batch); err != nil {
				return err
			}
			batch = batch[:0]
		}
	}
	if err := cursor.Err(); err != nil {
		return fmt.Errorf("cursor error: %w", err)
	}
	if wetRun && len(batch) > 0 {
		if err := executeBatch(ctx, col, batch); err != nil {
			return err
		}
	}
	fmt.Printf("%d item documents (all versions) to update\n", updated)
	sum.itemDocuments = updated

	sum.duplicates = reportGeometryDuplicates(uniqueValues, fields)
	return nil
}

// reportGeometryDuplicates prints the duplicate values in unique fields and returns how many there are.
func reportGeometryDuplicates(uniqueValues map[[3]string][]string, fields map[string]geometryField) int {
	keys := make([][3]string, 0)
	for k, items := range uniqueValues {
		if len(items) > 1 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j])
	})
	for _, k := range keys {
		f := fields[k[1]]
		fmt.Printf("duplicate: model %s, field %s (%s) of schema %s: items %v have the same value %s\n", k[0], k[1], f.key, f.schema, uniqueValues[k], k[2])
	}
	fmt.Printf("%d duplicate values in unique fields\n", len(keys))
	return len(keys)
}

type geometryValueResult struct {
	// doc is the converted value document
	doc *mongodoc.ValueDocument
	// changed is true when doc differs from the stored document
	changed bool
	// key identifies the value for the duplicate check; it is empty when the value is empty
	key string
	// dropped is the number of values that could not be read as a GeoJSON object
	dropped int
	// removed are the paths of the members that were removed because a geometry must not have them, or because they are an invalid bbox
	removed []string
	// invalid are the validation errors of the converted values
	invalid []error
}

// convertGeometryValue converts a stored value of any geometry type into a Geometry value saved with sorted keys.
func convertGeometryValue(stored mongodoc.ValueDocument) geometryValueResult {
	d := mongodoc.ValueDocument{T: string(value.TypeGeometry), V: stored.V}
	m := d.MultipleValue()
	res := geometryValueResult{dropped: len(stored.V) - m.Len()}

	// Geometry Object values were validated without checking for unknown members, so they may have some
	values := m.Interface()
	for i, v := range values {
		if g, ok := v.(value.Json); ok {
			res.removed = append(res.removed, removeUnknownGeometryMembers(g, fmt.Sprintf("[%d]", i))...)
		}
	}
	if len(res.removed) > 0 {
		m = value.NewMultiple(value.TypeGeometry, values)
	}
	res.doc = mongodoc.NewMultipleValue(m)

	for _, v := range m.Values() {
		if err := schema.NewGeometry().Validate(v); err != nil {
			res.invalid = append(res.invalid, err)
		}
	}
	// the limits of the whole field value
	if err := schema.NewGeometry().ValidateMultiple(m); err != nil {
		res.invalid = append(res.invalid, err)
	}
	if m.Len() > 0 {
		if b, err := json.Marshal(m.Interface()); err == nil {
			res.key = string(b)
		}
	}
	res.changed = !sameValueDocument(stored, res.doc)
	return res
}

// removeUnknownGeometryMembers removes every member of g other than "type", "coordinates" (or "geometries" for a GeometryCollection)
// and a valid "bbox", including in the members of a GeometryCollection. An invalid bbox is removed too.
// It returns the paths of the removed members. A geometry with an unknown type is kept, so that its validation reports the type.
func removeUnknownGeometryMembers(g value.Json, path string) []string {
	member := "coordinates"
	switch t, _ := g["type"].(string); t {
	case "Point", "MultiPoint", "LineString", "MultiLineString", "Polygon", "MultiPolygon":
	case "GeometryCollection":
		member = "geometries"
	default:
		return nil
	}

	var removed []string
	for k, v := range g {
		switch k {
		case "type", member:
			continue
		case "bbox":
			if schema.ValidateGeometryBBox(v) == nil {
				continue
			}
			removed = append(removed, path+".bbox (invalid)")
		default:
			removed = append(removed, path+"."+k)
		}
		delete(g, k)
	}
	sort.Strings(removed)

	members, _ := g["geometries"].([]any)
	for i, m := range members {
		if mg, ok := m.(value.Json); ok {
			removed = append(removed, removeUnknownGeometryMembers(mg, fmt.Sprintf("%s.geometries[%d]", path, i))...)
		}
	}
	return removed
}

func sameValueDocument(a mongodoc.ValueDocument, b *mongodoc.ValueDocument) bool {
	ab, err := bson.Marshal(a)
	if err != nil {
		return false
	}
	bb, err := bson.Marshal(b)
	if err != nil {
		return false
	}
	return bytes.Equal(ab, bb)
}

func (r geometryValueResult) report(where string) {
	if r.dropped > 0 {
		fmt.Printf("%s: %d values are not GeoJSON objects and are removed\n", where, r.dropped)
	}
	if len(r.removed) > 0 {
		fmt.Printf("%s: members not allowed in a geometry and invalid bboxes are removed: %s\n", where, strings.Join(r.removed, ", "))
	}
	for _, err := range r.invalid {
		fmt.Printf("%s: invalid value: %v\n", where, err)
	}
}

// geometrySummary holds the totals of a run, to share without the per-value log.
type geometrySummary struct {
	// fields are the numbers of fields to convert by their old type
	fields     map[string]int
	projects   map[string]struct{}
	workspaces map[string]struct{}
	// itemValues and itemDocuments count the item field values and documents to update, in every version
	itemValues    int
	itemDocuments int
	// latest and defaults count the problems in the latest item versions and in the default values
	latest     geometryValueCounts
	defaults   geometryValueCounts
	duplicates int
}

type geometryValueCounts struct {
	// values are the field values checked
	values int
	// removed is the number of values that are not GeoJSON objects and are removed
	removed int
	// stripped is the number of field values with members removed, and members counts them by member
	stripped int
	members  map[string]int
	// invalid is the number of field values that do not pass the Geometry validation and are kept
	invalid int
}

func newGeometrySummary() *geometrySummary {
	return &geometrySummary{
		fields:     map[string]int{},
		projects:   map[string]struct{}{},
		workspaces: map[string]struct{}{},
		latest:     geometryValueCounts{members: map[string]int{}},
		defaults:   geometryValueCounts{members: map[string]int{}},
	}
}

func (s *geometrySummary) addField(oldType, project, workspace string) {
	s.fields[oldType]++
	s.projects[project] = struct{}{}
	s.workspaces[workspace] = struct{}{}
}

func (c *geometryValueCounts) add(r geometryValueResult) {
	c.values++
	c.removed += r.dropped
	if len(r.removed) > 0 {
		c.stripped++
	}
	for _, p := range r.removed {
		// the member is the last part of the path, such as "properties" in "[0].geometries[1].properties"
		c.members[p[strings.LastIndex(p, ".")+1:]]++
	}
	if len(r.invalid) > 0 {
		c.invalid++
	}
}

func (s *geometrySummary) print() {
	fmt.Println("=== Summary ===")
	fmt.Printf("Geometry Object fields to convert: %d\n", s.fields[geometryObjectType])
	fmt.Printf("Geometry Editor fields to convert: %d\n", s.fields[geometryEditorType])
	fmt.Printf("in %d projects and %d workspaces\n", len(s.projects), len(s.workspaces))
	fmt.Printf("item field values to update: %d in %d item documents (all versions)\n", s.itemValues, s.itemDocuments)
	s.latest.print("latest item versions")
	s.defaults.print("default values")
	fmt.Printf("duplicate values in unique fields (latest item versions): %d\n", s.duplicates)
	fmt.Println("affected workspaces (to check which have integrations installed):")
	for _, w := range slices.Sorted(maps.Keys(s.workspaces)) {
		fmt.Println(w)
	}
}

func (c geometryValueCounts) print(where string) {
	fmt.Printf("%s: %d field values checked\n", where, c.values)
	fmt.Printf("  values removed because they are not GeoJSON objects: %d\n", c.removed)
	members := ""
	if len(c.members) > 0 {
		counts := make([]string, 0, len(c.members))
		for _, m := range slices.Sorted(maps.Keys(c.members)) {
			counts = append(counts, fmt.Sprintf("%s: %d", m, c.members[m]))
		}
		members = " (" + strings.Join(counts, ", ") + ")"
	}
	fmt.Printf("  field values with members removed: %d%s\n", c.stripped, members)
	fmt.Printf("  invalid field values kept: %d\n", c.invalid)
}
