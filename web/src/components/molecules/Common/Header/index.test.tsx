import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

import type { Project, Workspace } from "@reearth-cms/components/molecules/Workspace/types";
import type { Config } from "@reearth-cms/config";
import { ProjectVisibility } from "@reearth-cms/gql/__generated__/graphql.generated";
import { DATA_TEST_ID } from "@reearth-cms/test/utils";
import { Constant } from "@reearth-cms/utils/constant";

import Header from ".";

const logout = vi.fn();
vi.mock("@reearth-cms/auth", () => ({ useAuth: () => ({ logout }) }));

const personalWorkspace: Workspace = { id: "ws-personal", name: "Jane", personal: true };
const teamWorkspace: Workspace = { id: "ws-team", name: "Team A" };

const publicProject = { id: "p-1", name: "Public Project" } as Project;
const privateProject = {
  id: "p-2",
  name: "Private Project",
  accessibility: { visibility: ProjectVisibility.Private },
} as Project;

const renderHeader = (props: Partial<React.ComponentProps<typeof Header>> = {}) => {
  const handlers = {
    onProjectNavigation: vi.fn(),
    onProjectModalOpen: vi.fn(),
    onWorkspaceModalOpen: vi.fn(),
    onNavigateToSettings: vi.fn(),
    onWorkspaceSettingsNavigate: vi.fn(),
    onMembersNavigate: vi.fn(),
    onIntegrationsNavigate: vi.fn(),
    onMyIntegrationsNavigate: vi.fn(),
    onGeneralSettingsNavigate: vi.fn(),
    onWorkspaceNavigation: vi.fn(),
    onHomeNavigation: vi.fn(),
  };
  render(
    <Header
      username="Jane"
      email="jane@example.com"
      personalWorkspace={personalWorkspace}
      currentWorkspace={teamWorkspace}
      workspaces={[personalWorkspace, teamWorkspace]}
      {...handlers}
      {...props}
    />,
  );
  return { user: userEvent.setup(), ...handlers };
};

// the workspace trigger shows the current workspace name next to its avatar
const openWorkspaceDropdown = async (
  user: ReturnType<typeof userEvent.setup>,
  name = teamWorkspace.name,
) => {
  await user.click(screen.getAllByText(name)[0]);
  return await screen.findByRole("menu");
};

