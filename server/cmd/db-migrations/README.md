# Database Migrations

This directory contains database migration scripts for Re:Earth CMS.

The command exits with status 1 when the command is unknown, `REEARTH_CMS_DB` is not set, or the migration fails, so a job that runs it is marked as failed.

## Running on the test environment

The **run-migration-test** workflow (Actions → run-migration-test → Run workflow) runs a command with the `reearth-cms-db-migration` Cloud Run job of the test environment and prints its logs:

- `cmd`: the command, picked from a list. A new command must be added to the list in the workflow too; `TestWorkflowCommands` fails until it is.
- `dry_run`: checked by default; uncheck it to apply the changes (`--wet-run`)
- `image`: the image to run, by default the server image deployed to the test environment. To run a command that is not deployed yet, push an image built from its branch to the same repository and set it here, and pick that branch in "Use workflow from" so the list has the command.
- `timeout`: the maximum duration of the job, `60m` by default and at most `120m`, so the job ends before the workflow and its logs are printed. Only the last 10000 lines of the log are printed; the full log is in Cloud Logging.

Dev and production are migrated from the `reearth-cloud` repository.

## Available Migrations

### text-normalization

Normalizes both asset filenames and item text fields in a single run. This is the recommended way to apply all text normalization.

#### Usage

**1. Build the migration tool:**

```bash
cd server
go build ./cmd/db-migrations
```

**2. Run dry run first (preview changes):**

```bash
./db-migrations --cmd=text-normalization
```

**3. Apply changes (wet run):**

```bash
./db-migrations --cmd=text-normalization --wet-run
```

### metadata-item-threads

Deletes comment threads attached to metadata items and unsets the `thread` reference on every version of those metadata items. Metadata items are not meant to have threads, and item deletion does not remove them.

The dry run logs, per metadata item, each thread with its workspace and comment count (comment contents are never logged). Threads that a non-metadata item, an asset, or a request also points to are skipped.

```bash
./db-migrations --cmd=metadata-item-threads           # dry run
./db-migrations --cmd=metadata-item-threads --wet-run # apply
```

### project-alias

Sets the alias of every project that has none (empty, `null`, or missing) to `p-{projectId}`, the same alias the server generates when a project is created without one. An empty alias is still covered by the unique `re_alias` index, so a workspace could hold only one project without an alias.

The dry run logs the number of projects with an empty alias.

```bash
./db-migrations --cmd=project-alias           # dry run
./db-migrations --cmd=project-alias --wet-run # apply
```
