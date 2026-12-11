import { expect, test } from "@reearth-cms/e2e/fixtures/test";

test.beforeEach(async ({ api, fieldEditorPage, projectPage, contentPage, schemaPage }) => {
  // Created through the API and deleted after the test by the `api` fixture.
  const project = await api.setupProject({ model: true });
  await projectPage.open(project, "schema");

  await fieldEditorPage.fieldTypeButton("Text").click();
  await schemaPage.handleFieldForm("text");
  await projectPage.contentMenuItem.click();
  await contentPage.newItemButton.click();
  await contentPage.fieldInput("text").fill("test");
  await contentPage.clickAndExpectSuccess(contentPage.saveButton);
  await projectPage.schemaMenuItem.click();
  await schemaPage.metaDataTab.click();
  await schemaPage.booleanListItem.click();
  await schemaPage.handleFieldForm("boolean");
  await projectPage.contentMenuItem.click();
});

test("Updating metadata added later from table has succeeded", async ({ contentPage }) => {
  await contentPage.clickAndExpectSuccess(contentPage.allSwitches);
  await contentPage.clickAndExpectSuccess(contentPage.allSwitches);
  await contentPage.clickAndExpectSuccess(contentPage.allSwitches);
  await contentPage.openItem(contentPage.editButton);
  await expect(contentPage.fieldInput("boolean")).toHaveAttribute("aria-checked", "true");
});

test("Updating metadata added later from edit page has succeeded", async ({ contentPage }) => {
  await contentPage.openItem(contentPage.editButton);
  await expect(contentPage.fieldInput("text")).toHaveValue("test");
  await contentPage.clickAndExpectSuccess(contentPage.fieldInput("boolean"));
  await contentPage.backButtonRole.click();
  await expect(contentPage.allSwitches).toHaveAttribute("aria-checked", "true");
});
