import { SchemaFieldType } from "@reearth-cms/components/molecules/Schema/types";
import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

/** A point's coordinates as Monaco renders them, whatever the spacing. */
const coordinates = (lng: number, lat: number): RegExp =>
  new RegExp(`"coordinates":\\s*\\[${lng},\\s*${lat}\\]`);

/** A complete GeoJSON point, formatted the way the assertions below expect Monaco to show it. */
const point = (lng: number, lat: number): string =>
  `{\n  "type": "Point",\n  "coordinates": [${lng}, ${lat}]\n}`;

// The project each test creates; the afterEach deletes it, with its models, through the API.
let projectId: string | undefined;

test.beforeEach(async ({ reearth, projectPage }) => {
  await reearth.goto("/", { waitUntil: "domcontentloaded" });
  const projectName = getId();
  await projectPage.createProject(projectName);
  await projectPage.gotoProject(projectName);
  projectId = projectPage.currentProjectId();
  await projectPage.createModelFromOverview();
});

test.afterEach(async ({ projectPage }) => {
  if (!projectId) return;
  await projectPage.deleteProjectsViaApi([projectId]);
  projectId = undefined;
});

test("GeometryObject field creating and updating has succeeded", async ({
  page,
  fieldEditorPage,
  contentPage,
}) => {
  await test.step("Create GeometryObject field with Point support", async () => {
    await fieldEditorPage.selectFieldType(SchemaFieldType.GeometryObject);
    await fieldEditorPage.displayNameInput.click();
    await fieldEditorPage.displayNameInput.fill("geometryObject1");
    await fieldEditorPage.settingsDescriptionInput.click();
    await fieldEditorPage.settingsDescriptionInput.fill("geometryObject1 description");
    await fieldEditorPage.pointCheckbox.check();
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify field created and navigate to new item", async () => {
    await expect(fieldEditorPage.fieldsContainerParagraph).toContainText(
      "geometryObject1#geometryobject1",
    );
    await contentPage.contentText.click();
    await contentPage.newItemButton.click();
    await expect(contentPage.labelElement()).toContainText("geometryObject1");
    await expect(contentPage.mainElement).toContainText("geometryObject1 description");
    await page.waitForLoadState("networkidle");
  });

  await test.step("Add Point geometry with coordinates [0, 0]", async () => {
    await contentPage.typeInMonacoEditor(contentPage.viewLinesEditor, point(0, 0));
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
  });

  await test.step("Verify geometry saved correctly", async () => {
    await contentPage.backButton.click();
    await expect(contentPage.nthTableColumnButton(5)).toBeVisible();
    await contentPage.nthTableColumnButton(5).click();
    await expect(contentPage.geometryMiniMap).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Edit item and update geometry to [1, 0]", async () => {
    await contentPage.openItem(contentPage.editButton);
    // The list shows a map, so the stored coordinates are checked in the item's editor.
    await expect(contentPage.viewLinesEditor).toContainText(coordinates(0, 0));
    await contentPage.clearLegacyGeometryEditor();
    await contentPage.typeInMonacoEditor(contentPage.viewLinesEditor, point(1, 0));
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
  });

  await test.step("Verify updated geometry", async () => {
    await contentPage.backButton.click();
    await expect(contentPage.nthTableColumnButton(5)).toBeVisible();
    await contentPage.nthTableColumnButton(5).click();
    await expect(contentPage.geometryMiniMap).toBeVisible();
    await contentPage.openItem(contentPage.editButton);
    await expect(contentPage.viewLinesEditor).toContainText(coordinates(1, 0));
    await page.waitForLoadState("networkidle");
  });
});

