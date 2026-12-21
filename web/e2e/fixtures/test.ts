import { test as base } from "@playwright/test";
import type { Page } from "@playwright/test";

import { trackGraphQLCredentials } from "@reearth-cms/e2e/helpers/api.helper";
import { trackGraphQLRequests } from "@reearth-cms/e2e/helpers/graphql.helper";

import { config, getAccessToken, isCI } from "../config/config";
import type { Config } from "../config/config";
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

type Fixtures = { reearth: Reearth; slowMarker: undefined } & PageObjects;

export const test = base.extend<Fixtures>({
  page: async ({ page }, use) => {
    trackGraphQLRequests(page);
    trackGraphQLCredentials(page);
    await use(page);
  },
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
  type Browser,
  type Page,
  type Locator,
  type TestInfo,
  type Request,
  type Response,
} from "@playwright/test";
