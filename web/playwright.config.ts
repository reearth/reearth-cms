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

const sharedStateSpecs = [
  "**/auth/auth.spec.ts",
  "**/settings/account/*.spec.ts",
  "**/settings/integrations.spec.ts",
  "**/settings/myIntegrations.spec.ts",
  "**/project/project.spec.ts",
  "**/project/settings.spec.ts",
  "**/workspace/workspace.spec.ts",
];

const config: PlaywrightTestConfig = {
  globalSetup: path.resolve(__dirname, "./e2e/global-setup.ts"),
  workers: process.env.CI ? 1 : "25%",
  retries: process.env.CI ? 2 : 0,
  maxFailures: process.env.CI ? 4 : 10,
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
  testIgnore: ["**/node_modules/**", "**/dist/**", "**/build/**"],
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
      testIgnore: sharedStateSpecs,
      use: {
        ...devices["Desktop Chrome"],
        storageState: authFile,
        launchOptions: {
          slowMo: process.env.CI ? 300 : 0,
        },
      },
      dependencies: ["setup"],
    },
    {
      name: "chromium-shared-state",
      testMatch: sharedStateSpecs,
      workers: 1,
      use: {
        ...devices["Desktop Chrome"],
        storageState: authFile,
        launchOptions: {
          slowMo: process.env.CI ? 300 : 0,
        },
      },
      dependencies: ["chromium"],
    },
  ],
  expect: {
    timeout: 60 * 1000,
  },
  timeout: 150 * 1000,
};

export default config;
