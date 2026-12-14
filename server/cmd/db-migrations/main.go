package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type command = func(ctx context.Context, dbURL, dbName string, wetRun bool) error

var commands = map[string]command{
	"ref-field-schema":      RefFieldSchema,
	"item-migration":        ItemMigration,
	"project-visibility":    ProjectVisibility,
	"text-normalization":    TextNormalizationMigration,
	"drop-event-collection": DropEventCollection,
	"metadata-item-threads": MetadataItemThreads,
	"project-alias":         ProjectAlias,
	"reference-field-model": ReferenceFieldModel,
}

func main() {
	wet := flag.Bool("wet-run", false, "wet run (default: dry-run)")
	cmd := flag.String("cmd", "", "migration to be executed name")
	flag.Parse()

	if *cmd == "" {
		fmt.Print("command is not set")
		return
	}

	command := commands[*cmd]
	if command == nil {
		fmt.Printf("command '%s' not found", *cmd)
		return
	}

	// load .env
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		fmt.Printf("load .env failed: %s\n", err)
		return
	} else if err == nil {
		fmt.Printf("config: .env loaded\n")
	}

	// get db url
	dbURL := os.Getenv("REEARTH_CMS_DB")
	if dbURL == "" {
		fmt.Print("REEARTH_CMS_DB is not set")
		return
	}

	// get db name
	dbName := os.Getenv("REEARTH_CMS_DB_CMS")
	if dbName == "" {
		dbName = "reearth_cms"
	}

	// exec command
	fmt.Printf("command: '%s' \n", *cmd)
	ctx := context.Background()
	if err := command(ctx, dbURL, dbName, *wet); err != nil {
		fmt.Printf("faild: %s.\n", err)
		return
	}
	fmt.Printf("succeeded.\n")
}
