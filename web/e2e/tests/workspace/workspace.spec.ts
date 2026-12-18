import { config } from "@reearth-cms/e2e/config/config";
import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import { parseConfigBoolean } from "@reearth-cms/e2e/helpers/format.helper";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

const disableWorkspaceUI = parseConfigBoolean(config.disableWorkspaceUi);

test.beforeEach(async ({ reearth }) => {
  test.skip(disableWorkspaceUI, "Workspace UI is disabled in this configuration");
  await reearth.goto("/", { waitUntil: "domcontentloaded" });
});

test("@smoke Workspace CRUD has succeeded", async ({ workspacePage }) => {
  const workspaceName = getId();
  const newWorkspaceName = getId();

  await workspacePage.createWorkspaceButton.click();
  await workspacePage.workspaceNameInput.click();
  await workspacePage.workspaceNameInput.fill(workspaceName);
  await workspacePage.clickAndExpectSuccess(workspacePage.createWorkspaceSubmitButton);

  await workspacePage.openWorkspaceSettings();
  await workspacePage.workspaceNameSettingsInput.click();
  await workspacePage.workspaceNameSettingsInput.fill(newWorkspaceName);
  await workspacePage.clickAndExpectSuccess(workspacePage.saveChangesButton);

  await expect(workspacePage.header).toContainText(newWorkspaceName);
  await workspacePage.removeWorkspaceButton.click();
  await workspacePage.clickAndExpectSuccess(workspacePage.okButton);

  await workspacePage.workspaceMenuTrigger.click();
  await workspacePage.currentWorkspaceMenuItem.click();
  await expect(workspacePage.newWorkspaceMenuItem).toBeVisible();
  await expect(workspacePage.workspaceTextByName(newWorkspaceName)).toBeHidden();
});

test("Workspace Creating from the workspace dropdown has succeeded", async ({ workspacePage }) => {
  const workspaceName = getId();

  await workspacePage.workspaceMenuTrigger.click();
  await workspacePage.currentWorkspaceMenuItem.click();
  await workspacePage.newWorkspaceMenuItem.click();
  await workspacePage.workspaceNameInput.click();
  await workspacePage.workspaceNameInput.fill(workspaceName);
  await workspacePage.clickAndExpectSuccess(workspacePage.createWorkspaceSubmitButton);
  await expect(workspacePage.header).toContainText(workspaceName);

  await workspacePage.openWorkspaceSettings();
  await workspacePage.removeWorkspaceButton.click();
  await workspacePage.clickAndExpectSuccess(workspacePage.okButton);
});
