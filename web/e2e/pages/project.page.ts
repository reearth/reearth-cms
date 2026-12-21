// e2e/pages/project.page.ts
import { expect } from "@reearth-cms/e2e/fixtures/test";
import type { Locator } from "@reearth-cms/e2e/fixtures/test";
import { deleteProject as deleteProjectViaApi } from "@reearth-cms/e2e/helpers/api.helper";
import { waitForGraphQLIdle } from "@reearth-cms/e2e/helpers/graphql.helper";
import { DATA_TEST_ID } from "@reearth-cms/test/data";

import { BasePage } from "./base.page";

export class ProjectPage extends BasePage {
  readonly modelName = "e2e model name";
  // Navigation menu items
  get schemaMenuItem(): Locator {
    return this.getByRole("menuitem", { name: "Schema" });
  }
  get contentMenuItem(): Locator {
    return this.getByRole("menuitem", { name: "Content" });
  }
  get assetMenuItem(): Locator {
    return this.getByRole("menuitem", { name: "Asset" });
  }

  // Common buttons
  get okButton(): Locator {
    return this.getByRole("button", { name: "OK" });
  }

  // Overview page - Model management
  get noModelsYetText(): Locator {
    return this.getByText("No Models yet");
  }
  get newModelButtonFirst(): Locator {
    return this.getByRole("button", { name: "plus New Model" }).first();
  }
  get newModelButtonLast(): Locator {
    return this.getByRole("button", { name: "plus New Model" }).last();
  }
  get newModelLabelText(): Locator {
    return this.getByLabel("New Model").getByText("New Model");
  }
  get modelDescriptionInput(): Locator {
    return this.getByLabel("Model description");
  }
  get modelNameInput(): Locator {
    return this.getByLabel("Model name");
  }
  get modelKeyInput(): Locator {
    return this.getByLabel("Model key");
  }
  get modelsMenuItem(): Locator {
    return this.getByText("Models").first();
  }

