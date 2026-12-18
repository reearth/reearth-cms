package main

import (
	"context"
	"testing"
	"time"

	"github.com/reearth/reearthx/mongox/mongotest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func TestReferenceFieldModel(t *testing.T) {
	ref := func(f string, ids ...any) bson.M {
		return bson.M{"f": f, "v": bson.M{"t": "reference", "v": bson.A(ids)}}
	}
	text := bson.M{"f": "title", "v": bson.M{"t": "text", "v": bson.A{"hello"}}}

	seed := func(t *testing.T, db *mongo.Database) {
		t.Helper()
		ctx := context.Background()
		_, err := db.Collection("schema").InsertMany(ctx, []any{
			bson.M{"id": "s-src", "fields": bson.A{
				bson.M{"id": "title", "typeproperty": bson.M{"type": "text"}},
				bson.M{"id": "ref", "typeproperty": bson.M{"type": "reference", "reference": bson.M{"model": "m-target", "schema": "s-target"}}},
				bson.M{"id": "refs", "typeproperty": bson.M{"type": "reference", "reference": bson.M{"model": "m-target", "schema": "s-target"}}},
			}},
			bson.M{"id": "s-target", "fields": bson.A{}},
		})
		require.NoError(t, err)
		_, err = db.Collection("item").InsertMany(ctx, []any{
			// archive marker of o1 (no modelid), stored first so a lookup that doesn't skip it reads it
			bson.M{"id": "o1", "__": true, "archived": true},
			bson.M{"id": "t1", "project": "p1", "modelid": "m-target", "fields": bson.A{}, "__r": bson.A{"latest"}},
			bson.M{"id": "o1", "project": "p1", "modelid": "m-other", "fields": bson.A{}, "__r": bson.A{"latest"}},
			// valid reference
			bson.M{"id": "s1", "project": "p1", "modelid": "m-src", "schema": "s-src", "fields": bson.A{text, ref("ref", "t1")}, "__r": bson.A{"latest"}},
			// another model's item, in the latest and an older version
			bson.M{"id": "s2", "project": "p1", "modelid": "m-src", "schema": "s-src", "fields": bson.A{text, ref("ref", "o1")}, "__r": bson.A{"latest", "public"}},
			bson.M{"id": "s2", "project": "p1", "modelid": "m-src", "schema": "s-src", "fields": bson.A{ref("ref", "o1")}, "__r": bson.A{}},
			// item that doesn't exist
			bson.M{"id": "s3", "project": "p2", "modelid": "m-src", "schema": "s-src", "fields": bson.A{ref("ref", "missing")}, "__r": bson.A{"latest"}},
			// multiple values: only the valid one is kept
			bson.M{"id": "s4", "project": "p2", "modelid": "m-src", "schema": "s-src", "fields": bson.A{ref("refs", "t1", "o1", "missing")}, "__r": bson.A{"latest"}},
			// field no schema knows as a reference field: left alone
			bson.M{"id": "s5", "project": "p2", "modelid": "m-src", "schema": "s-src", "fields": bson.A{ref("deleted-field", "o1")}, "__r": bson.A{"latest"}},
		})
		require.NoError(t, err)
	}

	type value struct {
		T string `bson:"t"`
		V []any  `bson:"v"`
	}
	type field struct {
		F string `bson:"f"`
		V value  `bson:"v"`
	}
	textValue := value{T: "text", V: []any{"hello"}}
	fieldsOf := func(t *testing.T, db *mongo.Database, itemID string) [][]field {
		t.Helper()
		cur, err := db.Collection("item").Find(context.Background(), bson.M{"id": itemID})
		require.NoError(t, err)
		var docs []struct {
			Fields []field `bson:"fields"`
		}
		require.NoError(t, cur.All(context.Background(), &docs))
		res := make([][]field, 0, len(docs))
		for _, d := range docs {
			res = append(res, d.Fields)
		}
		return res
	}
	refValues := func(t *testing.T, db *mongo.Database, itemID, fieldID string) [][]any {
		t.Helper()
		var res [][]any
		for _, fs := range fieldsOf(t, db, itemID) {
			var vals []any
			for _, f := range fs {
				if f.F == fieldID {
					vals = f.V.V
				}
			}
			res = append(res, vals)
		}
		return res
	}

	tests := []struct {
		name          string
		clearDangling bool
		want          referenceFieldModelResult
		wantS3        [][]any // s3: dangling only
		wantS4        [][]any // s4: valid, wrong-model and dangling values
		wantRerun     referenceFieldModelResult
	}{
		{
			name: "dangling values are kept",
			// versions and items count only what is removed: s2 (2 versions) and s4
			want:      referenceFieldModelResult{WrongModel: 3, Dangling: 2, Versions: 3, Items: 2},
			wantS3:    [][]any{{"missing"}},
			wantS4:    [][]any{{"t1", "missing"}},
			wantRerun: referenceFieldModelResult{Dangling: 2},
		},
		{
			name:          "dangling values are cleared",
			clearDangling: true,
			want:          referenceFieldModelResult{WrongModel: 3, Dangling: 2, Versions: 4, Items: 3},
			wantS3:        [][]any{nil},
			wantS4:        [][]any{{"t1"}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("dry run counts and changes nothing", func(t *testing.T) {
				db := mongotest.Connect(t)(t)
				seed(t, db)

				got, err := referenceFieldModel(context.Background(), db, false, tc.clearDangling)
				require.NoError(t, err)
				assert.Equal(t, tc.want, got)

				assert.Equal(t, [][]any{{"o1"}, {"o1"}}, refValues(t, db, "s2", "ref"))
				assert.Equal(t, [][]any{{"missing"}}, refValues(t, db, "s3", "ref"))
				assert.Equal(t, [][]any{{"t1", "o1", "missing"}}, refValues(t, db, "s4", "refs"))
			})

			t.Run("wet run removes the values and a second run finds nothing to remove", func(t *testing.T) {
				db := mongotest.Connect(t)(t)
				seed(t, db)

				got, err := referenceFieldModel(context.Background(), db, true, tc.clearDangling)
				require.NoError(t, err)
				assert.Equal(t, tc.want, got)

				// a field left without values is removed, like item.ClearField does
				assert.Equal(t, [][]any{nil, nil}, refValues(t, db, "s2", "ref"))
				assert.Equal(t, tc.wantS3, refValues(t, db, "s3", "ref"))
				assert.Equal(t, tc.wantS4, refValues(t, db, "s4", "refs"))
				// other fields and valid or unknown references are kept
				assert.Equal(t, [][]any{{"t1"}}, refValues(t, db, "s1", "ref"))
				assert.Equal(t, [][]any{{"o1"}}, refValues(t, db, "s5", "deleted-field"))
				assert.ElementsMatch(t, [][]field{{{F: "title", V: textValue}}, {}}, fieldsOf(t, db, "s2"))

				got, err = referenceFieldModel(context.Background(), db, false, tc.clearDangling)
				require.NoError(t, err)
				assert.Equal(t, tc.wantRerun, got)
			})
		})
	}
}

