// e2e/pages/workspace.page.ts
import type { SortBy } from "@reearth-cms/components/molecules/Workspace/types";
import type { Locator } from "@reearth-cms/e2e/fixtures/test";
import { DATA_TEST_ID } from "@reearth-cms/test/data";

import { BasePage } from "./base.page";

export class WorkspacePage extends BasePage {
  // Common buttons
  get okButton(): Locator {
    return this.getByRole("button", { name: "OK" });
  }

  // Header and navigation
  get header(): Locator {
    return this.locator("header");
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

  // ========== Action Methods (POM Pattern) ==========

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
