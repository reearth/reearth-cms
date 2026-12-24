import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import { isMockAccountsMode } from "@reearth-cms/e2e/helpers/accounts.helper";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

let id: string;

test.beforeEach(async ({ reearth }) => {
  await reearth.goto("/", { waitUntil: "domcontentloaded" });
  id = getId();
});

test.afterEach(async ({ integrationsPage }) => {
  await integrationsPage.myIntegrationsMenuItem.click();
  await expect(integrationsPage.integrationTextById(id)).toBeVisible();
  await integrationsPage.integrationTextById(id).click();
  await integrationsPage.removeIntegrationButton.click();
  await integrationsPage.okButton.click();
  await expect(integrationsPage.integrationTextById(id)).toBeHidden();
});

// The test runs in both accounts modes. In mock mode (`REEARTH_CMS_ACCOUNTS_MOCK=true`) CMS has one
// workspace, and an integration the user creates is a member of it straight away, with the Owner
// role; connecting it, changing its role and removing it are not supported. In the normal mode,
// the test connects the integration, changes its role and removes it.
test("Integration membership and searching has succeeded", async ({ integrationsPage, page }) => {
  const mockMode = await isMockAccountsMode(page);

  await test.step("Create integration", async () => {
    await integrationsPage.myIntegrationsMenuItem.click();
    await expect(integrationsPage.createIntegrationButton).toBeVisible();
    await integrationsPage.createIntegrationButton.click();
    await expect(integrationsPage.integrationNameInput).toBeVisible();
    await integrationsPage.integrationNameInput.click();
    await integrationsPage.integrationNameInput.fill(id);
    await integrationsPage.descriptionInput.click();
    await integrationsPage.descriptionInput.fill("e2e integration description");
    await integrationsPage.clickAndExpectSuccess(integrationsPage.createButton);
    await page.waitForLoadState("networkidle");
    await integrationsPage.integrationsMenuItem.click();
    await page.waitForLoadState("networkidle");
    // The table shows 10 rows per page in no fixed order, and the shared workspace can have more
    // integrations; searching lists only this one, on the first page.
    await integrationsPage.searchInput.click();
    await integrationsPage.searchInput.fill(id);
    await integrationsPage.searchButton.click();
    await page.waitForLoadState("networkidle");
  });

  if (mockMode) {
    await test.step("Verify integration is a member as Owner (mock mode)", async () => {
      await expect(integrationsPage.integrationCellById(id)).toBeVisible();
      await expect(integrationsPage.integrationRowById(id)).toContainText("Owner");
    });
  } else {
    await test.step("Connect integration", async () => {
      await expect(integrationsPage.integrationCellById(id)).toBeHidden();
      await expect(integrationsPage.connectIntegrationButton).toBeVisible();
      await integrationsPage.connectIntegrationButton.click();
      await expect(integrationsPage.dialogIntegrationTextById(id)).toBeVisible();
      await integrationsPage.dialogIntegrationTextById(id).click();
      await expect(integrationsPage.connectButton).toBeVisible();
      await integrationsPage.clickAndExpectSuccess(integrationsPage.connectButton);
      await page.waitForLoadState("networkidle");
      await expect(integrationsPage.integrationCellById(id)).toBeVisible();
    });
  }

  await test.step("Verify the connect dialog doesn't offer a member", async () => {
    await expect(integrationsPage.connectIntegrationButton).toBeVisible();
    await integrationsPage.connectIntegrationButton.click();
    await expect(integrationsPage.cancelButton).toBeVisible();
    await expect(integrationsPage.dialogIntegrationTextById(id)).toBeHidden();
    await integrationsPage.cancelButton.click();
    await page.waitForLoadState("networkidle");
  });

  if (!mockMode) {
    await test.step("Update role", async () => {
      await integrationsPage.searchInput.click();
      await integrationsPage.searchInput.fill(id);
      await integrationsPage.searchButton.click();
      await page.waitForLoadState("networkidle");
      await expect(integrationsPage.integrationSettingsButtonById(id)).toBeVisible();
      await integrationsPage.integrationSettingsButtonById(id).click();
      await expect(integrationsPage.readerRoleOption).toBeVisible();
      await integrationsPage.readerRoleOption.click();
      await integrationsPage.writerRoleOption.click();
      await expect(integrationsPage.saveButton).toBeVisible();
      await integrationsPage.clickAndExpectSuccess(integrationsPage.saveButton);
      await expect(integrationsPage.integrationRowById(id)).toContainText("Writer", {
        ignoreCase: true,
      });
      await page.waitForLoadState("networkidle");
    });
  }

  await test.step("Test search filtering", async () => {
    await integrationsPage.searchInput.click();
    await integrationsPage.searchInput.fill("no integration");
    await integrationsPage.searchButton.click();
    await page.waitForLoadState("networkidle");
    await expect(integrationsPage.integrationCellById(id)).toBeHidden();
    await integrationsPage.searchInput.click();
    await integrationsPage.searchInput.fill(id);
    await integrationsPage.searchButton.click();
    await page.waitForLoadState("networkidle");
    await expect(integrationsPage.integrationCellById(id)).toBeVisible();
  });

  if (!mockMode) {
    await test.step("Remove integration from the workspace and verify", async () => {
      // Select only this integration's row: the workspace may have other integrations.
      await integrationsPage.integrationCheckboxById(id).check();
      await expect(integrationsPage.removeButton).toBeVisible();
      await integrationsPage.clickAndExpectSuccess(integrationsPage.removeButton);
      await page.waitForLoadState("networkidle");
      await expect(integrationsPage.integrationCellById(id)).toBeHidden();
      await expect(integrationsPage.connectIntegrationButton).toBeVisible();
      await integrationsPage.connectIntegrationButton.click();
      await expect(integrationsPage.dialogIntegrationTextById(id)).toBeVisible();
      await expect(integrationsPage.cancelButton).toBeVisible();
      await integrationsPage.cancelButton.click();
      await page.waitForLoadState("networkidle");
    });
  }
});
