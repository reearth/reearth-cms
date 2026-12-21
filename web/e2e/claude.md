# E2E Testing - Page Object Model (POM) Structure

This document describes the structure and patterns used in the E2E testing framework for Reearth CMS.

## 📁 Directory Structure

```
web/e2e/
├── config/              # Configuration files
│   └── config.ts        # Environment config, API settings, access token management
├── fixtures/            # Playwright test fixtures
│   └── test.ts          # Custom fixtures extending Playwright's test with page objects
├── helpers/             # Reusable helper utilities
│   ├── api.helper.ts             # GraphQL test-data setup and cleanup (the `api` fixture)
│   ├── format.helper.ts          # Format utilities (parseConfigBoolean, stateColors)
│   ├── graphql.helper.ts         # GraphQL waits (waitForGraphQL, waitForGraphQLIdle)
│   ├── mock.helper.ts            # Mock data generation (getId)
│   ├── notification.helper.ts    # Notification handling utilities
│   └── viewer.helper.ts          # Viewer utilities (Cesium ready checks)
├── pages/               # Page Object Models (POM)
│   ├── base.page.ts              # Base page class with common methods
│   ├── assets.page.ts            # Assets page interactions
│   ├── login.page.ts             # Login page interactions
│   ├── content.page.ts           # Content management page interactions
│   ├── field-editor.page.ts      # Field editor page interactions
│   ├── integrations.page.ts      # Integrations page interactions
│   ├── license.page.ts           # Project License page interactions
│   ├── member.page.ts            # Member management page interactions
│   ├── project.page.ts           # Project page interactions
│   ├── project-settings.page.ts  # Project settings page interactions
│   ├── readme.page.ts            # Project Readme page interactions
│   ├── request.page.ts           # Request page interactions
│   ├── schema.page.ts            # Schema management page interactions
│   ├── settings.page.ts          # Settings page interactions
│   └── workspace.page.ts         # Workspace page interactions
├── support/             # Support files
│   └── .auth/                    # Authentication state storage (gitignored)
│       └── user.json             # Saved authentication session state
├── global-setup.ts      # Global authentication setup (runs once before all tests)
└── tests/               # Test specifications (organized by domain)
    ├── auth/                     # Authentication tests
    │   └── auth.spec.ts
    ├── project/                  # Project-related tests
    │   ├── assets/               # Asset management tests (2 specs)
    │   │   ├── asset.spec.ts
    │   │   └── compressed-asset.spec.ts
    │   ├── content/              # Content management tests (3 specs)
    │   │   ├── content.spec.ts
    │   │   ├── version.spec.ts
    │   │   └── view.spec.ts
    │   ├── items/
    │   │   ├── fields/           # Field type tests (13 specs)
    │   │   └── metadata/         # Metadata tests (7 specs)
    │   ├── license.spec.ts
    │   ├── publicAPI.spec.ts
    │   ├── overview.spec.ts
    │   ├── project.spec.ts
    │   ├── readme.spec.ts
    │   ├── request.spec.ts
    │   ├── schema.spec.ts
    │   └── settings.spec.ts
    ├── settings/                 # Settings tests
    │   ├── account/
    │   │   ├── general.spec.ts
    │   │   └── lang.spec.ts
    │   ├── integrations.spec.ts
    │   ├── member.spec.ts
    │   ├── myIntegrations.spec.ts
    │   └── settings.spec.ts
    └── workspace/                # Workspace tests
        └── workspace.spec.ts
```

## 🎯 Page Object Model (POM) Pattern

### What is POM?

The Page Object Model is a design pattern that:

- **Separates** test logic from UI interaction code
- **Encapsulates** page elements and actions in reusable classes
- **Improves** test maintainability and readability
- **Reduces** code duplication

### POM Structure in This Project

#### 1. **Base Page** (`base.page.ts`)

All page objects extend `BasePage`, which provides:

- Common locator methods (`getByRole`, `getByText`, `getByLabel`, etc.)
- Navigation methods (`goto`)
- Utility methods (`closeNotification`)

```typescript
export abstract class BasePage {
  protected page: Page;

  constructor(page: Page) {
    this.page = page;
  }

  // Common methods available to all page objects
}
```

