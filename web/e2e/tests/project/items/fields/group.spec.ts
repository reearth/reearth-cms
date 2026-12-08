import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

test.beforeEach(async ({ reearth, projectPage }) => {
  await reearth.goto("/", { waitUntil: "domcontentloaded" });
  const projectName = getId();
  await projectPage.createProject(projectName);
  await projectPage.gotoProject(projectName);
  await projectPage.createModelFromOverview();
});

test.afterEach(async ({ projectPage }, testInfo) => {
  try {
    await projectPage.deleteProject();
  } catch (error) {
    console.error(`[${testInfo.title}] Cleanup (deleteProject) failed:`, error);
  }
});

test("Group field creating and updating has succeeded", async ({
  fieldEditorPage,
  contentPage,
  schemaPage,
  page,
}) => {
  const groupName = "e2e group name";
  const groupKey = "e2e-group-key";

  await test.step("Create group and add text field to group", async () => {
    await expect(schemaPage.textByExact("Reference")).toBeVisible();
    await expect(schemaPage.firstTextByExact("Group")).toBeVisible();

    await schemaPage.createGroup(groupName, groupKey);
    await expect(schemaPage.textByExact("Reference")).toBeHidden();
    await expect(schemaPage.firstTextByExact("Group")).toBeHidden();
    await fieldEditorPage.fieldTypeButton("Text").click();
    await fieldEditorPage.displayNameInput.click();
    await fieldEditorPage.displayNameInput.fill("text1");
    await fieldEditorPage.settingsKeyInput.click();
    await fieldEditorPage.settingsKeyInput.fill("text1");
    await fieldEditorPage.settingsDescriptionInput.click();
    await fieldEditorPage.settingsDescriptionInput.fill("text1 description");
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await expect(schemaPage.groupNameByText("text1#text1")).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Add group field to model with validations disabled", async () => {
    await schemaPage.modelByText("e2e model name").click();
    await schemaPage.lastTextByExact("Group").click();
    await fieldEditorPage.displayNameInput.click();
    await fieldEditorPage.displayNameInput.fill("group1");
    await fieldEditorPage.settingsKeyInput.click();
    await fieldEditorPage.settingsKeyInput.fill("group1");
    await fieldEditorPage.settingsDescriptionInput.click();
    await fieldEditorPage.settingsDescriptionInput.fill("group1 description");
    await fieldEditorPage.antSelectSelector.click();
    await schemaPage.groupNameByText(`${groupName} #${groupKey}`).click();
    await expect(fieldEditorPage.getByLabel("Settings")).toContainText(`${groupName} #${groupKey}`);
    await fieldEditorPage.validationTab.click();
    await expect(fieldEditorPage.makeFieldRequiredLabel.locator("span").nth(1)).toBeDisabled();
    await expect(fieldEditorPage.setFieldAsUniqueLabel.locator("span").nth(1)).toBeDisabled();
    await fieldEditorPage.defaultValueTab.click();
    await expect(fieldEditorPage.setDefaultValueInput).toBeDisabled();
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await expect(schemaPage.fieldsContainer.getByRole("paragraph")).toContainText("group1#group1");
    await page.waitForLoadState("networkidle");
  });

  await test.step("Create item with group field value", async () => {
    await contentPage.contentText.click();
    await contentPage.newItemButton.click();
    await expect(contentPage.firstLabel).toContainText("group1");
    await expect(contentPage.mainRole).toContainText("group1 description");

    await contentPage.fieldInput("text1").click();
    await contentPage.fieldInput("text1").fill("text1");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await contentPage.backButton.click();
    // TO DO: check if the group field shows correctly
    await page.waitForLoadState("networkidle");
  });

  await test.step("Edit item and update group field value", async () => {
    await contentPage.openItem(contentPage.editButton);
    await expect(contentPage.fieldInput("text1")).toHaveValue("text1");
    await contentPage.fieldInput("text1").click();
    await contentPage.fieldInput("text1").fill("new text1");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Update group text field with validations and default value", async () => {
    await schemaPage.schemaSpanText.click();
    await schemaPage.metaDataTab.click();
    await schemaPage.groupMenuItem("e2e group name").locator("span").click();
    await schemaPage.fieldEditButton.click();
    await fieldEditorPage.displayNameInput.click();
    await fieldEditorPage.displayNameInput.fill("new text1");
    await fieldEditorPage.fieldKeyInput.click();
    await fieldEditorPage.fieldKeyInput.fill("new-text1");
    await fieldEditorPage.descriptionInput.click();
    await fieldEditorPage.descriptionInput.fill("new text1 description");
    await fieldEditorPage.supportMultipleValuesCheckbox.check();
    await fieldEditorPage.useAsTitleCheckbox.check();
    await fieldEditorPage.validationTab.click();
    await fieldEditorPage.maxLengthInput.click();
    await fieldEditorPage.maxLengthInput.fill("5");
    await fieldEditorPage.requiredFieldCheckbox.check();
    await fieldEditorPage.uniqueFieldCheckbox.check();
    await fieldEditorPage.defaultValueTab.click();
    await fieldEditorPage.plusNewButton.click();
    await fieldEditorPage.setDefaultValueInput.click();
    await fieldEditorPage.setDefaultValueInput.fill("text12");
    await expect(fieldEditorPage.okButton).toBeDisabled();
    await fieldEditorPage.setDefaultValueInput.click();
    await fieldEditorPage.setDefaultValueInput.fill("text1");
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify field updates applied and validate max length", async () => {
    await contentPage.contentText.click();
    await schemaPage.modelByText("e2e model name").click();
    await contentPage.openItem(contentPage.editButton);
    await expect(contentPage.mainRole).toContainText("new text1(unique)");
    await expect(contentPage.mainRole).toContainText("new text1 description");
    await expect(contentPage.textBoxes).toHaveValue("new text1");
    await expect(contentPage.characterCountText).toBeVisible();
    await expect(contentPage.saveButton).toBeDisabled();
    await contentPage.textBoxes.click();
    await contentPage.textBoxes.fill("text1");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await contentPage.backButton.click();
    await expect(contentPage.editButton).toBeVisible();
  });

  await test.step("Verify default value appears in existing and new items", async () => {
    await contentPage.openItem(contentPage.editButton);
    await expect(contentPage.firstLabel).toContainText("group1");
    await expect(contentPage.textBoxes).toHaveValue("text1");
    await contentPage.backButton.click();
    await expect(contentPage.newItemButton).toBeVisible();
    await contentPage.newItemButton.click();
    await expect(contentPage.firstLabel).toContainText("group1");
    await expect(contentPage.textBoxes).toHaveValue("text1");
  });

  await test.step("Add multiple values to group field and test reordering", async () => {
    await fieldEditorPage.plusNewButton.click();
    await contentPage
      .divFilterByText(/^0 \/ 5$/)
      .getByRole("textbox")
      .click();
    await contentPage
      .divFilterByText(/^0 \/ 5$/)
      .getByRole("textbox")
      .fill("text2");
    await fieldEditorPage.plusNewButton.click();
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await contentPage.backButton.click();
    await expect(contentPage.editButton.first()).toBeVisible();
    await contentPage.openItem(contentPage.editButton.first());
    await expect(contentPage.firstLabel).toContainText("group1");
    await expect(contentPage.textBoxByIndex(0)).toHaveValue("text1");
    await expect(contentPage.textBoxByIndex(1)).toHaveValue("text2");
    await fieldEditorPage.arrowDownButton.first().click();
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await contentPage.backButton.click();
    await expect(contentPage.editButton.first()).toBeVisible();
  });

  await test.step("Verify reordered values persisted", async () => {
    await contentPage.openItem(contentPage.editButton.first());
    await expect(contentPage.firstLabel).toContainText("group1");
    await expect(contentPage.textBoxByIndex(0)).toHaveValue("text2");
    await expect(contentPage.textBoxByIndex(1)).toHaveValue("text1");
    await page.waitForLoadState("networkidle");
  });
});

