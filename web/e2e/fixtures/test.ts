import { test as base } from "@playwright/test";
import type { Page } from "@playwright/test";

import { config, getAccessToken, isCI } from "../config/config";
import type { Config } from "../config/config";
import { E2EApi } from "@reearth-cms/e2e/helpers/api.helper";
import { trackGraphQLRequests } from "@reearth-cms/e2e/helpers/graphql.helper";
import { AssetsPage } from "../pages/assets.page";
import { ContentPage } from "../pages/content.page";
import { FieldEditorPage } from "../pages/field-editor.page";
import { GeometryEditorPage } from "../pages/geometry-editor.page";
import { IntegrationsPage } from "../pages/integrations.page";
import { LicensePage } from "../pages/license.page";
import { LoginPage } from "../pages/login.page";
import { MemberPage } from "../pages/member.page";
import { ProjectSettingsPage } from "../pages/project-settings.page";
import { ProjectPage } from "../pages/project.page";
import { ReadmePage } from "../pages/readme.page";
import { RequestPage } from "../pages/request.page";
import { SchemaPage } from "../pages/schema.page";
import { SettingsPage } from "../pages/settings.page";
import { WorkspacePage } from "../pages/workspace.page";

export type PageObjects = {
  assetsPage: AssetsPage;
  licensePage: LicensePage;
  loginPage: LoginPage;
  contentPage: ContentPage;
  fieldEditorPage: FieldEditorPage;
  geometryEditorPage: GeometryEditorPage;
  integrationsPage: IntegrationsPage;
  memberPage: MemberPage;
  projectPage: ProjectPage;
  readmePage: ReadmePage;
  requestPage: RequestPage;
  schemaPage: SchemaPage;
  settingsPage: SettingsPage;
  workspacePage: WorkspacePage;
  projectSettingsPage: ProjectSettingsPage;
};

export type Reearth = {
  goto: Page["goto"];
  token: string | undefined;
  gql: <T = unknown>(
    query: string,
    variables?: Record<string, unknown>,
    options?: { ignoreError?: boolean },
  ) => Promise<T>;
} & Config;

type Fixtures = { reearth: Reearth; api: E2EApi; slowMarker: undefined } & PageObjects;

export const test = base.extend<Fixtures>({
  reearth: async ({ page, request }, use) => {
    use({
      ...config,
      token: getAccessToken(),
      async goto(url, options) {
        const res = await page.goto(url, options);
        if (this.token) {
          await page.evaluate(`window.REEARTH_E2E_ACCESS_TOKEN = ${JSON.stringify(this.token)};`);
        }
        return res;
      },
      async gql(query, variables, options) {
        if (!this.token) throw new Error("access token is not initialized");

        const resp = await request.post(config.api + "/graphql", {
          data: {
            query,
            variables,
          },
          headers: {
            Authorization: `Bearer ${this.token}`,
          },
        });

        const body = await resp.json();
        if (!options?.ignoreError && (!resp.ok() || body.errors)) {
          throw new Error(`GraphQL error: ${JSON.stringify(body)}`);
        }

        return body;
      },
    });
  },

  // Counts in-flight GraphQL requests, for waitForGraphQLIdle.
  page: async ({ page }, use) => {
    // With a token from the environment, the app signs in with window.REEARTH_E2E_ACCESS_TOKEN.
    // An init script sets it on every page load, so direct navigation (page.goto) keeps it too,
    // not only reearth.goto.
    const token = getAccessToken();
    if (token) {
      await page.addInitScript(t => {
        (window as Window & { REEARTH_E2E_ACCESS_TOKEN?: string }).REEARTH_E2E_ACCESS_TOKEN = t;
      }, token);
    }
    trackGraphQLRequests(page);
    await use(page);
  },

  /**
   * Creates test data through the GraphQL API and deletes it all after the test,
   * whether the test passed or not.
   */
  api: async ({ page, baseURL, storageState }, use, testInfo) => {
    const api = await E2EApi.create(page.request, baseURL ?? "", storageState);
    await use(api);
    // A failed delete leaves data in the shared test account, so it's shown in the report too.
    for (const failure of await api.cleanup()) {
      testInfo.annotations.push({ type: "cleanup failed", description: failure });
    }
  },

  slowMarker: [
    // eslint-disable-next-line no-empty-pattern
    async ({}, use, testInfo) => {
      if (isCI) testInfo.slow();
      await use(undefined);
    },
    { auto: true },
  ],

  assetsPage: async ({ page }, use) => {
    await use(new AssetsPage(page));
  },

  licensePage: async ({ page }, use) => {
    await use(new LicensePage(page));
  },

  loginPage: async ({ page }, use) => {
    await use(new LoginPage(page));
  },

  contentPage: async ({ page }, use) => {
    await use(new ContentPage(page));
  },

  fieldEditorPage: async ({ page }, use) => {
    await use(new FieldEditorPage(page));
  },

  geometryEditorPage: async ({ page }, use) => {
    await use(new GeometryEditorPage(page));
  },

  memberPage: async ({ page }, use) => {
    await use(new MemberPage(page));
  },

  projectPage: async ({ page }, use) => {
    await use(new ProjectPage(page));
  },

  projectSettingsPage: async ({ page }, use) => {
    await use(new ProjectSettingsPage(page));
  },

  readmePage: async ({ page }, use) => {
    await use(new ReadmePage(page));
  },

  requestPage: async ({ page }, use) => {
    await use(new RequestPage(page));
  },

  schemaPage: async ({ page }, use) => {
    await use(new SchemaPage(page));
  },

  settingsPage: async ({ page }, use) => {
    await use(new SettingsPage(page));
  },

  workspacePage: async ({ page }, use) => {
    await use(new WorkspacePage(page));
  },

  integrationsPage: async ({ page }, use) => {
    await use(new IntegrationsPage(page));
  },
});

export {
  chromium,
  expect,
  type Page,
  type Locator,
  type Request,
  type Response,
} from "@playwright/test";