// a metadata item has the target model's ID but isn't a content item of it
func TestReferenceFieldModel_MetadataItem(t *testing.T) {
	ctx := context.Background()
	db := mongotest.Connect(t)(t)

	_, err := db.Collection("schema").InsertOne(ctx, bson.M{"id": "s-src", "fields": bson.A{
		bson.M{"id": "ref", "typeproperty": bson.M{"type": "reference", "reference": bson.M{"model": "m-target", "schema": "s-target"}}},
	}})
	require.NoError(t, err)
	_, err = db.Collection("item").InsertMany(ctx, []any{
		bson.M{"id": "t1", "project": "p1", "modelid": "m-target", "schema": "s-target", "fields": bson.A{}, "__r": bson.A{"latest"}},
		bson.M{"id": "t1m", "project": "p1", "modelid": "m-target", "schema": "s-meta", "ismetadata": true, "fields": bson.A{}, "__r": bson.A{"latest"}},
		bson.M{"id": "s1", "project": "p1", "modelid": "m-src", "schema": "s-src", "__r": bson.A{"latest"},
			"fields": bson.A{bson.M{"f": "ref", "v": bson.M{"t": "reference", "v": bson.A{"t1", "t1m"}}}}},
	})
	require.NoError(t, err)

	got, err := referenceFieldModel(ctx, db, true, false)
	require.NoError(t, err)
	assert.Equal(t, referenceFieldModelResult{WrongModel: 1, Versions: 1, Items: 1}, got)

	var doc struct {
		Fields []struct {
			V struct {
				V []any `bson:"v"`
			} `bson:"v"`
		} `bson:"fields"`
	}
	require.NoError(t, db.Collection("item").FindOne(ctx, bson.M{"id": "s1"}).Decode(&doc))
	require.Len(t, doc.Fields, 1)
	assert.Equal(t, []any{"t1"}, doc.Fields[0].V.V)
}