#### 2. **Page Objects** (`pages/*.page.ts`)

Each page object contains:

**Locator Getters** - For accessing page elements:

```typescript
get newItemButton(): Locator {
  return this.getByRole("button", { name: "plus New Item" });
}
```

**Action Methods** - For performing operations:

```typescript
async createItem(): Promise<void> {
  await this.getByText("Content").click();
  await this.getByRole("button", { name: "plus New Item" }).click();
  await this.getByRole("button", { name: "Save" }).click();
  await this.closeNotification();
}
```

#### 3. **Test Specs** (`tests/**/*.spec.ts`)

Tests use page objects to interact with the UI:

```typescript
test("Item CRUD has succeeded", async ({ contentPage, projectPage }) => {
  const projectName = getId();
  await projectPage.createProject(projectName);
  await projectPage.gotoProject(projectName);
  await contentPage.createItem();
  // Test assertions...
});
```

## 🔧 Key Components

### Global Setup (`global-setup.ts`)

**Centralized authentication system** that runs once before all tests:

```typescript
async function globalSetup(_config: FullConfig) {
  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext();
  const page = await context.newPage();

  // Perform login using LoginPage
  const loginPage = new LoginPage(page);
  await loginPage.login(userName, password);

  // Save authentication state for reuse
  await context.storageState({ path: authFile });
  await browser.close();
}
```

**Benefits:**

- ⚡ **50-70% faster** - Authentication happens once, not per test suite
- 🔄 **Consistent** - All tests use identical authentication state
- 🎯 **Maintainable** - Single place to update authentication logic

### Fixtures (`fixtures/test.ts`)

Custom Playwright fixtures that automatically initialize page objects:

```typescript
export const test = base.extend<Fixtures>({
  contentPage: async ({ page }, use) => {
    await use(new ContentPage(page));
  },
  loginPage: async ({ page }, use) => {
    await use(new LoginPage(page));
  },
  // ... other page objects
});
```

This allows tests to receive page objects as parameters without manual instantiation.

### Helpers (`helpers/`)

Utility functions that don't belong to any specific page:

- **format.helper.ts**: Format and parse utilities
- **mock.helper.ts**: Test data generation
- **notification.helper.ts**: Notification handling
- **viewer.helper.ts**: Viewer-specific utilities

### Configuration (`config/config.ts`)

Centralized configuration for:

- API endpoints
- User credentials (from environment variables)
- Access token management
- Feature flags

**Required Environment Variables** (in `web/.env`):

```env
REEARTH_CMS_E2E_USERNAME=your-email@example.com
REEARTH_CMS_E2E_PASSWORD=your-password
REEARTH_CMS_E2E_BASEURL=http://localhost:3000/
```

### Login Page (`pages/login.page.ts`)

The `LoginPage` class handles all authentication interactions:

```typescript
export class LoginPage {
  async login(email: string, password: string) {
    await this.emailInput.click();
    await this.emailInput.fill(email);
    await this.passwordInput.click();
    await this.passwordInput.fill(password);
    await this.loginButton.click();
  }
}
```

**Features:**

- 🔐 Handles login form interactions
- 👤 Manages user menu and logout functionality
- 🎯 Uses data-testid for reliable element selection

## 📝 Writing Tests

### Best Practices

1. **Use Page Objects for UI Interactions**

   ```typescript
   // ✅ Good
   await schemaPage.createModel("My Model", "my-model");

   // ❌ Bad
   await page.getByLabel("Model name").fill("My Model");
   await page.getByRole("button", { name: "OK" }).click();
   ```

2. **Keep Test Logic in Test Files**
   - Page objects handle "how" to interact with the UI
   - Test specs define "what" to test

3. **Use Fixtures for Page Objects**

   ```typescript
   test("My test", async ({ schemaPage, contentPage }) => {
     // Page objects are automatically available
   });
   ```

4. **Generate Unique Test Data**

   ```typescript
   import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

   const projectName = getId(); // Generates unique ID
   await projectPage.createProject(projectName);
   ```