  // ModelCard action icons (dropdown triggers)
  get modelFileOperationIcon(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__FileOperationIcon);
  }
  get modelMiscIcon(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__MiscIcon);
  }

  // ModelCard > Misc dropdown menu items
  get modelMiscEdit(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__MiscEdit);
  }
  get modelMiscDelete(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__MiscDelete);
  }

  // ModelCard > File Operation > Export menu items
  get modelFileOperationExport(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__FileOperationExport);
  }
  get exportSchemaText(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__FileOperationExportSchema);
  }
  get exportContentSubmenu(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__FileOperationExportContent);
  }
  get exportContentJSONText(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__FileOperationExportContentJSON);
  }
  get exportContentCSVText(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__FileOperationExportContentCSV);
  }
  get exportContentGeoJSONText(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__FileOperationExportContentGeoJSON);
  }

  // ModelCard > File Operation > Import menu items
  get modelFileOperationImport(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__FileOperationImport);
  }
  get importSchemaText(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__MiscImportSchema);
  }
  get importContentText(): Locator {
    return this.getByTestId(DATA_TEST_ID.ModelCard__MiscImportContent);
  }
  get deleteModelButton(): Locator {
    return this.getByRole("button", { name: "Delete Model" });
  }
  get rootElement(): Locator {
    return this.locator("#root");
  }
  get dialogNewModelText(): Locator {
    return this.getByRole("dialog").getByText("New Model");
  }

  // Export notification locators
  get csvExportWarningText(): Locator {
    return this.getByText("CSV export only supports simple fields");
  }
  get csvExportRelationsWarningText(): Locator {
    return this.getByText("Relations, arrays, objects, and geometry fields are not included.");
  }
  get exportCSVButton(): Locator {
    return this.getByRole("button", { name: "Export as CSV" });
  }
  get cancelButton(): Locator {
    return this.getByRole("button", { name: "Cancel" });
  }
  get cannotExportGeoJSONText(): Locator {
    return this.getByText("Cannot export GeoJSON");
  }
  get noGeometryFieldText(): Locator {
    return this.getByText(
      "No Geometry field was found in this model, so GeoJSON export is not available.",
    );
  }
  get multipleGeometryFieldsText(): Locator {
    return this.getByText("Multiple Geometry fields detected");
  }
  get multipleGeometryWarningText(): Locator {
    return this.getByText("This model has multiple Geometry fields.");
  }
  get geoJSONSingleFieldWarningText(): Locator {
    return this.getByText("GeoJSON format supports only one geometry field.");
  }
  get exportAnywayButton(): Locator {
    return this.getByRole("button", { name: "Export Anyway" });
  }

  // Dynamic locators for model-specific content
  modelTitleByName(name: string): Locator {
    return this.getByTitle(name);
  }
  modelKeyTextByKey(key: string): Locator {
    return this.getByText(`#${key}`);
  }
  modelMenuItemByName(name: string): Locator {
    return this.getByRole("menuitem", { name }).locator("span");
  }

  // Simple model menu item for clicking
  modelMenuItemClick(name: string): Locator {
    return this.getByRole("menuitem", { name });
  }

  // Project Settings page locators
  get deleteProjectButton(): Locator {
    return this.getByTestId(DATA_TEST_ID.ProjectSettings__DangerZone__DeleteProjectButton);
  }
  get confirmDeleteProjectButton(): Locator {
    return this.getByTestId(DATA_TEST_ID.ProjectSettings__DangerZone__ConfirmDeleteProjectButton);
  }
  get settingsMenuItem(): Locator {
    return this.getByText("Settings").first();
  }
  get nameInput(): Locator {
    return this.getByLabel("Name");
  }
  get descriptionInput(): Locator {
    return this.getByLabel("Description");
  }
  get formSaveChangesButton(): Locator {
    return this.locator("form").getByRole("button", { name: "Save changes" });
  }
  get saveChangesButtonSecond(): Locator {
    return this.getByRole("button", { name: "Save changes" }).nth(1);
  }
  get ownerSwitch(): Locator {
    return this.getByRole("row", { name: "Owner" }).getByRole("switch");
  }
  get banner(): Locator {
    return this.getByRole("banner");
  }

  // Dynamic project settings locators
  projectSettingsHeading(projectName: string): Locator {
    return this.getByRole("heading", { name: `Project Settings / ${projectName}` });
  }

  // Accessibility page locators
  get publicApiMenuItem(): Locator {
    return this.getByText("Public API");
  }
  get publicApiHeadingFirst(): Locator {
    return this.getByText("Public API").first();
  }
  get apiKeyText(): Locator {
    return this.getByText("API Key").first();
  }
  get newKeyButton(): Locator {
    return this.getByRole("button", { name: "New Key" });
  }
  get changeProjectVisibilityButton(): Locator {
    return this.getByRole("button", { name: "Change project visibility" });
  }

  // ========== ModelCard Action Methods ==========

  async openModelEditModal(): Promise<void> {
    await this.modelMiscIcon.click();
    await this.modelMiscEdit.click();
  }

  async openModelDeleteModal(): Promise<void> {
    await this.modelMiscIcon.click();
    await this.modelMiscDelete.click();
    await this.getByRole("button", { name: "Delete model" }).click();
  }

  async clickExportSchema(): Promise<void> {
    await this.modelFileOperationIcon.click();
    await this.modelFileOperationExport.click();
    await this.exportSchemaText.click();
  }

  async clickExportContentJSON(): Promise<void> {
    await this.modelFileOperationIcon.click();
    await this.modelFileOperationExport.click();
    await this.exportContentSubmenu.click();
    await this.exportContentJSONText.click();
  }

  async clickExportContentCSV(): Promise<void> {
    await this.modelFileOperationIcon.click();
    await this.modelFileOperationExport.click();
    await this.exportContentSubmenu.click();
    await this.exportContentCSVText.click();
  }

  async clickExportContentGeoJSON(): Promise<void> {
    await this.modelFileOperationIcon.click();
    await this.modelFileOperationExport.click();
    await this.exportContentSubmenu.click();
    await this.exportContentGeoJSONText.click();
  }

  async clickImportSchema(): Promise<void> {
    await this.modelFileOperationIcon.click();
    await this.modelFileOperationImport.click();
    await this.importSchemaText.click();
  }

  async clickImportContent(): Promise<void> {
    await this.modelFileOperationIcon.click();
    await this.modelFileOperationImport.click();
    await this.importContentText.click();
  }

  // ========== Action Methods (POM Pattern) ==========

  async createProject(name: string, options?: { license?: string }): Promise<void> {
    const newProjectButton = this.getByRole("button", { name: "plus New Project" }).first();
    await expect(newProjectButton).toBeVisible();
    await newProjectButton.click();
    await expect(this.getByRole("dialog")).toBeVisible();
    await this.getByRole("dialog").locator("#name").fill(name);
    if (options?.license) {
      await this.selectProjectLicense(options.license);
    }
    await expect(this.getByRole("button", { name: "OK" })).toBeEnabled({ timeout: 10_000 });
    await this.clickAndExpectSuccess(this.getByRole("button", { name: "OK" }));
  }

  /** Selects a license in the project creation modal by its option label. */
  async selectProjectLicense(label: string): Promise<void> {
    await this.getByRole("dialog").getByLabel("Project license").click();
    await expect(
      this.locator(".ant-select-dropdown .ant-select-item-option").first(),
    ).toBeVisible();
    // The option list is virtualized: options outside the viewport are not rendered,
    // so move the active option down with the keyboard until the target is rendered.
    const option = this.locator(".ant-select-item-option").filter({ hasText: label });
    for (let i = 0; i < 20 && !(await option.isVisible()); i++) {
      await this.keypress("ArrowDown");
    }
    await option.click();
    await expect(this.getByRole("dialog").locator(".ant-select-selection-item")).toHaveText(label);
  }

  async gotoProject(name: string): Promise<void> {
    const projectLink = this.getByText(name, { exact: true });
    await expect(projectLink).toBeVisible();
    await projectLink.click();
    const projectName = this.locator(".ant-layout-header p").nth(2);
    await expect(projectName).toHaveText(name);
  }

  /** The id of the project in the current URL (`/workspace/:workspaceId/project/:projectId/...`). */
  currentProjectId(): string | undefined {
    return this.page.url().match(/\/project\/([^/?#]+)/)?.[1];
  }

  /** The id of the workspace in the current URL (`/workspace/:workspaceId/...`). */
  async currentWorkspaceId(): Promise<string> {
    await expect(this.page).toHaveURL(/\/workspace\/[^/?#]+/);
    const workspaceId = this.page.url().match(/\/workspace\/([^/?#]+)/)?.[1];
    if (!workspaceId) throw new Error(`not on a workspace page: ${this.page.url()}`);
    return workspaceId;
  }

  /**
   * Test setup: creates a project, and with `withModel` a model, through the API and opens it.
   * Replaces the UI steps createProject → gotoProject (→ createModelFromOverview) and ends where
   * they did: on the project's overview, or with a model, on the model's schema page. The model
   * gets the name and key the New Model dialog would give it ("e2e model name").
   * Creating projects and models through the UI is covered by project.spec.ts and overview.spec.ts.
   */
  async setUpProject(
    name: string,
    { withModel = false }: { withModel?: boolean } = {},
  ): Promise<{ workspaceId: string; projectId: string; modelId?: string }> {
    const workspaceId = await this.currentWorkspaceId();
    const gql = await this.graphQLClient();
    // A unique alias: a deleted project's alias stays taken, so reusing one fails.
    const alias = `e2e-${name.toLowerCase().replace(/[^a-z0-9]+/g, "-")}-${Date.now().toString(36)}`;
    const { createProject } = await gql<{ createProject: { project: { id: string } } }>(
      `mutation E2ESetUpProject($workspaceId: ID!, $name: String!, $alias: String!) {
        createProject(input: {
          workspaceId: $workspaceId, name: $name, alias: $alias, description: "", visibility: PUBLIC
        }) { project { id } }
      }`,
      { workspaceId, name, alias: alias.slice(0, 32) },
    );
    const projectId = createProject.project.id;

    let modelId: string | undefined;
    if (withModel) {
      const { createModel } = await gql<{ createModel: { model: { id: string } } }>(
        `mutation E2ESetUpModel($projectId: ID!) {
          createModel(input: {
            projectId: $projectId, name: "e2e model name", key: "e2e-model-name", description: ""
          }) { model { id } }
        }`,
        { projectId },
      );
      modelId = createModel.model.id;
    }

    const projectPath = `/workspace/${workspaceId}/project/${projectId}`;
    await this.page.goto(modelId ? `${projectPath}/schema/${modelId}` : projectPath, {
      waitUntil: "domcontentloaded",
    });
    await expect(this.locator(".ant-layout-header p").nth(2)).toHaveText(name);
    if (modelId) {
      // The field type buttons are clickable before the model has loaded, and a click then does
      // nothing. Wait for the model's key and for the page's GraphQL requests to settle.
      await expect(this.getByText("#e2e-model-name", { exact: true })).toBeVisible();
      await waitForGraphQLIdle(this.page);
    }
    return { workspaceId, projectId, modelId };
  }

  /** Creates projects through the API, in order, and returns their ids. */
  async createProjectsViaApi(
    workspaceId: string,
    projects: { name: string; alias: string }[],
  ): Promise<string[]> {
    const gql = await this.graphQLClient();
    const ids: string[] = [];
    // Sequential on purpose: tests rely on the creation order (createdAt).
    for (const { name, alias } of projects) {
      const { createProject } = await gql<{ createProject: { project: { id: string } } }>(
        `mutation E2ECreateProject($workspaceId: ID!, $name: String!, $alias: String!) {
          createProject(input: { workspaceId: $workspaceId, name: $name, description: "", alias: $alias }) {
            project { id }
          }
        }`,
        { workspaceId, name, alias },
      );
      ids.push(createProject.project.id);
    }
    return ids;
  }

  async renameProjectViaApi(projectId: string, name: string): Promise<void> {
    const gql = await this.graphQLClient();
    await gql(
      `mutation E2EUpdateProject($projectId: ID!, $name: String!) {
        updateProject(input: { projectId: $projectId, name: $name }) { project { id } }
      }`,
      { projectId, name },
    );
  }

  /**
   * Deletes projects (with their models and groups) through the API.
   * Failures are logged, not thrown, because this is used for cleanup.
   */
  async deleteProjectsViaApi(projectIds: string[]): Promise<void> {
    const gql = await this.graphQLClient();
    await Promise.all(
      projectIds.map(projectId =>
        deleteProjectViaApi(gql, projectId).catch(error =>
          console.warn(`[E2E] deleteProjectsViaApi(${projectId}) failed: ${error}`),
        ),
      ),
    );
  }

  /**
   * Deletes the project the page is on, with its models and groups, through the API.
   * Used for cleanup, so failures are logged rather than thrown. Going through the API means an
   * open dialog or a busy page cannot block it, as it could the old click-through-settings flow.
   * Ends on the workspace's project list, as the UI flow did. The "Delete project" test in
   * project.spec.ts covers deleting a project through the UI.
   */
  async deleteProject(): Promise<void> {
    const projectId = this.currentProjectId();
    if (!projectId) {
      console.warn(
        `[E2E] deleteProject cleanup skipped: not on a project page: ${this.page.url()}`,
      );
      return;
    }
    const workspaceId = this.page.url().match(/\/workspace\/([^/?#]+)/)?.[1];
    try {
      await deleteProjectViaApi(await this.graphQLClient(), projectId);
      // End on the workspace's project list, where the UI flow used to leave the page.
      if (workspaceId) {
        await this.page.goto(`/workspace/${workspaceId}`, { waitUntil: "domcontentloaded" });
      }
    } catch (error) {
      console.warn(`[E2E] deleteProject cleanup failed: ${error}`);
    }
  }

  async createModelFromOverview(name = "e2e model name", key?: string): Promise<void> {
    await this.getByRole("button", { name: "plus New Model" }).first().click();
    await expect(this.getByLabel("Model name")).toBeVisible();
    await this.getByLabel("Model name").fill(name);
    await expect(this.getByLabel("Model name")).toHaveValue(name);
    if (key) {
      await this.getByLabel("Model key").fill(key);
    }
    await expect(this.getByRole("button", { name: "OK" })).toBeEnabled({ timeout: 10_000 });
    await this.clickAndExpectSuccess(this.getByRole("button", { name: "OK" }));
  }

  projectCardDescription(description: string): Locator {
    return this.locator(".ant-card").getByText(description);
  }
}
