# Database Migrations

This directory contains database migration scripts for Re:Earth CMS.

The command exits with status 1 when the command is unknown, `REEARTH_CMS_DB` is not set, or the migration fails, so a job that runs it is marked as failed.

## Running on the test environment

The **Run Migration CMS test** workflow (Actions → Run Migration CMS test → Run workflow) runs a command with the `reearth-cms-db-migration` Cloud Run job of the test environment, on the server image deployed there. It works the same way as the dev and production workflows in the `reearth-cloud` repository:

- `cmd`: the command, e.g. `item-migration`
- `dry_run`: checked by default; uncheck it to apply the changes (`--wet-run`)
- `timeout`: the maximum duration of the job, `60m` by default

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