func TestReferenceFieldModel_KeepsOtherFields(t *testing.T) {
	ctx := context.Background()
	db := mongotest.Connect(t)(t)

	_, err := db.Collection("schema").InsertOne(ctx, bson.M{"id": "s-src", "fields": bson.A{
		bson.M{"id": "ref", "typeproperty": bson.M{"type": "reference", "reference": bson.M{"model": "m-target", "schema": "s-target"}}},
	}})
	require.NoError(t, err)

	date := primitive.NewDateTimeFromTime(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	other := bson.A{
		bson.M{"f": "text", "v": bson.M{"t": "text", "v": bson.A{"a", "b"}}},
		bson.M{"f": "int32", "v": bson.M{"t": "integer", "v": bson.A{int32(1)}}},
		bson.M{"f": "int64", "v": bson.M{"t": "integer", "v": bson.A{int64(2)}}},
		bson.M{"f": "number", "v": bson.M{"t": "number", "v": bson.A{1.5}}},
		bson.M{"f": "bool", "v": bson.M{"t": "bool", "v": bson.A{true, false}}},
		bson.M{"f": "date", "v": bson.M{"t": "datetime", "v": bson.A{date}}},
		bson.M{"f": "empty", "v": bson.M{"t": "text", "v": bson.A{nil}}},
		bson.M{"f": "geo", "v": bson.M{"t": "geometryObject", "v": bson.A{bson.M{"type": "Point", "coordinates": bson.A{139.7, 35.6}}}}},
		bson.M{"f": "asset", "v": bson.M{"t": "asset", "v": bson.A{"a1"}}},
		bson.M{"f": "group", "v": bson.M{"t": "group", "v": bson.A{"g1"}}},
		bson.M{"f": "in-group", "v": bson.M{"t": "text", "v": bson.A{"x"}}, "itemgroup": "g1"},
	}
	_, err = db.Collection("item").InsertMany(ctx, []any{
		bson.M{"id": "o1", "project": "p1", "modelid": "m-other", "fields": bson.A{}, "__r": bson.A{"latest"}},
		bson.M{
			"id": "s1", "project": "p1", "modelid": "m-src", "schema": "s-src", "thread": "th1",
			"__v": "v1", "__w": bson.A{"v0"}, "__r": bson.A{"latest"}, "timestamp": date,
			"fields": append(bson.A{bson.M{"f": "ref", "v": bson.M{"t": "reference", "v": bson.A{"o1"}}}}, other...),
		},
	})
	require.NoError(t, err)

	load := func() bson.M {
		t.Helper()
		var doc bson.M
		require.NoError(t, db.Collection("item").FindOne(ctx, bson.M{"id": "s1"}).Decode(&doc))
		return doc
	}
	before := load()

	got, err := referenceFieldModel(ctx, db, true, false)
	require.NoError(t, err)
	assert.Equal(t, referenceFieldModelResult{WrongModel: 1, Versions: 1, Items: 1}, got)

	after := load()
	// only the reference field is removed; the other entries keep their values and BSON types
	assert.Equal(t, before["fields"].(bson.A)[1:], after["fields"])
	delete(before, "fields")
	delete(after, "fields")
	assert.Equal(t, before, after)
}

func TestReferenceFieldModel_CopiedFieldIDs(t *testing.T) {
	ctx := context.Background()
	db := mongotest.Connect(t)(t)

	// a copied model's schema keeps the field ids, and a one-way reference can then target another model
	refField := func(model string) bson.M {
		return bson.M{"id": "ref", "typeproperty": bson.M{"type": "reference", "reference": bson.M{"model": model}}}
	}
	_, err := db.Collection("schema").InsertMany(ctx, []any{
		bson.M{"id": "s-a", "fields": bson.A{refField("m-x")}},
		bson.M{"id": "s-b", "fields": bson.A{refField("m-y")}},
	})
	require.NoError(t, err)

	item := func(id, schema, ref string) bson.M {
		return bson.M{"id": id, "project": "p1", "modelid": "m-" + schema, "schema": schema, "__r": bson.A{"latest"},
			"fields": bson.A{bson.M{"f": "ref", "v": bson.M{"t": "reference", "v": bson.A{ref}}}}}
	}
	_, err = db.Collection("item").InsertMany(ctx, []any{
		bson.M{"id": "x1", "project": "p1", "modelid": "m-x", "fields": bson.A{}, "__r": bson.A{"latest"}},
		bson.M{"id": "y1", "project": "p1", "modelid": "m-y", "fields": bson.A{}, "__r": bson.A{"latest"}},
		item("a-valid", "s-a", "x1"),
		item("b-valid", "s-b", "y1"),
		item("a-wrong", "s-a", "y1"),
		item("b-wrong", "s-b", "x1"),
	})
	require.NoError(t, err)

	got, err := referenceFieldModel(ctx, db, true, false)
	require.NoError(t, err)
	assert.Equal(t, referenceFieldModelResult{WrongModel: 2, Versions: 2, Items: 2}, got)

	ref := func(id string) bson.A {
		var doc struct {
			Fields []struct {
				V struct {
					V bson.A `bson:"v"`
				} `bson:"v"`
			} `bson:"fields"`
		}
		require.NoError(t, db.Collection("item").FindOne(ctx, bson.M{"id": id}).Decode(&doc))
		if len(doc.Fields) == 0 {
			return nil
		}
		return doc.Fields[0].V.V
	}
	assert.Equal(t, bson.A{"x1"}, ref("a-valid"))
	assert.Equal(t, bson.A{"y1"}, ref("b-valid"))
	assert.Nil(t, ref("a-wrong"))
	assert.Nil(t, ref("b-wrong"))
}
