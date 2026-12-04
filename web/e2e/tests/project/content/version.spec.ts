import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import { stateColors } from "@reearth-cms/e2e/helpers/format.helper";

const dateReg = /([0-9]{4})\/(0[1-9]|1[0-2])\/([0-2][0-9]|3[01]), ([01][0-9]|2[0-3]):[0-5][0-9]/;
const requestTitle = "e2e request title";

const fieldName = "text";

function getRgb(colorCode: string) {
  return `rgb(${String(
    colorCode
      .slice(1)
      .match(/.{2}/g)
      ?.map(hex => parseInt(hex, 16)),
  ).replaceAll(",", ", ")})`;
}

test.beforeEach(async ({ api, fieldEditorPage, projectPage, contentPage, schemaPage }) => {
  // Created through the API and deleted after the test by the `api` fixture.
  const project = await api.setupProject({ model: true });
  await projectPage.open(project, "schema");
  await fieldEditorPage.fieldTypeButton("Text").click();
  await schemaPage.handleFieldForm(fieldName);
  await projectPage.contentMenuItem.click();
  await contentPage.newItemButton.click();
  await contentPage.fieldInput(fieldName).fill("1");
  // Saving opens the new item's edit view, which the tests edit straight away.
  const itemLoaded = contentPage.waitForItemLoad();
  await contentPage.clickAndExpectSuccess(contentPage.saveButton);
  await itemLoaded;

  await contentPage.versionHistoryTab.click();
});

test("@smoke Read versions successfully", async ({ contentPage }) => {
  const requestStatus = contentPage.requestStatusElement;
  await expect(contentPage.textByRegex(dateReg)).toBeVisible();
  await expect(contentPage.currentVersionText).toBeVisible();
  await expect(contentPage.textByRegex(/Created By .*/)).toBeVisible();
  await expect(requestStatus).toHaveCSS("background-color", getRgb(stateColors.DRAFT));
  await requestStatus.hover();
  await expect(contentPage.tooltipByName("DRAFT")).toBeVisible();

  await contentPage.createRequest(requestTitle);
  const request = contentPage.requestLink(requestTitle);
  await expect(request).toBeVisible();
  await expect(requestStatus).toHaveCSS("background-color", getRgb(stateColors.REVIEW));
  await requestStatus.hover();
  await expect(contentPage.tooltipByName("REVIEW")).toBeVisible();
  const itemId = contentPage.url().split("/").at(-1) as string;
  await request.click();
  await contentPage.clickAndExpectSuccess(contentPage.approveButton);
  await contentPage.itemIdButton(itemId).click();
  await contentPage.versionHistoryTab.click();
  await expect(request).toBeHidden();
  await expect(requestStatus).toHaveCSS("background-color", getRgb(stateColors.PUBLIC));
  await requestStatus.hover();
  await expect(contentPage.tooltipByName("PUBLIC")).toBeVisible();

  await contentPage.fieldInput(fieldName).fill("2");
  await contentPage.clickAndExpectSuccess(contentPage.saveButton);

  await expect(contentPage.textByRegex(dateReg)).toHaveCount(2);
  await expect(contentPage.textByRegex(/Updated By .*/)).toBeVisible();
  await expect(requestStatus.first()).toHaveCSS("background-color", getRgb(stateColors.DRAFT));
  await expect(requestStatus.last()).toHaveCSS("background-color", getRgb(stateColors.PUBLIC));
});

test.describe("Version details", () => {
  test.beforeEach(async ({ contentPage }) => {
    await expect(contentPage.fieldInput(fieldName)).toHaveValue("1");
    await contentPage.fieldInput(fieldName).fill("2");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await expect(contentPage.textByRegex(dateReg)).toHaveCount(2);
    await expect(contentPage.fieldInput(fieldName)).toHaveValue("2");

    await contentPage.textByRegex(dateReg).last().click();
  });

  test("Read a version details successfully", async ({ contentPage }) => {
    await expect(contentPage.versionHistoryTab).toBeHidden();
    await expect(contentPage.fieldInput(fieldName).first()).toHaveValue("2");
    await expect(contentPage.fieldInput(fieldName).last()).toHaveValue("1");

    await contentPage.backButtonLast.click();
    await expect(contentPage.versionHistoryTab).toBeVisible();
  });

  test("Restore a version successfully", async ({ contentPage }) => {
    const saveButton = contentPage.saveButton;
    await expect(saveButton).toBeDisabled();
    await contentPage.restoreButton.click();
    await contentPage.restoreButtonAlert.click();
    await expect(saveButton).toBeEnabled();
    await expect(contentPage.versionHistoryTab).toBeVisible();
    await expect(contentPage.fieldInput(fieldName)).toHaveValue("1");
    await contentPage.currentVersionTextExact.click();
    await contentPage.restoreButtonMain.click();
    await contentPage.restoreButtonAlertFirst.click();
    await expect(saveButton).toBeDisabled();
    await expect(contentPage.versionHistoryTab).toBeVisible();
    await expect(contentPage.fieldInput(fieldName)).toHaveValue("2");
  });
});
