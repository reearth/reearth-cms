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

### geometry-unification

Converts Geometry Object and Geometry Editor fields into Geometry fields:

- Field types become `geometry`, and their supported types are removed (Geometry accepts every geometry type).
- Item values (every version) and default values stored as GeoJSON strings become GeoJSON objects.
- Members other than `type`, `coordinates` (`geometries` for a GeometryCollection) and `bbox`, such as `properties` or `id`, are removed, including in the members of a GeometryCollection. Geometry Object values were stored without checking for them, and the Geometry field rejects them.
- A valid `bbox` is kept; an invalid one is removed.
- Every Geometry value, including those of existing Geometry fields, is saved with sorted keys, so equal geometries are stored identically and unique fields find them.

Nothing is rejected. The run reports, for the latest item versions and the default values:

- values that do not pass the Geometry validation, including empty geometries and values over the limits of a field (they are converted, and must be fixed before the item can be saved again),
- values that are not GeoJSON objects (they are removed),
- the members removed from each value, and invalid bboxes,
- duplicate values in unique fields (they are kept).

Values are converted in every item version, but these problems are only reported for the latest versions, which are what users see and the APIs return.

The run ends with a summary of the totals, to share without the per-value log: the fields to convert by type, the projects and workspaces they are in, the item values and documents to update, the counts of each problem above (and which members were removed), and the IDs of the affected workspaces.

Workspaces are stored in the account database, so whether the affected workspaces have integrations installed is a separate read-only query there. With the IDs from the summary:

```js
// mongosh, on the account database (REEARTH_CMS_DB_ACCOUNT, "reearth_account" by default)
db.workspace.countDocuments({
  id: { $in: ["<workspace id>", "<workspace id>"] },
  integrations: { $exists: true, $ne: {} },
})
```

For now, only the dry run is allowed: `--wet-run` is refused until the server version that removes the Geometry Object and Geometry Editor fields is ready.

Run it before deploying the server version that removes the Geometry Object and Geometry Editor fields, and again after the deploy to convert anything saved in between (it is safe to run again):

1. dry run, and check the report
2. wet run
3. deploy the server and the web app together (the web app must no longer query the removed GraphQL types)
4. wet run again

```bash
cd server
go build ./cmd/db-migrations
./db-migrations --cmd=geometry-unification            # dry run: report only
./db-migrations --cmd=geometry-unification --wet-run  # apply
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
