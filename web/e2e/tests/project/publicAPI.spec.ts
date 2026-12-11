import { expect, test } from "@reearth-cms/e2e/fixtures/test";

test.beforeEach(async ({ api, projectPage }) => {
  // Created through the API and deleted after the test by the `api` fixture.
  const project = await api.setupProject();
  await projectPage.open(project);
});

test("@smoke Update settings on Public API page has succeeded", async ({ projectPage }) => {
  await projectPage.publicApiMenuItem.click();
  await expect(projectPage.publicApiHeadingFirst).toBeVisible();
  await expect(projectPage.apiKeyText).toBeVisible();
  await expect(projectPage.newKeyButton).toBeDisabled();
  await expect(projectPage.changeProjectVisibilityButton).toBeEnabled();
});