describe("Header", () => {
  const originalConfig = window.REEARTH_CONFIG;

  beforeEach(() => {
    window.REEARTH_CONFIG = { api: "/api" } as Config;
  });

  afterEach(() => {
    window.REEARTH_CONFIG = originalConfig;
    vi.restoreAllMocks();
  });

  describe("workspace dropdown", () => {
    test("shows workspace settings and members for a team workspace", async () => {
      const { user, onWorkspaceSettingsNavigate, onMembersNavigate } = renderHeader();

      const menu = await openWorkspaceDropdown(user);

      expect(within(menu).getByText("Workspace")).toBeInTheDocument();
      await user.click(within(menu).getByText("Workspace Settings"));
      expect(onWorkspaceSettingsNavigate).toHaveBeenCalledTimes(1);

      await openWorkspaceDropdown(user);
      await user.click(screen.getByText("Members"));
      expect(onMembersNavigate).toHaveBeenCalledTimes(1);
    });

    test("shows workspace settings but not members for a personal workspace", async () => {
      const { user, onWorkspaceSettingsNavigate } = renderHeader({
        currentWorkspace: personalWorkspace,
      });

      const menu = await openWorkspaceDropdown(user, personalWorkspace.name);

      expect(within(menu).queryByText("Members")).not.toBeInTheDocument();
      await user.click(within(menu).getByText("Workspace Settings"));
      expect(onWorkspaceSettingsNavigate).toHaveBeenCalledTimes(1);
    });
  });

  describe("workspace switch submenu", () => {
    const openSwitchSubmenu = async (user: ReturnType<typeof userEvent.setup>) => {
      const menu = await openWorkspaceDropdown(user);
      await user.click(within(menu).getByText(teamWorkspace.name));
      return await screen.findByText("Personal Account");
    };

    test("groups workspaces and switches on click", async () => {
      const { user, onWorkspaceNavigation } = renderHeader();

      await openSwitchSubmenu(user);

      expect(screen.getByText("Team Workspace")).toBeInTheDocument();
      await user.click(screen.getByText(personalWorkspace.name, { selector: "p" }));
      expect(onWorkspaceNavigation).toHaveBeenCalledWith(personalWorkspace.id);
    });

    test("opens the workspace creation modal from New workspace", async () => {
      const { user, onWorkspaceModalOpen } = renderHeader();

      await openSwitchSubmenu(user);
      await user.click(screen.getByText("New workspace"));

      expect(onWorkspaceModalOpen).toHaveBeenCalledTimes(1);
    });

    test("hides New workspace when the workspace UI is disabled", async () => {
      window.REEARTH_CONFIG = { api: "/api", disableWorkspaceUi: true } as Config;
      const { user } = renderHeader();

      await openSwitchSubmenu(user);

      expect(screen.queryByText("New workspace")).not.toBeInTheDocument();
    });
  });

  describe("header actions", () => {
    test.each([
      ["CMS User Guide", Constant.DOCUMENTATION.CMS_USER_GUIDE.en],
      ["Developer Docs", Constant.DOCUMENTATION.DEVELOPER_DOCS.en],
    ])("opens %s in a new tab", async (label, url) => {
      const open = vi.spyOn(window, "open").mockImplementation(() => null);
      const { user } = renderHeader();

      await user.click(screen.getByRole("button", { name: "Documentation" }));
      await user.click(await screen.findByText(label));

      expect(open).toHaveBeenCalledWith(url, "_blank", "noopener,noreferrer");
    });

    test("opens Share feedback in a new tab from the account menu", async () => {
      const open = vi.spyOn(window, "open").mockImplementation(() => null);
      const { user } = renderHeader();

      await user.click(screen.getByTestId(DATA_TEST_ID.Header__AccountTrigger));
      await user.click(await screen.findByText("Share feedback"));

      expect(open).toHaveBeenCalledWith(Constant.FEEDBACK_URL, "_blank", "noopener,noreferrer");
    });

    test("opens Cookie Policy in a new tab when its URL is configured", async () => {
      const url = "https://reearth.io/cookie-policy";
      window.REEARTH_CONFIG = { api: "/api", cookiePolicyUrl: url } as Config;
      const open = vi.spyOn(window, "open").mockImplementation(() => null);
      const { user } = renderHeader();

      await user.click(screen.getByTestId(DATA_TEST_ID.Header__AccountTrigger));
      const item = await screen.findByTestId(DATA_TEST_ID.Header__AccountMenu__CookiePolicy);
      expect(item).not.toHaveAttribute("aria-disabled", "true");
      await user.click(within(item).getByText("Cookie Policy"));

      expect(open).toHaveBeenCalledWith(url, "_blank", "noopener,noreferrer");
    });

    test.each([undefined, null, ""])(
      "disables Cookie Policy when its URL is %j",
      async cookiePolicyUrl => {
        window.REEARTH_CONFIG = { api: "/api", cookiePolicyUrl } as Config;
        const open = vi.spyOn(window, "open").mockImplementation(() => null);
        const { user } = renderHeader();

        await user.click(screen.getByTestId(DATA_TEST_ID.Header__AccountTrigger));
        const item = await screen.findByTestId(DATA_TEST_ID.Header__AccountMenu__CookiePolicy);
        expect(item).toHaveAttribute("aria-disabled", "true");
        await user.click(within(item).getByText("Cookie Policy"));

        expect(open).not.toHaveBeenCalled();
      },
    );

    test("navigates to integrations and my integrations", async () => {
      const { user, onIntegrationsNavigate, onMyIntegrationsNavigate } = renderHeader();

      await user.click(screen.getByRole("button", { name: "Integration" }));
      await user.click(await screen.findByText("Integrations"));
      expect(onIntegrationsNavigate).toHaveBeenCalledTimes(1);

      await user.click(screen.getByRole("button", { name: "Integration" }));
      await user.click(await screen.findByText("My Integrations"));
      expect(onMyIntegrationsNavigate).toHaveBeenCalledTimes(1);
    });

    test("navigates to general settings", async () => {
      const { user, onGeneralSettingsNavigate } = renderHeader();

      await user.click(screen.getByRole("button", { name: "Settings" }));

      expect(onGeneralSettingsNavigate).toHaveBeenCalledTimes(1);
    });
  });

  describe("account dropdown", () => {
    test("shows username and email, and handles settings and logout", async () => {
      const { user, onNavigateToSettings } = renderHeader({ currentWorkspace: teamWorkspace });

      // the account trigger is the last avatar in the header
      const avatars = screen.getAllByText("J");
      await user.click(avatars[avatars.length - 1]);

      expect(await screen.findByText("jane@example.com")).toBeInTheDocument();
      await user.click(screen.getByText("Account Settings"));
      expect(onNavigateToSettings).toHaveBeenCalledTimes(1);

      await user.click(avatars[avatars.length - 1]);
      await user.click(await screen.findByText("Logout"));
      expect(logout).toHaveBeenCalled();
    });
  });

  // e2e locates the header navigation by these anchors
  describe("test anchors", () => {
    test("are rendered on triggers, buttons and menu items", async () => {
      const { user } = renderHeader();

      expect(screen.getByTestId(DATA_TEST_ID.Header__Logo)).toBeInTheDocument();
      expect(screen.getByTestId(DATA_TEST_ID.Header__DocumentationButton)).toBeInTheDocument();
      expect(screen.getByTestId(DATA_TEST_ID.Header__SettingsButton)).toBeInTheDocument();

      await user.click(screen.getByTestId(DATA_TEST_ID.Header__WorkspaceTrigger));
      expect(
        await screen.findByTestId(DATA_TEST_ID.Header__WorkspaceMenu__WorkspaceSettings),
      ).toHaveTextContent("Workspace Settings");
      expect(screen.getByTestId(DATA_TEST_ID.Header__WorkspaceMenu__Members)).toHaveTextContent(
        "Members",
      );
      // jsdom clicks the <li> itself; antd listens on its title, which a real click lands on
      await user.click(
        within(screen.getByTestId(DATA_TEST_ID.Header__WorkspaceMenu__CurrentWorkspace)).getByText(
          teamWorkspace.name,
        ),
      );
      expect(
        await screen.findByTestId(DATA_TEST_ID.Header__WorkspaceMenu__NewWorkspace),
      ).toHaveTextContent("New workspace");

      await user.click(screen.getByTestId(DATA_TEST_ID.Header__IntegrationButton));
      expect(
        await screen.findByTestId(DATA_TEST_ID.Header__IntegrationMenu__Integrations),
      ).toHaveTextContent("Integrations");
      expect(
        screen.getByTestId(DATA_TEST_ID.Header__IntegrationMenu__MyIntegrations),
      ).toHaveTextContent("My Integrations");

      await user.click(screen.getByTestId(DATA_TEST_ID.Header__AccountTrigger));
      expect(
        await screen.findByTestId(DATA_TEST_ID.Header__AccountMenu__AccountSettings),
      ).toHaveTextContent("Account Settings");
      expect(screen.getByTestId(DATA_TEST_ID.Header__AccountMenu__Logout)).toHaveTextContent(
        "Logout",
      );
    });
  });

  describe("project switcher", () => {
    test("is hidden outside a project", () => {
      renderHeader({ projects: [publicProject] });

      expect(screen.queryByText("/")).not.toBeInTheDocument();
    });

    test("lists projects and navigates on click", async () => {
      const { user, onProjectNavigation } = renderHeader({
        currentProject: privateProject,
        projects: [publicProject, privateProject],
      });

      await user.click(screen.getByText(privateProject.name));
      const menu = await screen.findByRole("menu");

      expect(within(menu).getByText("Project")).toBeInTheDocument();
      expect(within(menu).getByText(privateProject.name)).toBeInTheDocument();
      await user.click(within(menu).getByText(publicProject.name));
      expect(onProjectNavigation).toHaveBeenCalledWith(publicProject.id);
    });

    test("shows New Project only with the create right", async () => {
      const { user, onProjectModalOpen } = renderHeader({
        currentProject: publicProject,
        projects: [publicProject],
        hasProjectCreateRight: true,
      });

      await user.click(screen.getByText(publicProject.name));
      await user.click(await screen.findByText("New Project"));

      expect(onProjectModalOpen).toHaveBeenCalledTimes(1);
    });

    test("hides New Project without the create right", async () => {
      const { user } = renderHeader({
        currentProject: publicProject,
        projects: [publicProject],
        hasProjectCreateRight: false,
      });

      await user.click(screen.getByText(publicProject.name));
      await screen.findByRole("menu");

      expect(screen.queryByText("New Project")).not.toBeInTheDocument();
    });
  });

  describe("keyboard access", () => {
    test.each([
      { trigger: teamWorkspace.name, menuItem: "Workspace Settings" },
      { trigger: publicProject.name, menuItem: "Project" },
      { trigger: "Current user", menuItem: "Logout" },
    ])("opens the $trigger menu from a focused button", async ({ trigger, menuItem }) => {
      const { user } = renderHeader({ currentProject: publicProject, projects: [publicProject] });

      const button = screen.getByRole("button", { name: new RegExp(trigger) });
      button.focus();
      await user.keyboard("{Enter}");

      expect(await screen.findByText(menuItem)).toBeInTheDocument();
    });
  });
});
