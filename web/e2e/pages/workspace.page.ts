// e2e/pages/workspace.page.ts
import type { SortBy } from "@reearth-cms/components/molecules/Workspace/types";
import { expect } from "@reearth-cms/e2e/fixtures/test";
import type { Locator } from "@reearth-cms/e2e/fixtures/test";
import { deleteWorkspace as deleteWorkspaceViaApi } from "@reearth-cms/e2e/helpers/api.helper";
import { DATA_TEST_ID } from "@reearth-cms/test/data";

import { BasePage } from "./base.page";

export class WorkspacePage extends BasePage {
  // Workspace creation
  get createWorkspaceButton(): Locator {
    return this.getByRole("button", { name: "Create a Workspace" });
  }
  get workspaceNameInput(): Locator {
    return this.getByLabel("Workspace name");
  }
  get createWorkspaceTabButton(): Locator {
    return this.getByText("Create Workspace");
  }

  // Workspace settings
  get workspaceSettingsButton(): Locator {
    return this.getByText("Workspace Settings", { exact: true });
  }
  get workspaceNameSettingsInput(): Locator {
    return this.getByLabel("Workspace Name");
  }
  get saveChangesButton(): Locator {
    return this.getByRole("button", { name: "Save Changes" });
  }
  get removeWorkspaceButton(): Locator {
    return this.getByRole("button", { name: "Remove Workspace" });
  }

  // Common buttons
  get okButton(): Locator {
    return this.getByRole("button", { name: "OK" });
  }

  // Header and navigation
  get header(): Locator {
    return this.locator("header");
  }
  get firstWorkspaceLink(): Locator {
    return this.locator("a").first();
  }

  // Project management from workspace level
  get newProjectButtonLast(): Locator {
    return this.getByRole("button", { name: "plus New Project" }).last();
  }
  get projectNameInput(): Locator {
    return this.getByLabel("Project name");
  }
  get projectDescriptionInput(): Locator {
    return this.getByLabel("Project description");
  }
  get searchProjectsInput(): Locator {
    return this.getByPlaceholder("search projects");
  }
  get searchButton(): Locator {
    return this.getByRole("button", { name: "search" });
  }
  get clearSearchButton(): Locator {
    return this.getByRole("button", { name: "close-circle" });
  }
  get banner(): Locator {
    return this.getByRole("banner");
  }

  async allProjectCards(): Promise<Locator[]> {
    return await this.locator(".ant-card").all();
  }

  get projectSelectSort(): Locator {
    return this.getByTestId(DATA_TEST_ID.WorkspaceHeader__ProjectSortSelect);
  }

  get projectSelectDefaultSort(): Locator {
    return this.projectSelectSort.getByTitle("Last Modified");
  }

  paginationEl(page: number): Locator {
    return this.getByTitle(page.toString(), { exact: true });
  }

  private get paginationJumpEl(): Locator {
    return this.getByRole("textbox", { name: "Page" });
  }

  async getVisibleProjects(): Promise<string[]> {
    const projectCards = await this.allProjectCards();
    const projectNames: string[] = [];

    for await (const project of projectCards) {
      const projectName = await project.locator("span").first().textContent();
      if (projectName) projectNames.push(projectName);
    }

    return projectNames;
  }

  // Dynamic project card locators
  projectCardByName(projectName: string): Locator {
    return this.locator(".ant-card").filter({ hasText: projectName }).first();
  }
  projectTextByName(projectName: string, exact = false): Locator {
    return this.getByText(projectName, { exact });
  }

  // Dynamic workspace text locators
  workspaceTextByName(workspaceName: string): Locator {
    return this.getByText(workspaceName);
  }

  // ========== Action Methods (POM Pattern) ==========

  /**
   * Creates a workspace through the UI and waits until the app has switched to it.
   * Returns the new workspace's id.
   */
  async createWorkspace(name: string): Promise<string> {
    const previousWorkspaceId = this.workspaceIdFromUrl();
    await this.getByRole("button", { name: "Create a Workspace" }).click();
    await this.getByLabel("Workspace name").click();
    await this.getByLabel("Workspace name").fill(name);
    await this.clickAndExpectSuccess(this.getByRole("button", { name: "OK" }));
    // The app navigates to the new workspace only after the success notification. Wait for it,
    // so that later steps reading the workspace from the URL do not get the previous one.
    await expect
      .poll(() => {
        const workspaceId = this.workspaceIdFromUrl();
        return !!workspaceId && workspaceId !== previousWorkspaceId;
      })
      .toBe(true);
    return this.workspaceIdFromUrl() as string;
  }

  private workspaceIdFromUrl(): string | undefined {
    return this.url().match(/\/workspace\/([^/?#]+)/)?.[1];
  }

  /**
   * Deletes a workspace and everything in it through the API. Unlike the UI flow, this works
   * from any page and does not leave the test stuck on a dialog when a step fails.
   */
  async deleteWorkspaceViaApi(workspaceId: string): Promise<void> {
    await deleteWorkspaceViaApi(await this.graphQLClient(), workspaceId);
  }

  async deleteWorkspace(): Promise<void> {
    await this.getByText("Workspace Settings", { exact: true }).click();
    await this.getByRole("button", { name: "Remove Workspace" }).click();

    const [response] = await Promise.all([
      this.page.waitForResponse(
        resp =>
          resp.url().includes("/graphql") &&
          resp.request().method() === "POST" &&
          (resp.request().postData() ?? "").includes("deleteWorkspace"),
        { timeout: 60_000 },
      ),
      this.getByRole("button", { name: "OK" }).click(),
    ]);
    const body = await response.json();
    if (!response.ok() || body.errors?.length) {
      throw new Error(`deleteWorkspace failed: ${JSON.stringify(body.errors ?? body)}`);
    }
    await expect(this.getByRole("button", { name: "Remove Workspace" })).toBeHidden();
  }

  async clickPagination(page: number): Promise<void> {
    const pageEl = this.paginationEl(page);
    await pageEl.click();
  }

  async jumpToPage(page: number): Promise<void> {
    const jumpPageInputEl = this.paginationJumpEl;
    await jumpPageInputEl.fill(page.toString());
    await this.keypress("Enter");
  }

  async selectSortOption(option: SortBy): Promise<void> {
    await this.projectSelectSort.click();
    const lastModifiedOptionEl = this.getByTestId(`workspace-header-project-sort-option-${option}`);
    await lastModifiedOptionEl.click();
  }
}
