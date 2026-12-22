// e2e/pages/project.page.ts
import { expect } from "@reearth-cms/e2e/fixtures/test";
import type { Locator } from "@reearth-cms/e2e/fixtures/test";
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
    return this.getByTestId(DATA_TEST_ID.ProjectMenu__ProjectSettings);
  }
  get nameInput(): Locator {
    return this.getByTestId(DATA_TEST_ID.ProjectSettings__GeneralForm__NameInput);
  }
  get descriptionInput(): Locator {
    return this.getByTestId(DATA_TEST_ID.ProjectSettings__GeneralForm__DescriptionInput);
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

  /**
   * Returns a GraphQL client that reuses the app's own endpoint and Authorization header,
   * captured by reloading the current page. Use it to set up or clean up data without
   * driving the UI.
   */
  async graphQLClient(): Promise<
    <T>(query: string, variables: Record<string, unknown>) => Promise<T>
  > {
    const appRequest = this.page.waitForRequest(
      req =>
        req.method() === "POST" &&
        req.url().includes("/graphql") &&
        !!req.headers()["authorization"],
      { timeout: 30_000 },
    );
    await this.page.reload({ waitUntil: "domcontentloaded" });
    const captured = await appRequest;
    const endpoint = captured.url();
    const authorization = captured.headers()["authorization"];

    const gql = async <T>(query: string, variables: Record<string, unknown>): Promise<T> => {
      const resp = await this.page.request.post(endpoint, {
        data: { query, variables },
        headers: { Authorization: authorization, "Content-Type": "application/json" },
      });
      const body = await resp.json();
      if (!resp.ok() || body.errors) {
        throw new Error(`GraphQL error: ${JSON.stringify(body.errors ?? body)}`);
      }
      return body.data as T;
    };
    return gql;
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

  /** Deletes projects through the API; failures are logged, not thrown (cleanup use). */
  async deleteProjectsViaApi(projectIds: string[]): Promise<void> {
    const gql = await this.graphQLClient();
    await Promise.all(
      projectIds.map(projectId =>
        gql(
          `mutation E2EDeleteProject($projectId: ID!) {
            deleteProject(input: { projectId: $projectId }) { projectId }
          }`,
          { projectId },
        ).catch(error => console.warn(`[E2E] deleteProjectsViaApi(${projectId}) failed: ${error}`)),
      ),
    );
  }

  private async purgeProjectData(): Promise<void> {
    const projectId = this.currentProjectId();
    if (!projectId) throw new Error(`not on a project page: ${this.page.url()}`);
    const gql = await this.graphQLClient();

    const { models } = await gql<{ models: { nodes: ({ id: string } | null)[] } }>(
      `query E2EModels($projectId: ID!) {
        models(projectId: $projectId, pagination: { first: 100 }) { nodes { id } }
      }`,
      { projectId },
    );
    for (const model of models.nodes) {
      if (!model) continue;
      await gql(
        `mutation E2EDeleteModel($id: ID!) { deleteModel(input: { modelId: $id }) { modelId } }`,
        {
          id: model.id,
        },
      );
    }

    const { groups } = await gql<{ groups: ({ id: string } | null)[] }>(
      `query E2EGroups($projectId: ID!) { groups(projectId: $projectId) { id } }`,
      { projectId },
    );
    for (const group of groups) {
      if (!group) continue;
      await gql(
        `mutation E2EDeleteGroup($id: ID!) { deleteGroup(input: { groupId: $id }) { groupId } }`,
        {
          id: group.id,
        },
      );
    }
  }

  async deleteProject(): Promise<void> {
    try {
      // Close any open modals/dialogs before attempting to delete
      const modalWrap = this.page.locator(".ant-modal-wrap");
      const isModalVisible = await modalWrap
        .first()
        .isVisible({ timeout: 500 })
        .catch(() => false);

      if (isModalVisible) {
        const modalStyle = await modalWrap
          .first()
          .evaluate(el => window.getComputedStyle(el).pointerEvents)
          .catch(() => "auto");

        if (modalStyle !== "none") {
          const modalClose = this.page.locator(".ant-modal-close");
          const isCloseButtonVisible = await modalClose
            .first()
            .isVisible({ timeout: 500 })
            .catch(() => false);

          if (isCloseButtonVisible) {
            try {
              await modalClose.first().click({ timeout: 2_000 });
              await modalWrap
                .first()
                .waitFor({ state: "hidden", timeout: 2_000 })
                .catch(() => {});
            } catch {
              await this.page.keyboard.press("Escape");
              await modalWrap
                .first()
                .waitFor({ state: "hidden", timeout: 2_000 })
                .catch(() => {});
            }
          } else {
            await this.page.keyboard.press("Escape");
            await modalWrap
              .first()
              .waitFor({ state: "hidden", timeout: 2_000 })
              .catch(() => {});
          }
        }
      }

      try {
        await this.purgeProjectData();
      } catch (error) {
        console.warn(`[E2E] deleteProject purge failed: ${error}`);
      }
      await this.page.waitForLoadState("networkidle");
      await expect(this.settingsMenuItem).toBeVisible();
      await this.settingsMenuItem.click();
      await this.deleteProjectButton.click();
      await this.clickAndExpectSuccess(this.confirmDeleteProjectButton);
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
