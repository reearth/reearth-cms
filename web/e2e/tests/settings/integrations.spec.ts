import { expect, test } from "@reearth-cms/e2e/fixtures/test";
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

// CMS has one workspace, and an integration the user creates is a member of it straight away,
// with the Owner role. Connecting an integration, changing its role and removing it from the
// workspace are not supported (they return "not supported in mock mode"), so the test checks
// the membership it gets on creation.
test("Created integration is listed in the workspace and can be searched", async ({
  integrationsPage,
  page,
}) => {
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
  });

  await test.step("Verify integration is a member of the workspace", async () => {
    await integrationsPage.integrationsMenuItem.click();
    await page.waitForLoadState("networkidle");
    await expect(integrationsPage.integrationCellById(id)).toBeVisible();
    await expect(integrationsPage.integrationRowById(id)).toContainText("Owner");
    await expect(integrationsPage.connectIntegrationButton).toBeVisible();
    await integrationsPage.connectIntegrationButton.click();
    await expect(integrationsPage.cancelButton).toBeVisible();
    await expect(integrationsPage.dialogIntegrationTextById(id)).toBeHidden();
    await integrationsPage.cancelButton.click();
    await page.waitForLoadState("networkidle");
  });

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
});
