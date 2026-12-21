import { expect, test } from "@reearth-cms/e2e/fixtures/test";
import type { Browser, TestInfo } from "@reearth-cms/e2e/fixtures/test";
import { getId, getMultipleProjects } from "@reearth-cms/e2e/helpers/mock.helper";
import { ProjectPage } from "@reearth-cms/e2e/pages/project.page";
import type { WorkspacePage } from "@reearth-cms/e2e/pages/workspace.page";

test.describe.configure({ mode: "default" });

test.beforeEach(async ({ reearth }) => {
  await reearth.goto("/", { waitUntil: "domcontentloaded" });
});

test.describe("Project CRUD and searching has succeeded", () => {
  // setup
  const PROJECT_NAME = getId();
  const PROJECT_DESCRIPTION = "project description";
  const NEW_PROJECT_NAME = `new ${PROJECT_NAME}`;
  const NEW_PROJECT_DESCRIPTION = `new ${PROJECT_DESCRIPTION}`;

  test("@smoke Create project", async ({ workspacePage, page }) => {
    await test.step("Open new project dialog and fill details", async () => {
      const newProjectButton = workspacePage.newProjectButtonLast;
      await newProjectButton.click();

      await workspacePage.projectNameInput.fill(PROJECT_NAME);
      await workspacePage.projectDescriptionInput.fill(PROJECT_DESCRIPTION);

      await workspacePage.clickAndExpectSuccess(workspacePage.okButton);
      await page.waitForLoadState("networkidle");
    });
  });

  test("Read project and search project", async ({ workspacePage, page }) => {
    await test.step("Verify project card is visible with description", async () => {
      const projectCard = workspacePage.projectCardByName(PROJECT_NAME);
      await expect(projectCard).toBeVisible();
      await expect(projectCard.getByText(PROJECT_DESCRIPTION)).toBeVisible();
      await page.waitForLoadState("networkidle");
    });

    await test.step("Search for non-existent project", async () => {
      const projectCard = workspacePage.projectCardByName(PROJECT_NAME);
      await workspacePage.searchProjectsInput.fill("no project");
      await workspacePage.searchButton.click();
      await expect(projectCard).toBeHidden();
      await page.waitForLoadState("networkidle");
    });

    await test.step("Clear search and verify project appears", async () => {
      const projectCard = workspacePage.projectCardByName(PROJECT_NAME);
      await workspacePage.clearSearchButton.click();
      await expect(projectCard).toBeVisible();
      await page.waitForLoadState("networkidle");
    });

    await test.step("Navigate to project", async () => {
      const projectCard = workspacePage.projectCardByName(PROJECT_NAME);
      await projectCard.click();
      await expect(workspacePage.banner).toContainText(PROJECT_NAME);
      await page.waitForLoadState("networkidle");
    });
  });

  test("@smoke Update project", async ({ projectPage, projectSettingsPage, page }) => {
    await test.step("Navigate to project settings and update name and description", async () => {
      await projectPage.gotoProject(PROJECT_NAME);
      await projectSettingsPage.goToProjectSettings();
      await projectPage.nameInput.fill(NEW_PROJECT_NAME);
      await projectPage.descriptionInput.fill(NEW_PROJECT_DESCRIPTION);
      await projectPage.clickAndExpectSuccess(projectPage.formSaveChangesButton);

      await expect(projectPage.projectSettingsHeading(NEW_PROJECT_NAME)).toBeVisible();
      await expect(projectPage.banner).toContainText(NEW_PROJECT_NAME);
      await page.waitForLoadState("networkidle");
    });

    await test.step("Enable owner switch and verify", async () => {
      const ownerSwitch = projectPage.ownerSwitch;
      await ownerSwitch.click();
      await projectPage.saveChangesButtonSecond.click();

      await expect(ownerSwitch).toHaveAttribute("aria-checked", "true");

      await projectPage.closeNotification();
      await page.waitForLoadState("networkidle");
    });

    await test.step("Verify updated name persists after navigation", async () => {
      await projectPage.modelsMenuItem.click();
      await expect(projectPage.banner).toContainText(NEW_PROJECT_NAME);
      await page.waitForLoadState("networkidle");
    });
  });

  test("@smoke Delete project", async ({
    projectPage,
    workspacePage,
    projectSettingsPage,
    page,
  }) => {
    await test.step("Navigate to project settings and delete project", async () => {
      await projectPage.gotoProject(NEW_PROJECT_NAME);
      await projectSettingsPage.goToProjectSettings();
      const deleteButton = projectPage.deleteProjectButton;
      await deleteButton.waitFor({ state: "visible" });
      await deleteButton.click();
      await projectPage.clickAndExpectSuccess(projectPage.confirmDeleteProjectButton);
      await page.waitForLoadState("networkidle");
    });

    await test.step("Verify project no longer appears in list", async () => {
      await expect(workspacePage.projectTextByName(NEW_PROJECT_NAME, true)).toBeHidden();
      await page.waitForLoadState("networkidle");
    });
  });
});