test("Group field editing has succeeded", async ({
  fieldEditorPage,
  contentPage,
  schemaPage,
  page,
}) => {
  const groupName = `group-${getId()}`;
  const groupKey = `gkey-${getId()}`;

  await test.step("Create group and add text field to group", async () => {
    await expect(schemaPage.textByExact("Reference")).toBeVisible();
    await expect(schemaPage.firstTextByExact("Group")).toBeVisible();

    await schemaPage.createGroup(groupName, groupKey);
    await expect(schemaPage.textByExact("Reference")).toBeHidden();
    await expect(schemaPage.firstTextByExact("Group")).toBeHidden();
    await schemaPage.fieldTypeButton("Text").click();
    await fieldEditorPage.displayNameInput.click();
    await fieldEditorPage.displayNameInput.fill("text1");
    await fieldEditorPage.settingsKeyInput.click();
    await fieldEditorPage.settingsKeyInput.fill("text1");
    await fieldEditorPage.settingsDescriptionInput.click();
    await fieldEditorPage.settingsDescriptionInput.fill("text1 description");
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await expect(schemaPage.groupNameByText("text1#text1")).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Add group field to model and create item", async () => {
    await expect(schemaPage.modelByText("e2e model name")).toBeVisible();
    await schemaPage.modelByText("e2e model name").click();
    await page.waitForLoadState("networkidle");
    await expect(schemaPage.lastTextByExact("Group")).toBeVisible();
    await schemaPage.lastTextByExact("Group").click();
    await expect(fieldEditorPage.displayNameInput).toBeVisible();
    await fieldEditorPage.displayNameInput.click();
    await fieldEditorPage.displayNameInput.fill("group1");
    await fieldEditorPage.settingsKeyInput.click();
    await fieldEditorPage.settingsKeyInput.fill("group1");
    await fieldEditorPage.settingsDescriptionInput.click();
    await fieldEditorPage.settingsDescriptionInput.fill("group1 description");
    await expect(fieldEditorPage.antSelectSelector).toBeVisible();
    await fieldEditorPage.antSelectSelector.click();
    await page.waitForLoadState("networkidle");
    await expect(schemaPage.groupNameByText(`${groupName} #${groupKey}`)).toBeVisible();
    await schemaPage.groupNameByText(`${groupName} #${groupKey}`).click();
    await expect(fieldEditorPage.getByLabel("Settings")).toContainText(`${groupName} #${groupKey}`);
    await expect(fieldEditorPage.validationTab).toBeVisible();
    await fieldEditorPage.validationTab.click();
    await expect(fieldEditorPage.makeFieldRequiredLabel.locator("span").nth(1)).toBeDisabled();
    await expect(fieldEditorPage.setFieldAsUniqueLabel.locator("span").nth(1)).toBeDisabled();
    await expect(fieldEditorPage.defaultValueTab).toBeVisible();
    await fieldEditorPage.defaultValueTab.click();
    await expect(fieldEditorPage.setDefaultValueInput).toBeDisabled();
    await expect(fieldEditorPage.okButton).toBeVisible();
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await expect(schemaPage.fieldsContainer.getByRole("paragraph")).toContainText("group1#group1");
    await expect(contentPage.contentText).toBeVisible();
    await contentPage.contentText.click();
    await page.waitForLoadState("networkidle");
    await expect(contentPage.tableHead).toContainText("group1");
    await expect(contentPage.newItemButton).toBeVisible();
    await contentPage.newItemButton.click();
    await page.waitForLoadState("networkidle");
    await expect(contentPage.firstLabel).toContainText("group1");
    await expect(contentPage.mainRole).toContainText("group1 description");

    await expect(contentPage.fieldInput("text1")).toBeVisible();
    await contentPage.fieldInput("text1").click();
    await contentPage.fieldInput("text1").fill("text1");
    await expect(contentPage.saveButton).toBeVisible();
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Enable multiple values for group field", async () => {
    await expect(schemaPage.schemaText).toBeVisible();
    await schemaPage.schemaText.click();
    await page.waitForLoadState("networkidle");
    await expect(schemaPage.fieldEditButton).toBeVisible();
    await schemaPage.fieldEditButton.click();
    await page.waitForLoadState("networkidle");
    await expect(fieldEditorPage.displayNameInput).toBeVisible();
    await fieldEditorPage.displayNameInput.click();
    await fieldEditorPage.displayNameInput.fill("new group1");
    await fieldEditorPage.fieldKeyInput.click();
    await fieldEditorPage.fieldKeyInput.fill("new-group1");
    await fieldEditorPage.descriptionInput.click();
    await fieldEditorPage.descriptionInput.fill("new group1 description");
    await expect(fieldEditorPage.supportMultipleValuesCheckbox).toBeVisible();
    await fieldEditorPage.supportMultipleValuesCheckbox.check();
    await expect(fieldEditorPage.useAsTitleCheckbox).toBeHidden();
    await expect(fieldEditorPage.okButton).toBeVisible();
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify multiple values support and add second group instance", async () => {
    await expect(contentPage.contentText).toBeVisible();
    await contentPage.contentText.click();
    await page.waitForLoadState("networkidle");
    await expect(contentPage.tableHead).toContainText("new group1");
    await expect(contentPage.editButton).toBeVisible();
    await contentPage.openItem(contentPage.editButton);
    await page.waitForLoadState("networkidle");
    await expect(contentPage.mainRole).toContainText("new group1");
    await expect(contentPage.mainRole).toContainText("new group1 (1)");
    await expect(contentPage.mainRole).toContainText("new group1 description");
    await expect(contentPage.fieldInput("text1")).toHaveValue("text1");
    await expect(fieldEditorPage.plusNewButton).toBeVisible();
    await fieldEditorPage.plusNewButton.click();
    await page.waitForLoadState("networkidle");
    await expect(contentPage.mainRole).toContainText("new group1 (2)");
    await contentPage.textBoxByIndex(1).click();
    await contentPage.textBoxByIndex(1).fill("text1-2");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await contentPage.backButton.click();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify multiple group values persisted", async () => {
    await expect(contentPage.editButton).toBeVisible();
    await contentPage.openItem(contentPage.editButton);
    await expect(contentPage.mainRole).toContainText("new group1");
    await expect(contentPage.textBoxByIndex(0)).toHaveValue("text1");
    await expect(contentPage.textBoxByIndex(1)).toHaveValue("text1-2");
    await expect(contentPage.backButton).toBeVisible();
    await contentPage.backButton.click();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Create new item with single group value", async () => {
    await expect(contentPage.newItemButton).toBeVisible();
    await contentPage.newItemButton.click();
    await expect(fieldEditorPage.plusNewButton).toBeVisible();
    await fieldEditorPage.plusNewButton.click();
    await page.waitForLoadState("networkidle");
    await expect(contentPage.fieldInput("text1")).toBeVisible();
    await contentPage.fieldInput("text1").click();
    await contentPage.fieldInput("text1").fill("text1");
    await expect(contentPage.saveButton).toBeEnabled();
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await expect(contentPage.backButton).toBeVisible();
    await contentPage.backButton.click();
    await expect(contentPage.editButton.first()).toBeVisible();
    await contentPage.openItem(contentPage.editButton.first());
    await expect(contentPage.fieldInput("text1")).toBeVisible();
    await expect(contentPage.fieldInput("text1")).toHaveValue("text1");
    await page.waitForLoadState("networkidle");
  });

  await test.step("Add multiple default values to group text field", async () => {
    await schemaPage.schemaSpanText.click();
    await schemaPage.groupMenuItem(groupName).locator("span").click();
    await schemaPage.fieldEditButton.click();
    await fieldEditorPage.supportMultipleValuesCheckbox.check();
    await fieldEditorPage.defaultValueTab.click();
    await fieldEditorPage.plusNewButton.click();
    await fieldEditorPage.defaultValueInput.nth(0).click();
    await fieldEditorPage.defaultValueInput.nth(0).fill("text1");
    await fieldEditorPage.plusNewButton.click();
    await fieldEditorPage.defaultValueInput.nth(1).click();
    await fieldEditorPage.defaultValueInput.nth(1).fill("text2");
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Create item with multiple group instances and test default values with reordering", async () => {
    await expect(contentPage.contentText).toBeVisible();
    await contentPage.contentText.click();
    await expect(schemaPage.modelByText("e2e model name")).toBeVisible();
    await schemaPage.modelByText("e2e model name").click();
    await expect(contentPage.tableHead).toContainText("new group1");
    await expect(contentPage.newItemButton).toBeVisible();
    await contentPage.newItemButton.click();
    await expect(fieldEditorPage.plusNewButton).toBeVisible();
    await fieldEditorPage.plusNewButton.click();
    await page.waitForLoadState("networkidle");
    await expect(contentPage.textBoxByIndex(0)).toBeVisible();
    await expect(contentPage.textBoxByIndex(0)).toHaveValue("text1");
    await expect(contentPage.textBoxByIndex(1)).toHaveValue("text2");
    await fieldEditorPage.plusNewButton.nth(1).click();
    await expect(contentPage.textBoxByIndex(2)).toHaveValue("text1");
    await expect(contentPage.textBoxByIndex(3)).toHaveValue("text2");
    await fieldEditorPage.arrowDownButton.nth(3).click();
    await expect(contentPage.saveButton).toBeEnabled();
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await expect(contentPage.backButton).toBeVisible();
    await contentPage.backButton.click();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify reordered group instance values persisted", async () => {
    await expect(contentPage.tableHead).toBeVisible();
    await expect(contentPage.editButton.first()).toBeVisible();
    await contentPage.openItem(contentPage.editButton.first());
    await expect(contentPage.textBoxByIndex(0)).toBeVisible();
    await expect(contentPage.textBoxByIndex(0)).toHaveValue("text1");
    await expect(contentPage.textBoxByIndex(1)).toHaveValue("text2");
    await expect(contentPage.textBoxByIndex(2)).toHaveValue("text2");
    await expect(contentPage.textBoxByIndex(3)).toHaveValue("text1");
    await page.waitForLoadState("networkidle");
  });
});
