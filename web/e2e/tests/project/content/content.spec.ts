import path from "path";
import { fileURLToPath } from "url";

import { SchemaFieldType } from "@reearth-cms/components/molecules/Schema/types";
import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";
import { t } from "@reearth-cms/e2e/support/i18n";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const TEST_IMPORT_CONTENT_JSON_PATH = path.resolve(
  __dirname,
  "../../../files/test-import-content.json",
);
const TEST_IMPORT_CONTENT_CSV_PATH = path.resolve(
  __dirname,
  "../../../files/test-import-content.csv",
);
const TEST_IMPORT_CONTENT_GEO_JSON_PATH = path.resolve(
  __dirname,
  "../../../files/test-import-content.geojson",
);

test.beforeEach(async ({ reearth, projectPage }) => {
  await reearth.goto("/", { waitUntil: "domcontentloaded" });
  const projectName = getId();
  await projectPage.createProject(projectName);
  await projectPage.gotoProject(projectName);
  await projectPage.createModelFromOverview();
});

test.afterEach(async ({ projectPage }) => {
  await projectPage.deleteProject();
});

test("@smoke Item CRUD and searching has succeeded", async ({
  page,
  contentPage,
  fieldEditorPage,
  projectPage,
  schemaPage,
}) => {
  await test.step("Create text field and navigate to content", async () => {
    await fieldEditorPage.fieldTypeButton("Text").click();
    await schemaPage.handleFieldForm("text");
    await projectPage.contentMenuItem.click();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Create new item with text value", async () => {
    await contentPage.newItemButton.click();
    await contentPage.fieldInput("text").click();
    await contentPage.fieldInput("text").fill("text");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await contentPage.backButton.click();
    await expect(contentPage.cellByText("text", true)).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Search for non-existent item", async () => {
    await contentPage.searchInput.click();
    await contentPage.searchInput.fill("no field");
    await contentPage.searchButton.click();
    await expect(contentPage.cellByText("text", true)).toBeHidden();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Clear search to show item again", async () => {
    await contentPage.searchInput.fill("");
    await contentPage.searchButton.click();
    await expect(contentPage.cellByText("text", true)).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Edit item with new text value", async () => {
    await contentPage.openItem(contentPage.cellEditButton);
    await contentPage.fieldInput("text").click();
    await expect(contentPage.fieldInput("text")).toHaveValue("text");
    await contentPage.fieldInput("text").click();
    await contentPage.fieldInput("text").fill("new text");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await contentPage.backButtonLabel.click();
    await expect(contentPage.cellByText("new text")).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Delete item", async () => {
    await contentPage.selectAllCheckbox.check();
    await contentPage.clickAndExpectSuccess(contentPage.deleteButton);
    await expect(contentPage.cellByText("new text")).toBeHidden();
    await page.waitForLoadState("networkidle");
  });
});

