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
}

func main() {
	wet := flag.Bool("wet-run", false, "wet run (default: dry-run)")
	cmd := flag.String("cmd", "", "migration to be executed name")
	flag.Parse()

	if *cmd == "" {
		fail("command is not set")
	}

	command := commands[*cmd]
	if command == nil {
		fail("command '%s' not found", *cmd)
	}

	// load .env
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		fail("load .env failed: %s", err)
	} else if err == nil {
		fmt.Printf("config: .env loaded\n")
	}

	// get db url
	dbURL := os.Getenv("REEARTH_CMS_DB")
	if dbURL == "" {
		fail("REEARTH_CMS_DB is not set")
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
		fail("failed: %s.", err)
	}
	fmt.Printf("succeeded.\n")
}

// fail prints the message and exits with status 1, so that a job running the command is marked as failed.
func fail(format string, args ...any) {
	fmt.Printf(format+"\n", args...)
	os.Exit(1)
}
