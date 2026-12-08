// Runs the e2e suite in two passes: the "chromium" project, whose tests run in parallel, then the
// "chromium-shared-state" project, one test at a time (see sharedStateSpecs in
// playwright.config.ts). Any arguments, such as `--grep @smoke` or a spec path, apply to both.
//
// A project dependency can't order the passes: Playwright ignores --grep and file filters on a
// project that another project depends on, so a smoke run would run every test.
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

const args = process.argv.slice(2);
// Written by the `setup` project (authFile in playwright.config.ts).
const authFile = path.join(path.dirname(fileURLToPath(import.meta.url)), "support/.auth/user.json");
const loggedInSince = start => {
  try {
    return fs.statSync(authFile).mtimeMs >= start;
  } catch {
    return false;
  }
};

// `yarn e2e` puts node_modules/.bin on PATH; add it here too, so `node e2e/run.mjs` works.
const binDir = path.join(path.dirname(fileURLToPath(import.meta.url)), "../node_modules/.bin");
const PATH = [binDir, process.env.PATH].filter(Boolean).join(path.delimiter);

const run = (projectArgs, env = {}) => {
  const result = spawnSync("playwright", ["test", ...projectArgs, ...args], {
    stdio: "inherit",
    shell: process.platform === "win32",
    env: { ...process.env, PATH, ...env },
  });
  if (result.error) throw result.error;
  return result.status ?? 1;
};

// A project chosen by the caller would be added to each pass's own, so both passes would run it.
// Run a single pass with the caller's arguments as given instead.
if (args.some(arg => arg === "--project" || arg.startsWith("--project="))) {
  process.exit(run([]));
}

// Each pass allows finding no tests, since a filter often matches only one of them. A filter
// that matches nothing at all is a mistake, though (a mistyped tag, a renamed spec), so fail
// before running, as plain `playwright test` does.
const listed = spawnSync(
  "playwright",
  ["test", "--list", "--project=chromium", "--project=chromium-shared-state", ...args],
  { encoding: "utf8", shell: process.platform === "win32", env: { ...process.env, PATH } },
);
if (listed.error) throw listed.error;
if (/^Total: 0 tests/m.test(listed.stdout ?? "")) {
  console.error("No tests found for the given filter.");
  process.exit(1);
}

const start = Date.now();
const parallel = run(["--project=chromium", "--pass-with-no-tests"]);
// Runs whether or not the first pass failed. The first pass's login is reused when it logged in;
// it doesn't when a filter matches none of its tests, so the second pass then logs in itself.
// Each pass clears its output folders when it starts, so the second pass gets its own;
// otherwise it would delete the first pass's screenshots, videos and reports. (Allure doesn't
// clear its results, so its report covers both passes.)
const shared = run(
  [
    "--project=chromium-shared-state",
    "--pass-with-no-tests",
    ...(loggedInSince(start) ? ["--no-deps"] : []),
    "--output=test-results/shared-state",
  ],
  {
    PLAYWRIGHT_HTML_OUTPUT_DIR: "playwright-report/shared-state",
    PLAYWRIGHT_BLOB_OUTPUT_DIR: "blob-report/shared-state",
  },
);

process.exit(parallel || shared);
