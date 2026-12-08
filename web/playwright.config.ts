import path, { dirname } from "path";
import { fileURLToPath } from "url";

import { devices } from "@playwright/test";
import type { PlaywrightTestConfig } from "@playwright/test";
import * as dotenv from "dotenv";

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);
dotenv.config({ path: path.resolve(__dirname, ".env") });

export const authFile = path.join(__dirname, "./e2e/support/.auth/user.json");

export const baseURL = process.env.REEARTH_CMS_E2E_BASEURL || "http://localhost:3000/";

const allureResultsDir = path.resolve(__dirname, "allure-results");

const isCI = !!process.env.CI;

/** Optional number from the environment, e.g. E2E_RETRIES=0 to turn retries off. */
const envNumber = (name: string): number | undefined => {
  const value = Number(process.env[name]);
  return process.env[name] && Number.isFinite(value) ? value : undefined;
};

/** E2E_WORKERS as a count ("1") or a share of the CPU cores ("50%"). */
const envWorkers = (): number | string | undefined =>
  /^\d+%$/.test(process.env.E2E_WORKERS ?? "") ? process.env.E2E_WORKERS : envNumber("E2E_WORKERS");

/**
 * Specs that change state shared by every test (the account's language and name, the
 * personal workspace's project list, the user's integrations, the login session). They run
 * one at a time, after the other tests, so tests running in parallel never see that state.
 * `yarn e2e` (e2e/run.mjs) runs the two projects in that order; a plain `playwright test`
 * would run them at the same time.
 */
const sharedStateSpecs = [
  "**/auth/auth.spec.ts",
  "**/settings/account/*.spec.ts",
  "**/settings/integrations.spec.ts",
  "**/settings/myIntegrations.spec.ts",
  "**/project/project.spec.ts",
  "**/project/settings.spec.ts",
  "**/workspace/workspace.spec.ts",
];
const ignoredPaths = ["**/node_modules/**", "**/dist/**", "**/build/**"];

const browserUse = {
  ...devices["Desktop Chrome"],
  storageState: authFile,
  launchOptions: {
    // Pauses this many ms between actions, e.g. E2E_SLOW_MO=0 to try CI without the pause.
    slowMo: envNumber("E2E_SLOW_MO") ?? (isCI ? 300 : 0),
  },
};

const config: PlaywrightTestConfig = {
  globalSetup: path.resolve(__dirname, "./e2e/global-setup.ts"),
  // The other tests each work in their own workspace, so they can run in parallel. CI uses one
  // worker: the test environment rate-limits (HTTP 429), and two workers went over the limit.
  // Try E2E_WORKERS=2 there once the limit allows it.
  workers: envWorkers() ?? (isCI ? 1 : "25%"),
  // A couple of retries absorbs a one-off network error; more only hides flaky tests and makes
  // a broken test run many times over.
  retries: envNumber("E2E_RETRIES") ?? (isCI ? 2 : 0),
  maxFailures: isCI ? 4 : 10,
  forbidOnly: !!process.env.CI,
  use: {
    baseURL,
    screenshot: "only-on-failure",
    video: process.env.CI ? "on-first-retry" : "retain-on-failure",
    locale: "en-US",
    actionTimeout: 60 * 1000,
    navigationTimeout: 60 * 1000,
  },
  testDir: "./e2e/tests",
  testMatch: "**/*.spec.ts",
  testIgnore: ignoredPaths,
  reporter: process.env.CI
    ? [["blob"], ["github"], ["list"], ["allure-playwright", { resultsDir: allureResultsDir }]]
    : [
        ["list"],
        ["html", { open: "never" }],
        ["allure-playwright", { resultsDir: allureResultsDir }],
      ],
  fullyParallel: false,
  projects: [
    {
      name: "setup",
      testDir: "./e2e/support",
      testMatch: "auth.setup.ts",
      use: {
        ...devices["Desktop Chrome"],
      },
    },
    {
      name: "chromium",
      testIgnore: [...ignoredPaths, ...sharedStateSpecs],
      use: browserUse,
      dependencies: ["setup"],
    },
    {
      // One test at a time (see sharedStateSpecs). e2e/run.mjs runs it after "chromium".
      name: "chromium-shared-state",
      testMatch: sharedStateSpecs,
      workers: 1,
      use: browserUse,
      dependencies: ["setup"],
    },
  ],
  expect: {
    timeout: 60 * 1000,
  },
  timeout: 150 * 1000,
};

export default config;
