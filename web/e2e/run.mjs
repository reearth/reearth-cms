// Runs the e2e suite in two passes: the "chromium" project, whose tests run in parallel, then the
// "chromium-shared-state" project, one test at a time (see sharedStateSpecs in
// playwright.config.ts). Any arguments, such as `--grep @smoke` or a spec path, apply to both.
//
// A project dependency can't order the passes: Playwright ignores --grep and file filters on a
// project that another project depends on, so a smoke run would run every test.
import { spawnSync } from "node:child_process";
import process from "node:process";

const args = process.argv.slice(2);

const run = projectArgs => {
  const result = spawnSync(
    "playwright",
    ["test", ...projectArgs, "--pass-with-no-tests", ...args],
    { stdio: "inherit", shell: process.platform === "win32" },
  );
  if (result.error) throw result.error;
  return result.status ?? 1;
};

const parallel = run(["--project=chromium"]);
// Runs whether or not the first pass failed. The login from the first pass is reused.
const shared = run(["--project=chromium-shared-state", "--no-deps"]);

process.exit(parallel || shared);