test("@smoke Publishing and Unpublishing item from edit page has succeeded", async ({
  page,
  contentPage,
  fieldEditorPage,
  schemaPage,
}) => {
  await test.step("Create text field and new item", async () => {
    await fieldEditorPage.fieldTypeListItem("Text").click();
    await schemaPage.handleFieldForm("text");
    await contentPage.contentTextFirst.click();
    await contentPage.newItemButton.click();
    await contentPage.fieldInput("text").click();
    await contentPage.fieldInput("text").fill("text");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await expect(contentPage.draftStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Publish item from edit page", async () => {
    await contentPage.clickAndExpectSuccess(contentPage.publishButton);
    await expect(contentPage.publishedStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify published status persists", async () => {
    await contentPage.backButtonLabel.click();
    await expect(contentPage.publishedStatus).toBeVisible();
    await contentPage.openItem(contentPage.cellEditButton);
    await expect(contentPage.publishedStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Unpublish item from edit page", async () => {
    await contentPage.ellipsisMenuButton.click();
    await contentPage.clickAndExpectSuccess(contentPage.unpublishButton);
    await expect(contentPage.draftStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify draft status persists", async () => {
    await contentPage.backButtonLabel.click();
    await expect(contentPage.draftStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });
});

test("Publishing and Unpublishing item from table has succeeded", async ({
  page,
  contentPage,
  fieldEditorPage,
  schemaPage,
}) => {
  await test.step("Create text field and new item", async () => {
    await fieldEditorPage.fieldTypeListItem("Text").click();
    await schemaPage.handleFieldForm("text");
    await contentPage.contentTextFirst.click();
    await contentPage.newItemButton.click();
    await contentPage.fieldInput("text").click();
    await contentPage.fieldInput("text").fill("text");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await expect(contentPage.draftStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Navigate to table and verify draft status", async () => {
    await contentPage.backButtonLabel.click();
    await expect(contentPage.draftStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Publish item from table", async () => {
    await contentPage.selectAllCheckbox.check();
    await contentPage.publishFromTableButton.click();
    await contentPage.clickAndExpectSuccess(contentPage.yesButton);
    await expect(contentPage.publishedStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Unpublish item from table", async () => {
    await contentPage.clickAndExpectSuccess(contentPage.unpublishButton);
    await expect(contentPage.draftStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify draft status in edit page", async () => {
    await contentPage.openItem(contentPage.cellEditButton);
    await expect(contentPage.draftStatus).toBeVisible();
    await page.waitForLoadState("networkidle");
  });
});

test("Showing item title has succeeded", async ({
  page,
  contentPage,
  fieldEditorPage,
  schemaPage,
}) => {
  await test.step("Create text field and new item", async () => {
    await fieldEditorPage.fieldTypeListItem("Text").click();
    await schemaPage.handleFieldForm("text");
    await contentPage.contentText.click();
    await contentPage.newItemButton.click();
    await expect(contentPage.titleByText("e2e model name", true)).toBeVisible();
    await contentPage.fieldInput("text").click();
    await contentPage.fieldInput("text").fill("text");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    const itemId = contentPage.getCurrentItemId();
    await expect(contentPage.titleByText(`e2e model name / ${itemId}`, true)).toBeVisible();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Configure field to use as title with default value", async () => {
    await schemaPage.schemaText.click();
    await fieldEditorPage.ellipsisMenuButton.click();
    await fieldEditorPage.useAsTitleCheckbox.check();
    await fieldEditorPage.defaultValueTab.click();
    await fieldEditorPage.setDefaultValueInput.click();
    await fieldEditorPage.defaultValueTextInput.fill("default text");
    await contentPage.clickAndExpectSuccess(fieldEditorPage.okButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify title shows field value", async () => {
    await contentPage.contentText.click();
    await contentPage.openItem(contentPage.cellEditButton);
    await expect(contentPage.titleByText(`e2e model name / text`, true)).toBeVisible();
    await contentPage.backButtonLabel.click();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Verify title shows default value for new item", async () => {
    await contentPage.newItemButton.click();
    await expect(contentPage.titleByText("e2e model name", true)).toBeVisible();
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await expect(contentPage.titleByText(`e2e model name / default text`, true)).toBeVisible();
    await page.waitForLoadState("networkidle");
  });
});

test("@smoke Comment CRUD on Content page has succeeded", async ({
  page,
  contentPage,
  fieldEditorPage,
  schemaPage,
}) => {
  await test.step("Create text field and new item", async () => {
    await fieldEditorPage.fieldTypeListItem("Text").click();
    await schemaPage.handleFieldForm("text");
    await contentPage.contentText.click();
    await contentPage.newItemButton.click();
    await contentPage.fieldInput("text").click();
    await contentPage.fieldInput("text").fill("text");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await contentPage.backButtonLabel.click();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Open comments panel", async () => {
    await contentPage.commentsCountButton("0").click();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Create comment", async () => {
    await contentPage.createComment("comment");
    await page.waitForLoadState("networkidle");
  });

  await test.step("Update comment", async () => {
    await contentPage.updateComment("comment", "new comment");
    await page.waitForLoadState("networkidle");
  });

  await test.step("Delete comment", async () => {
    await contentPage.deleteComment();
    await page.waitForLoadState("networkidle");
  });
});

test("Comment CRUD on edit page has succeeded", async ({
  page,
  contentPage,
  fieldEditorPage,
  schemaPage,
}) => {
  await test.step("Create text field and new item", async () => {
    await fieldEditorPage.fieldTypeListItem("Text").click();
    await schemaPage.handleFieldForm("text");
    await contentPage.contentText.click();
    await contentPage.newItemButton.click();
    await contentPage.fieldInput("text").click();
    await contentPage.fieldInput("text").fill("text");
    await contentPage.clickAndExpectSuccess(contentPage.saveButton);
    await page.waitForLoadState("networkidle");
  });

  await test.step("Open comments panel", async () => {
    await contentPage.commentButton.click();
    await page.waitForLoadState("networkidle");
  });

  await test.step("Create comment", async () => {
    await contentPage.createComment("comment");
    await page.waitForLoadState("networkidle");
  });

  await test.step("Update comment", async () => {
    await contentPage.updateComment("comment", "new comment");
    await page.waitForLoadState("networkidle");
  });

  await test.step("Delete comment", async () => {
    await contentPage.deleteComment();
    await page.waitForLoadState("networkidle");
  });
});

test.describe("Import content", () => {
  [
    { path: TEST_IMPORT_CONTENT_JSON_PATH, type: "JSON" },
    { path: TEST_IMPORT_CONTENT_CSV_PATH, type: "CSV" },
  ].forEach(({ path, type }) => {
    test(`@smoke Pass Case: Import content with matching schema succeeds with ${type}`, async ({
      contentPage,
      fieldEditorPage,
      projectPage,
    }) => {
      await test.step("Create text field matching template schema", async () => {
        await fieldEditorPage.createField(SchemaFieldType.Text, "text-field-key");
        await projectPage.contentMenuItem.click();
      });

      await test.step("Open import modal and upload JSON file", async () => {
        await contentPage.openImportContentModal();
        await contentPage.uploadImportFile(path);
      });

      await test.step("Verify import job is created and modal closes", async () => {
        await expect(contentPage.importContentModal).toBeHidden();
        // The import runs as a job on the server; on the shared test environment it has taken
        // over 30s.
        await expect(async () => {
          await contentPage.tableReloadIcon.click();
          await expect(contentPage.cellByText("text111")).toBeVisible();
        }).toPass({ timeout: 60_000 });
      });
    });
  });

  test("@smoke Pass Case: Import content with matching schema succeeds with GeoJSON", async ({
    contentPage,
    fieldEditorPage,
    projectPage,
  }) => {
    await test.step("Create geometry object field matching template schema", async () => {
      // TODO: need refactor
      await fieldEditorPage.selectFieldType(SchemaFieldType.GeometryObject);
      await fieldEditorPage.displayNameInput.click();
      await fieldEditorPage.displayNameInput.fill("location");
      await fieldEditorPage.settingsDescriptionInput.click();
      await fieldEditorPage.pointCheckbox.check();
      await fieldEditorPage.clickAndExpectSuccess(fieldEditorPage.okButton);

      await fieldEditorPage.createField(SchemaFieldType.Text, "title");

      await projectPage.contentMenuItem.click();
    });

    await test.step("Open import modal and upload GeoJSON file", async () => {
      await contentPage.openImportContentModal();
      await contentPage.uploadImportFile(TEST_IMPORT_CONTENT_GEO_JSON_PATH);
    });

    await test.step("Verify import job is created and modal closes", async () => {
      await expect(contentPage.importContentModal).toBeHidden();
      await expect(contentPage.tableReloadIcon).toBeVisible();
      await contentPage.tableReloadIcon.click();
      await expect(contentPage.tableContentFieldPopoverIcon).toBeVisible();
      await contentPage.tableContentFieldPopoverIcon.click();
      await expect(contentPage.tableContentFieldPopoverContent).toBeVisible();
      await expect(contentPage.tableContentFieldPopoverContent).toHaveText(
        '{"coordinates":[25.105497,121.597366],"type":"Point"}',
      );
    });
  });

  [
    { path: TEST_IMPORT_CONTENT_JSON_PATH, type: "JSON" },
    { path: TEST_IMPORT_CONTENT_CSV_PATH, type: "CSV" },
  ].forEach(({ path, type }) => {
    test(`Fail Case: Import content with ${type} file shows schema mismatch warning`, async ({
      contentPage,
      fieldEditorPage,
      projectPage,
    }) => {
      await test.step("Create text field with different key than template", async () => {
        await fieldEditorPage.createField(
          SchemaFieldType.Text,
          "text-field-key",
          "text-field-key",
          "",
          true,
          false,
        );

        await fieldEditorPage.createField(
          SchemaFieldType.Number,
          "number-field-key",
          "number-field-key",
          "",
          true,
          false,
        );

        await projectPage.contentMenuItem.click();
      });

      await test.step("Open import modal and upload JSON file", async () => {
        await contentPage.openImportContentModal();
        await contentPage.uploadImportFile(path);
      });

      await test.step("Verify error log is displayed", async () => {
        await expect(contentPage.importContentErrorWrapper).toBeVisible();
        await expect(contentPage.importContentErrorWrapper).toContainText(t("Validation errors"));
        await expect(contentPage.importContentGoBackButton).toBeVisible();
      });
    });
  });

  test("Fail Case: Import content with GeoJSON file shows schema mismatch warning", async ({
    contentPage,
    fieldEditorPage,
    projectPage,
  }) => {
    await test.step("Create text field with different key than template", async () => {
      await fieldEditorPage.createField(
        SchemaFieldType.Text,
        "title-1",
        "title-1",
        "",
        true,
        false,
      );

      // TODO: refactor this
      await fieldEditorPage.selectFieldType(SchemaFieldType.GeometryObject);
      await fieldEditorPage.displayNameInput.click();
      await fieldEditorPage.displayNameInput.fill("location");
      await fieldEditorPage.settingsDescriptionInput.click();
      await fieldEditorPage.pointCheckbox.check();
      await fieldEditorPage.okButton.click();

      await projectPage.contentMenuItem.click();
    });

    await test.step("Open import modal and upload GeoJSON file", async () => {
      await contentPage.openImportContentModal();
      await contentPage.uploadImportFile(TEST_IMPORT_CONTENT_GEO_JSON_PATH);
    });

    await test.step("Verify error log is displayed", async () => {
      await expect(contentPage.importContentErrorWrapper).toBeVisible();
      await expect(contentPage.importContentErrorWrapper).toContainText(t("Validation errors"));
    });
  });

  test("Fail Case: Import content shows no matching fields error when schema completely mismatches", async ({
    contentPage,
    fieldEditorPage,
    projectPage,
  }) => {
    await test.step("Create field with unique key not in any template", async () => {
      await fieldEditorPage.createField(
        SchemaFieldType.Text,
        "text-field-key-1",
        "text-field-key-1",
        "",
        true,
        false,
      );

      await fieldEditorPage.createField(
        SchemaFieldType.Number,
        "number-field-key-1",
        "number-field-key-1",
        "",
        true,
        false,
      );

      await projectPage.contentMenuItem.click();
    });

    await test.step("Open import modal and upload JSON file", async () => {
      await contentPage.openImportContentModal();
      await contentPage.uploadImportFile(TEST_IMPORT_CONTENT_JSON_PATH);
    });

    await test.step("Verify error log is displayed for no matching fields", async () => {
      await expect(contentPage.importContentErrorWrapper).toBeVisible();
      await expect(contentPage.importContentErrorWrapper).toContainText(t("Validation errors"));
    });
  });
});
