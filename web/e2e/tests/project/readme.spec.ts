import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

const README_HEADING = "e2e readme heading";
const README_BODY = "This is the e2e readme body.";
const README_MARKDOWN = `# ${README_HEADING}\n\n${README_BODY}\n\n- first item\n- second item`;
const UPDATED_README_MARKDOWN = `## updated readme\n\nUpdated body.`;

test.beforeEach(async ({ reearth, projectPage }) => {
  await reearth.goto("/", { waitUntil: "domcontentloaded" });
  const projectName = getId();
  await projectPage.createProject(projectName);
  await projectPage.gotoProject(projectName);
});

test.afterEach(async ({ projectPage }) => {
  await projectPage.deleteProject();
});

test("@smoke Readme can be edited, previewed and saved", async ({ page, readmePage }) => {
  await test.step("Open Readme page", async () => {
    await readmePage.gotoReadme();
    await expect(readmePage.editButton).toBeVisible();
    await expect(readmePage.editButton).toBeEnabled();
  });

  await test.step("Enter edit mode and write markdown", async () => {
    await readmePage.startEditing();
    await expect(readmePage.saveChangesButton).toBeVisible();
    await expect(readmePage.markdownTextarea).toHaveValue("");
    await readmePage.fillMarkdown(README_MARKDOWN);
  });

  await test.step("Preview renders markdown", async () => {
    await readmePage.previewTab.click();
    await expect(
      readmePage.previewPanel.getByRole("heading", { name: README_HEADING, level: 1 }),
    ).toBeVisible();
    await expect(readmePage.previewPanel.getByText(README_BODY)).toBeVisible();
    await expect(readmePage.previewPanel.getByRole("listitem")).toHaveCount(2);
  });

  await test.step("Save readme", async () => {
    await readmePage.save();
    await expect(readmePage.markdownTextarea).toBeHidden();
  });

  await test.step("Saved readme is rendered", async () => {
    await expect(
      readmePage.renderedContent.getByRole("heading", { name: README_HEADING, level: 1 }),
    ).toBeVisible();
    await expect(readmePage.renderedContent.getByText(README_BODY)).toBeVisible();
  });

  await test.step("Readme persists after reload", async () => {
    await page.reload({ waitUntil: "domcontentloaded" });
    await expect(readmePage.subtitle).toBeVisible();
    await expect(
      readmePage.renderedContent.getByRole("heading", { name: README_HEADING, level: 1 }),
    ).toBeVisible();
  });

  await test.step("Edit mode is pre-filled with saved markdown", async () => {
    await readmePage.startEditing();
    await expect(readmePage.markdownTextarea).toHaveValue(README_MARKDOWN);
  });

  await test.step("Update readme", async () => {
    await readmePage.fillMarkdown(UPDATED_README_MARKDOWN);
    await readmePage.save();
    await expect(
      readmePage.renderedContent.getByRole("heading", { name: "updated readme", level: 2 }),
    ).toBeVisible();
    await expect(readmePage.renderedContent.getByText(README_BODY)).toBeHidden();
  });
});