test.describe("Project List", () => {
  const { RUN_ID, PAGE_SIZE, PROJECTS, FIRST_PAGE_PROJECTS, SECOND_PAGE_PROJECTS, NAME_SEPARATOR } =
    getMultipleProjects();
  // Current project names in creation order (one is renamed by the updatedAt test).
  const projectNames = PROJECTS.map(({ name }) => name);
  const projectIds: string[] = [];

  // Setup and cleanup go through the API: creating 15 projects through the UI before every test
  // was most of the runtime, and recreating the same names failed because their aliases were
  // still taken.
  const withProjectPage = async (
    browser: Browser,
    testInfo: TestInfo,
    fn: (projectPage: ProjectPage) => Promise<void>,
  ) => {
    const context = await browser.newContext({
      baseURL: testInfo.project.use.baseURL,
      storageState: testInfo.project.use.storageState,
    });
    try {
      const page = await context.newPage();
      await page.goto("/", { waitUntil: "domcontentloaded" });
      await fn(new ProjectPage(page));
    } finally {
      await context.close();
    }
  };

  test.beforeAll(async ({ browser }, testInfo) => {
    await withProjectPage(browser, testInfo, async projectPage => {
      const workspaceId = await projectPage.currentWorkspaceId();
      projectIds.push(...(await projectPage.createProjectsViaApi(workspaceId, PROJECTS)));
    });
  });

  test.afterAll(async ({ browser }, testInfo) => {
    if (projectIds.length === 0) return;
    await withProjectPage(browser, testInfo, projectPage =>
      projectPage.deleteProjectsViaApi(projectIds),
    );
  });

  /** Shows only this run's projects, so other projects in the workspace cannot interfere. */
  const searchRunProjects = async (workspacePage: WorkspacePage) => {
    await workspacePage.searchProjectsInput.fill(RUN_ID);
    await workspacePage.searchButton.click();
  };

  const expectProjectCards = async (workspacePage: WorkspacePage, names: string[]) => {
    await expect.poll(() => workspacePage.getVisibleProjects()).toEqual(names);
  };

  test("Project list pagination", async ({ workspacePage }) => {
    await searchRunProjects(workspacePage);

    await test.step("Check first page", async () => {
      await workspacePage.clickPagination(1);
      for (const projectName of FIRST_PAGE_PROJECTS) {
        await expect(workspacePage.projectCardByName(projectName)).toBeVisible();
      }
    });

    await test.step("Check second page", async () => {
      await workspacePage.clickPagination(2);
      for (const projectName of SECOND_PAGE_PROJECTS) {
        await expect(workspacePage.projectCardByName(projectName)).toBeVisible();
      }
    });

    await test.step("Check jump page", async () => {
      await workspacePage.clickPagination(1);
      await expect(workspacePage.projectCardByName(FIRST_PAGE_PROJECTS[0])).toBeVisible();
      await workspacePage.jumpToPage(2);
      for (const projectName of SECOND_PAGE_PROJECTS) {
        await expect(workspacePage.projectCardByName(projectName)).toBeVisible();
      }
    });
  });

  test.describe("Project list sorting", () => {
    test("Check sort with createdAt (latest to oldest)", async ({ workspacePage }) => {
      await searchRunProjects(workspacePage);
      await workspacePage.selectSortOption("id");
      await expectProjectCards(workspacePage, projectNames.toReversed().slice(0, PAGE_SIZE));
    });

    test("Check sort with name (a-z)", async ({ workspacePage }) => {
      await searchRunProjects(workspacePage);
      await workspacePage.selectSortOption("name");
      await expectProjectCards(workspacePage, projectNames.toSorted().slice(0, PAGE_SIZE));
    });

    test("Check sort with updatedAt (latest to oldest)", async ({
      workspacePage,
      projectPage,
      page,
    }) => {
      const newFirstProjectName = "new-" + projectNames[0];

      await test.step("Rename the oldest project", async () => {
        await projectPage.renameProjectViaApi(projectIds[0], newFirstProjectName);
        projectNames[0] = newFirstProjectName;
        await page.reload({ waitUntil: "domcontentloaded" });
      });

      await test.step("Sort by updatedAt and verify updated project appears first", async () => {
        await searchRunProjects(workspacePage);
        await workspacePage.selectSortOption("updatedat");
        await expect
          .poll(async () => (await workspacePage.getVisibleProjects())[0])
          .toBe(newFirstProjectName);
      });
    });
  });

  test("Check reset state: search input, sort select, pagination", async ({
    projectPage,
    workspacePage,
  }) => {
    const preCondition = async () => {
      await workspacePage.clickPagination(2);
      await workspacePage.selectSortOption("name");
    };

    const checkStatus = async (checkSort = false) => {
      const firstEl = workspacePage.paginationEl(1);
      await expect(firstEl).toBeVisible();
      await expect(firstEl).toContainClass("ant-pagination-item-active");

      if (checkSort) {
        await expect(workspacePage.projectSelectDefaultSort).toBeVisible();
      }
    };

    await test.step("Reset after sort change", async () => {
      await preCondition();
      await workspacePage.selectSortOption("id");
      await checkStatus();
    });

    await test.step("Reset after search project", async () => {
      await preCondition();
      await workspacePage.searchProjectsInput.fill(projectNames[0]);
      await workspacePage.searchButton.click();

      await checkStatus(true);
      await workspacePage.clearSearchButton.click();
    });

    await test.step("Reset after cancel search", async () => {
      await preCondition();

      await workspacePage.searchProjectsInput.fill(NAME_SEPARATOR);
      await workspacePage.searchButton.click();
      await workspacePage.clickPagination(2);
      await workspacePage.clearSearchButton.click();

      await checkStatus(true);
    });

    await test.step("Reset after create project", async () => {
      const projectName = `reset-${getId()}`;
      await projectPage.createProject(projectName);

      await checkStatus(true);

      // Cleaned up with the other projects in afterAll.
      await projectPage.gotoProject(projectName);
      const projectId = projectPage.currentProjectId();
      if (projectId) projectIds.push(projectId);
    });
  });
});
