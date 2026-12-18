import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

const MIT_LABEL = "MIT License";
const MIT_SNIPPET = "Permission is hereby granted, free of charge";
const APACHE_LABEL = "Apache License 2.0";
const APACHE_SNIPPET = "TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION";
const CUSTOM_LICENSE_HEADING = "e2e custom license";
const CUSTOM_LICENSE_MARKDOWN = `# ${CUSTOM_LICENSE_HEADING}\n\nAll rights reserved.`;

test.describe("License page", () => {
  test.beforeEach(async ({ api, projectPage }) => {
    const project = await api.setupProject();
    await projectPage.open(project);
  });

  test("License can be set from a template and saved", async ({ page, licensePage }) => {
    await test.step("Open License page", async () => {
      await licensePage.gotoLicense();
      await expect(licensePage.editButton).toBeEnabled();
    });

    await test.step("Choose MIT license template", async () => {
      await licensePage.startEditing();
      await expect(licensePage.chooseLicenseTemplateButton).toBeVisible();
      await licensePage.chooseLicenseTemplate(MIT_LABEL);
      await expect(licensePage.markdownTextarea).toHaveValue(new RegExp(`^${MIT_LABEL}`));
      await expect(licensePage.markdownTextarea).toHaveValue(new RegExp(MIT_SNIPPET));
    });

    await test.step("Preview shows the template", async () => {
      await licensePage.previewTab.click();
      await expect(licensePage.previewPanel).toContainText(MIT_SNIPPET);
    });

    await test.step("Save license", async () => {
      await licensePage.save();
      await expect(licensePage.markdownTextarea).toBeHidden();
      await expect(licensePage.renderedContent).toContainText(MIT_SNIPPET);
    });

    await test.step("License persists after reload", async () => {
      await page.reload({ waitUntil: "domcontentloaded" });
      await expect(licensePage.subtitle).toBeVisible();
      await expect(licensePage.renderedContent).toContainText(MIT_SNIPPET);
    });

    await test.step("Switching template replaces the content", async () => {
      await licensePage.startEditing();
      await expect(licensePage.markdownTextarea).toHaveValue(new RegExp(MIT_SNIPPET));
      await licensePage.chooseLicenseTemplate(APACHE_LABEL);
      await expect(licensePage.markdownTextarea).toHaveValue(new RegExp(APACHE_SNIPPET));
      await expect(licensePage.markdownTextarea).not.toHaveValue(new RegExp(MIT_SNIPPET));
      await licensePage.save();
      await expect(licensePage.renderedContent).toContainText(APACHE_SNIPPET);
    });
  });

  test("Custom license markdown can be saved", async ({ licensePage }) => {
    await licensePage.gotoLicense();
    await licensePage.startEditing();
    await licensePage.fillMarkdown(CUSTOM_LICENSE_MARKDOWN);
    await licensePage.save();
    await expect(
      licensePage.renderedContent.getByRole("heading", {
        name: CUSTOM_LICENSE_HEADING,
        level: 1,
      }),
    ).toBeVisible();
    await expect(licensePage.renderedContent.getByText("All rights reserved.")).toBeVisible();
  });
});

test.describe("License on project creation", () => {
  test.afterEach(async ({ projectPage }) => {
    await projectPage.deleteProject();
  });

  test("License selected on project creation is shown on License page", async ({
    api,
    reearth,
    projectPage,
    licensePage,
  }) => {
    const projectName = getId();

    await test.step("Create project with Apache license", async () => {
      // This test needs the creation dialog, so only the workspace comes from the API.
      const workspaceId = await api.setupWorkspace();
      await reearth.goto(`/workspace/${workspaceId}`, { waitUntil: "domcontentloaded" });
      await projectPage.createProject(projectName, { license: APACHE_LABEL });
      await projectPage.gotoProject(projectName);
    });

    await test.step("License page shows the selected license", async () => {
      await licensePage.gotoLicense();
      await expect(licensePage.renderedContent).toContainText(APACHE_SNIPPET);
    });

    await test.step("Edit mode is pre-filled with the selected license", async () => {
      await licensePage.startEditing();
      await expect(licensePage.markdownTextarea).toHaveValue(new RegExp(APACHE_SNIPPET));
    });
  });
});
