package main

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ProjectAlias sets the alias of every project that has none to
// "p-{projectId}", the same alias the server now generates when a project is
// created without one.
//
// An empty alias is still a string, so the unique re_alias index covers it and
// a workspace can hold only one such project.
//
// Dry run logs the number of projects with no alias.
func ProjectAlias(ctx context.Context, dbURL, dbName string, wetRun bool) error {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(dbURL))
	if err != nil {
		return fmt.Errorf("db: failed to init client err: %w", err)
	}
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			fmt.Printf("Warning: failed to disconnect client: %v\n", err)
		}
	}()

	return projectAlias(ctx, client.Database(dbName), wetRun)
}

// matches "", null and a missing field
var emptyProjectAliasFilter = bson.M{"alias": bson.M{"$in": bson.A{"", nil}}}

func projectAlias(ctx context.Context, db *mongo.Database, wetRun bool) error {
	fmt.Println("=== Project Alias ===")

	col := db.Collection("project")

	count, err := col.CountDocuments(ctx, emptyProjectAliasFilter)
	if err != nil {
		return fmt.Errorf("failed to count projects with an empty alias: %w", err)
	}
	fmt.Printf("%d projects with an empty alias found\n", count)

	if !wetRun {
		fmt.Println("dry run: no changes applied")
		return nil
	}
	if count == 0 {
		return nil
	}

	res, err := col.UpdateMany(ctx, emptyProjectAliasFilter, mongo.Pipeline{
		{{Key: "$set", Value: bson.M{"alias": bson.M{"$concat": bson.A{"p-", "$id"}}}}},
	})
	if err != nil {
		return fmt.Errorf("failed to set project aliases: %w", err)
	}
	fmt.Printf("%d projects updated\n", res.ModifiedCount)
	return nil
}
