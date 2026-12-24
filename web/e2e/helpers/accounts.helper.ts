import { expect } from "@reearth-cms/e2e/fixtures/test";
import type { Page } from "@reearth-cms/e2e/fixtures/test";

/** The one workspace a server in mock accounts mode has (`REEARTH_CMS_ACCOUNTS_MOCK=true`). */
export const MOCK_WORKSPACE_ID = "01kcmswk500000000000000000";

/**
 * Whether the server runs in mock accounts mode, from the workspace in the current URL.
 * Call it on a workspace page, e.g. after `reearth.goto("/")`.
 */
export async function isMockAccountsMode(page: Page): Promise<boolean> {
  await expect(page).toHaveURL(/\/workspace\/[^/?#]+/);
  return page.url().match(/\/workspace\/([^/?#]+)/)?.[1] === MOCK_WORKSPACE_ID;
}
