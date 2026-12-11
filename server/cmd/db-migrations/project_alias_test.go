package main

import (
	"context"
	"testing"

	"github.com/reearth/reearthx/mongox/mongotest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func TestProjectAlias(t *testing.T) {
	seed := []any{
		bson.M{"id": "p1", "workspace": "w1", "alias": ""},
		bson.M{"id": "p2", "workspace": "w1"},
		bson.M{"id": "p3", "workspace": "w2", "alias": nil},
		bson.M{"id": "p4", "workspace": "w1", "alias": "existing-alias"},
	}

	tests := []struct {
		name   string
		wetRun bool
		want   map[string]any
	}{
		{
			name:   "dry run changes nothing",
			wetRun: false,
			want:   map[string]any{"p1": "", "p2": nil, "p3": nil, "p4": "existing-alias"},
		},
		{
			name:   "wet run fills empty, null and missing aliases",
			wetRun: true,
			want:   map[string]any{"p1": "p-p1", "p2": "p-p2", "p3": "p-p3", "p4": "existing-alias"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			db := mongotest.Connect(t)(t)
			_, err := db.Collection("project").InsertMany(ctx, seed)
			require.NoError(t, err)

			require.NoError(t, projectAlias(ctx, db, tc.wetRun))

			assert.Equal(t, tc.want, projectAliases(t, db))
		})
	}

	t.Run("wet run with no empty alias", func(t *testing.T) {
		ctx := context.Background()
		db := mongotest.Connect(t)(t)
		_, err := db.Collection("project").InsertOne(ctx, bson.M{"id": "p1", "alias": "existing-alias"})
		require.NoError(t, err)

		require.NoError(t, projectAlias(ctx, db, true))

		assert.Equal(t, map[string]any{"p1": "existing-alias"}, projectAliases(t, db))
	})
}

func projectAliases(t *testing.T, db *mongo.Database) map[string]any {
	t.Helper()
	cur, err := db.Collection("project").Find(context.Background(), bson.M{})
	require.NoError(t, err)
	var docs []bson.M
	require.NoError(t, cur.All(context.Background(), &docs))

	got := map[string]any{}
	for _, d := range docs {
		got[d["id"].(string)] = d["alias"]
	}
	return got
}
