import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";

import type { Workspace } from "@reearth-cms/components/molecules/Workspace/types";
import type { Config } from "@reearth-cms/config";
import { DATA_TEST_ID } from "@reearth-cms/test/utils";
import { Constant } from "@reearth-cms/utils/constant";

import Header from ".";

vi.mock("@reearth-cms/auth", () => ({ useAuth: () => ({ logout: vi.fn() }) }));

const workspace: Workspace = { id: "w1", name: "admin" };

const renderHeader = (hasDashboard: boolean) =>
  render(
    <Header
      username="admin"
      personalWorkspace={workspace}
      currentWorkspace={workspace}
      workspaces={[workspace]}
      hasDashboard={hasDashboard}
      onNavigateToSettings={vi.fn()}
      onWorkspaceNavigation={vi.fn()}
      onHomeNavigation={vi.fn()}
    />,
  );

describe("Header", () => {
  test("has no way to create a workspace", async () => {
    const user = userEvent.setup();
    renderHeader(true);

    await user.click(screen.getAllByText("admin")[0]);

    expect(await screen.findByText("Personal Account")).toBeInTheDocument();
    expect(screen.queryByText("Create Workspace")).not.toBeInTheDocument();
  });

  test("shows the user's role under each workspace", async () => {
    const user = userEvent.setup();
    const personal: Workspace = {
      id: "w1",
      name: "admin",
      members: [{ userId: "u1", role: "OWNER", user: { id: "u1", name: "admin" } }],
    };
    const team: Workspace = {
      id: "w2",
      name: "Eukarya",
      members: [{ userId: "u1", role: "READER", user: { id: "u1", name: "admin" } }],
    };
    render(
      <Header
        username="admin"
        currentUserId="u1"
        personalWorkspace={personal}
        currentWorkspace={team}
        workspaces={[personal, team]}
        hasDashboard={false}
        onNavigateToSettings={vi.fn()}
        onWorkspaceNavigation={vi.fn()}
        onHomeNavigation={vi.fn()}
      />,
    );

    await user.click(screen.getByText("Eukarya"));

    const personalItem = (await screen.findAllByText("admin")).at(-1)?.closest("li");
    const teamItem = screen.getAllByText("Eukarya").at(-1)?.closest("li");
    expect(within(personalItem as HTMLElement).getByText("Owner")).toBeInTheDocument();
    expect(within(teamItem as HTMLElement).getByText("Reader")).toBeInTheDocument();
  });

  // The account menu opens from the avatar at the end of the header.
  const openAccountMenu = async () => {
    const user = userEvent.setup();
    await user.click(screen.getAllByText("a").at(-1) as HTMLElement);
    expect(await screen.findByText("Logout")).toBeInTheDocument();
  };

  test("links to Account Settings in the dashboard when there is one", async () => {
    renderHeader(true);
    await openAccountMenu();
    expect(screen.getByText("Account Settings")).toBeInTheDocument();
  });

  test("has no Account Settings without a dashboard", async () => {
    renderHeader(false);
    await openAccountMenu();
    expect(screen.queryByText("Account Settings")).not.toBeInTheDocument();
  });

  test("opens Share feedback in a new tab from the account menu", async () => {
    const open = vi.spyOn(window, "open").mockImplementation(() => null);
    renderHeader(false);
    await openAccountMenu();

    await userEvent.setup().click(screen.getByText("Share feedback"));

    expect(open).toHaveBeenCalledWith(Constant.FEEDBACK_URL, "_blank", "noopener,noreferrer");
    open.mockRestore();
  });

  describe("Cookie Policy", () => {
    const originalConfig = window.REEARTH_CONFIG;

    afterEach(() => {
      window.REEARTH_CONFIG = originalConfig;
      vi.restoreAllMocks();
    });

    test("opens in a new tab when its URL is configured", async () => {
      const url = "https://reearth.io/cookie-policy";
      window.REEARTH_CONFIG = { api: "/api", cookiePolicyUrl: url } as Config;
      const open = vi.spyOn(window, "open").mockImplementation(() => null);
      renderHeader(false);
      await openAccountMenu();

      const item = screen.getByTestId(DATA_TEST_ID.Header__AccountMenu__CookiePolicy);
      expect(item).not.toHaveAttribute("aria-disabled", "true");
      await userEvent.setup().click(within(item).getByText("Cookie Policy"));

      expect(open).toHaveBeenCalledWith(url, "_blank", "noopener,noreferrer");
    });

    test.each([undefined, null, ""])("is disabled when its URL is %j", async cookiePolicyUrl => {
      window.REEARTH_CONFIG = { api: "/api", cookiePolicyUrl } as Config;
      const open = vi.spyOn(window, "open").mockImplementation(() => null);
      renderHeader(false);
      await openAccountMenu();

      const item = screen.getByTestId(DATA_TEST_ID.Header__AccountMenu__CookiePolicy);
      expect(item).toHaveAttribute("aria-disabled", "true");
      await userEvent.setup().click(within(item).getByText("Cookie Policy"));

      expect(open).not.toHaveBeenCalled();
    });
  });
});