5. **Create Test Data Through the API, Not the UI**

   The `api` fixture creates data with GraphQL calls and deletes everything it created after
   the test, pass or fail, so no `afterEach` is needed. By default each test gets its own
   workspace, which keeps tests independent so they can run in parallel.

   ```typescript
   test.beforeEach(async ({ api, projectPage }) => {
     const project = await api.setupProject({ model: true });
     await projectPage.open(project, "schema");
   });
   ```

   Only click through the UI to create something when that is what the test is testing
   (for example `project.spec.ts`).

6. **Wait for the App, Never for Time**

   - After an action that saves or reloads data, wait with `waitForGraphQLIdle(page)` from
     `helpers/graphql.helper.ts`. Don't use `waitForLoadState("networkidle")`; lint flags it.
   - Open an item with `contentPage.openItem(editButton)`. The edit view shows the cached item
     and then reloads it. A reload that brings different values resets the form, so an edit
     made before it finishes is lost. (Before the `Content/Form` fix, any reload did, and CI
     tests the deployed app, which may not have that fix yet.)
   - Before sorting or filtering the content table, call `contentPage.waitForTableRows(n)`:
     a click made while the table reloads is lost.

7. **Specs That Change Account-Wide State**

   Specs that change something every test sees (the account's language, the personal
   workspace's project list, integrations, the login session) are listed in
   `sharedStateSpecs` in `playwright.config.ts`. `yarn e2e` and `yarn e2e-smoke` (`e2e/run.mjs`)
   run them one at a time, after the other tests; a plain `yarn playwright test` of the whole
   suite would run both groups at once. Add a new spec there if it does the same.

## 🏗️ Adding New Tests

### 1. Create or Update Page Object

If the page doesn't have a page object, create one:

```typescript
// pages/my-feature.page.ts
import { BasePage } from "./base.page";
import { type Locator } from "@reearth-cms/e2e/fixtures/test";

export class MyFeaturePage extends BasePage {
  // Locators
  get myButton(): Locator {
    return this.getByRole("button", { name: "My Button" });
  }

  // Actions
  async doSomething(): Promise<void> {
    await this.myButton.click();
    await this.closeNotification();
  }
}
```

### 2. Register Page Object in Fixtures

Add to `fixtures/test.ts`:

```typescript
import { MyFeaturePage } from "../pages/my-feature.page";

export type PageObjects = {
  // ... existing page objects
  myFeaturePage: MyFeaturePage;
};

export const test = base.extend<Fixtures>({
  // ... existing fixtures
  myFeaturePage: async ({ page }, use) => {
    await use(new MyFeaturePage(page));
  },
});
```

### 3. Write Test Spec

Create test file in appropriate domain folder:

```typescript
// tests/my-domain/my-feature.spec.ts
import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

test.beforeEach(async ({ myFeaturePage }) => {
  // Setup
});

test("My feature works correctly", async ({ myFeaturePage }) => {
  await myFeaturePage.doSomething();
  await expect(myFeaturePage.myButton).toBeVisible();
});
```

## 🚀 Running Tests

### Run All Tests

```bash
yarn e2e
```

### Run Smoke Tests Only

```bash
yarn e2e-smoke
```

Smoke tests are a subset of ~25 critical tests that verify core functionality. They run faster than the full suite and are ideal for:

- Quick validation during local development
- CI/CD pipelines
- Pre-push verification

### Run Specific Test File

```bash
yarn playwright test tests/project/schema.spec.ts
```

### Run Tests in UI Mode

```bash
yarn playwright test --ui
```

### Run Tests in Debug Mode

```bash
yarn playwright test --debug
```

### List All Tests

```bash
yarn playwright test --list
```

### List Smoke Tests Only

```bash
yarn playwright test --list --grep @smoke
```

## 📊 Test Statistics

- **Total Tests**: 87
- **Smoke Tests**: ~25 (marked with `@smoke` tag)
- **Page Objects**: 12
- **Helper Files**: 4
- **Test Spec Files**: 39

## 🔗 Import Paths

Always use the `@reearth-cms/e2e/*` alias for imports:

```typescript
// ✅ Correct
import { test } from "@reearth-cms/e2e/fixtures/test";
import { SchemaPage } from "@reearth-cms/e2e/pages/schema.page";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

// ❌ Incorrect
import { test } from "../fixtures/test";
import { SchemaPage } from "./pages/schema.page";
```

## ⚠️ Tests Run Against a DEPLOYED Environment

`.github/workflows/e2e_web.yml` has **no build and no serve step**, and `playwright.config.ts` has
**no `webServer`**. Playwright drives whatever is already deployed at `REEARTH_CMS_E2E_BASEURL`
(the `main` build on `test.reearth.dev`) — never a build of the current branch.

Two consequences:

- **A locator may only reference UI that is already deployed.** A `data-testid` added under
  `web/src/**` is unusable by e2e until that change merges _and_ web redeploys. Using it in the same
  PR produces a 60s `locator.click` timeout with no matching element.
- **A PR that renames a user-facing string must update the matching e2e locator in the same PR**,
  or e2e breaks the moment it deploys. This is exactly how the i18n review in #1920 broke
  `projectPage.exportCSVButton` (`Export CSV` → `Export as CSV`).

## 🛡️ Separation of Concerns

**Important**: E2E tests should NOT import from the main application code:

```typescript
// ❌ Bad - Don't import from main app
import { parseConfigBoolean } from "@reearth-cms/utils/format";
import { SomeEnum } from "@reearth-cms/types";

// ✅ Good - Use e2e helpers
import { parseConfigBoolean } from "@reearth-cms/e2e/helpers/format.helper";
```

This ensures:

- E2E tests remain independent of application internals
- Tests don't break due to application refactoring
- TypeScript compilation issues are avoided

## 📚 Additional Resources

- [Playwright Documentation](https://playwright.dev/)
- [Page Object Model Pattern](https://playwright.dev/docs/pom)
- [Best Practices](https://playwright.dev/docs/best-practices)

## 🔄 Recent Refactorings

### Authentication System Refactoring (2025-10-15)

The authentication system was refactored to use a centralized global setup approach:

#### Changes Made

1. ✅ **Added Global Setup**: Created `global-setup.ts` for one-time authentication
2. ✅ **Created LoginPage**: New page object replacing `auth.page.ts`
3. ✅ **Removed Duplicates**: Deleted `auth.setup.ts` and `auth.page.ts`
4. ✅ **Updated Configuration**: Moved from project-based setup to global setup in `playwright.config.ts`
5. ✅ **Improved Error Handling**: Added console logging and better error messages
6. ✅ **Enhanced Documentation**: Updated README and improved inline comments

#### Breaking Changes

- **Environment Variable**: `REEARTH_CMS_E2E_EMAIL` → `REEARTH_CMS_E2E_USERNAME`
- **Fixture Rename**: `authPage` → `loginPage`

#### Migration Guide

Update test files that use authentication:

```typescript
// Before
test("my test", async ({ authPage }) => {
  await authPage.userMenuLink.click();
});

// After
test("my test", async ({ loginPage }) => {
  await loginPage.userMenuLink.click();
});
```

Update `.env` file:

```env
# Before
REEARTH_CMS_E2E_EMAIL=your-email@example.com

# After
REEARTH_CMS_E2E_USERNAME=your-email@example.com
```

#### Performance Improvements

- ⚡ **50-70% faster test runs** - Authentication happens once
- 🔄 **More reliable** - Consistent auth state across all tests
- 🎯 **Better maintainability** - Single source of truth for login logic

### POM Structure Refactoring (2025-10-01)

The E2E structure was refactored to follow POM standards:

#### Changes Made

1. ✅ Moved utility functions from `project/utils/` into page object methods
2. ✅ Reorganized test files into domain-based structure under `tests/`
3. ✅ Created centralized helpers directory
4. ✅ Updated all imports to use `@reearth-cms/e2e/*` pattern
5. ✅ Separated e2e code from main application code
6. ✅ Fixed TypeScript compilation issues
7. ✅ Updated Playwright configuration for new structure

#### Migration Guide

- `createProject(page)` → `projectPage.createProject(name)`
- `createModel(page, name, key)` → `schemaPage.createModelFromSidebar(name, key)`
- `createWorkspace(page)` → `workspacePage.createWorkspace(name)`
- `createItem(page)` → `contentPage.createItem()`
- All utility constants moved to test files as local constants
