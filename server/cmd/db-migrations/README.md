# Database Migrations

This directory contains database migration scripts for Re:Earth CMS.

## Running on the test environment

The **Run Migration CMS test** workflow (Actions → Run Migration CMS test → Run workflow) runs a command with the `reearth-cms-db-migration` Cloud Run job of the test environment, on the server image deployed there. It works the same way as the dev and production workflows in the `reearth-cloud` repository:

- `cmd`: the command, picked from a list. Add a new command to the list in the workflow.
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

### reference-field-model

Removes reference field values that point at an item of another model than the field's target model. Every version of every item is checked, and a field left without values is removed. Each field's target model is read from the item's own schema, since a copied model's schema keeps the original's field ids. Values in fields that the item's schema doesn't define as a reference field are not touched. A value that points at a metadata item counts as wrong-model, even when the metadata item belongs to the target model.

Each field's target model is read once, when the run starts. Don't change the target model of a reference field during a wet run: the run would still clean that field against the old target, and remove values that are valid for the new one.

Values that point at an item that no longer exists (dangling) are counted but kept. Set `referenceFieldModelClearDangling` in `reference_field_model.go` to remove them too.

The dry run prints, per project and in total, the number of wrong-model values, dangling values, item versions to update and items to update.

Groups are not meant to have reference fields, so values of reference fields inside a group are not checked. Both runs print every group whose schema has a reference field, and their number. Any such group must be handled before the public API stops filtering wrong-model references.

Both runs also print one line for every value they remove (the dry run for every value it would remove). The line gives the project, item, version document `_id`, field, value and reason, so a value removed by mistake can be found and restored:

```
remove project=<project> item=<item> version=<_id> field=<field> value=<item> reason=wrong-model model=<item's model> target=<field's model>
remove project=<project> item=<item> version=<_id> field=<field> value=<item> reason=dangling target=<field's model>
```

For a metadata item, `model` is `metadata:<item's model>`.

```bash
./db-migrations --cmd=reference-field-model           # dry run
./db-migrations --cmd=reference-field-model --wet-run # apply
```