test("GeometryObject field editing has succeeded", async ({
  page,
  fieldEditorPage,
  contentPage,
  schemaPage,
}) => {
  await test.step("Create GeometryObject field with default value", async () => {
    await fieldEditorPage.selectFieldType(SchemaFieldType.GeometryObject);
    await fieldEditorPage.displayNameInput.click();
    await fieldEditorPage.displayNameInput.fill("geometryObject1");
    await fieldEditorPage.settingsDescriptionInput.click();
    await fieldEditorPage.settingsDescriptionInput.fill("geometryObject1 description");
    await fieldEditorPage.pointCheckbox.check();
    await fieldEditorPage.defaultValueTab.click();
    await fieldEditorPage.typeInMonacoEditor(fieldEditorPage.viewLinesEditor, point(0, 0));
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Create new item and verify default value applied", async () => {
    await contentPage.contentText.click();
    await expect(contentPage.tableHead).toContainText("geometryObject1");
    await contentPage.newItemButton.click();
    await expect(contentPage.viewLinesEditor).toContainText(
      '{  "type": "Point",  "coordinates": [0, 0]}',
    );
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
  });

  await test.step("Verify item saved with default geometry", async () => {
    await contentPage.backButton.click();
    await expect(contentPage.nthTableColumnButton(5)).toBeVisible();
    await contentPage.nthTableColumnButton(5).click();
    await expect(contentPage.geometryMiniMap).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Edit field settings: rename, enable multiple values, and validations", async () => {
    await schemaPage.schemaText.click();
    await fieldEditorPage.ellipsisMenuButton.click();
    await fieldEditorPage.displayNameInput.click();
    await fieldEditorPage.displayNameInput.fill("new geometryObject1");
    await fieldEditorPage.fieldKeyInput.click();
    await fieldEditorPage.fieldKeyInput.fill("new-geometryobject1");
    await fieldEditorPage.descriptionOptionalInput.click();
    await fieldEditorPage.descriptionOptionalInput.fill("new geometryObject1 description");
    await fieldEditorPage.supportMultipleValuesCheckbox.check();
    await expect(fieldEditorPage.useAsTitleCheckbox).toBeHidden();
    await fieldEditorPage.validationTab.click();
    await fieldEditorPage.requiredFieldCheckbox.check();
    await fieldEditorPage.uniqueFieldCheckbox.check();
    await fieldEditorPage.defaultValueTab.click();
    await expect(fieldEditorPage.viewLinesEditor.nth(0)).toContainText(
      '{  "type": "Point",  "coordinates": [0, 0]}',
    );
  });

  await test.step("Add second default geometry and reorder", async () => {
    await fieldEditorPage.plusNewButton.click();
    await fieldEditorPage.typeInMonacoEditor(fieldEditorPage.viewLinesEditor.nth(1), point(1, 0));
    await fieldEditorPage.firstArrowDownButton.click();
    await expect(fieldEditorPage.viewLinesEditor.nth(0)).toContainText(
      '{  "type": "Point",  "coordinates": [1, 0]}',
    );
    await expect(fieldEditorPage.viewLinesEditor.nth(1)).toContainText(
      '{  "type": "Point",  "coordinates": [0, 0]}',
    );
    await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify updated field in schema", async () => {
    await expect(
      schemaPage.uniqueFieldText("new geometryObject1", "new-geometryobject1"),
    ).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify existing item shows old default value", async () => {
    await contentPage.contentText.click();
    await expect(contentPage.tableHead).toContainText("new geometryObject1");
    await contentPage.nthTableColumnButton(5).click();
    await expect(contentPage.geometryMiniMap).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Create new item with multiple geometries and reorder", async () => {
    await contentPage.newItemButton.click();
    await expect(contentPage.viewLinesEditor.nth(0)).toContainText(
      '{  "type": "Point",  "coordinates": [1, 0]}',
    );
    await expect(contentPage.viewLinesEditor.nth(1)).toContainText(
      '{  "type": "Point",  "coordinates": [0, 0]}',
    );
    await fieldEditorPage.plusNewButton.click();
    await contentPage.typeInMonacoEditor(contentPage.viewLinesEditor.nth(2), point(2, 0));
    await fieldEditorPage.arrowUpButtonByIndex(2).click();
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
  });

  await test.step("Verify multiple geometries saved in order", async () => {
    await contentPage.backButton.click();
    await contentPage.x3Button.click();
    await expect(contentPage.geometryMiniMap).toBeVisible();
    // A map can't show order, so the stored order is checked in the item's editor.
    await contentPage.openItem(contentPage.editButtonOfRowWith(contentPage.x3Button));
    await expect(contentPage.viewLinesEditor).toHaveCount(3);
    await expect(contentPage.viewLinesEditor.nth(0)).toContainText(coordinates(1, 0));
    await expect(contentPage.viewLinesEditor.nth(1)).toContainText(coordinates(2, 0));
    await expect(contentPage.viewLinesEditor.nth(2)).toContainText(coordinates(0, 0));
    await page.waitForLoadState("networkidle");
  });
});
