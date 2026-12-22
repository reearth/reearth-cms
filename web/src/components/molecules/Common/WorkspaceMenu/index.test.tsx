import { render, screen } from "@testing-library/react";
import { describe, expect, test, vi } from "vitest";

import WorkspaceMenu from ".";

const renderMenu = (props: { isPersonalWorkspace: boolean; hasDashboard: boolean }) =>
  render(<WorkspaceMenu inlineCollapsed={false} onNavigate={vi.fn()} {...props} />);

describe("WorkspaceMenu", () => {
  test.each([
    {
      name: "personal workspace without a dashboard",
      isPersonalWorkspace: true,
      hasDashboard: false,
      shown: ["Home", "Integrations", "My Integrations", "Settings"],
      hidden: ["Member", "Workspace Settings", "Account Settings"],
    },
    {
      name: "personal workspace with a dashboard",
      isPersonalWorkspace: true,
      hasDashboard: true,
      shown: ["Home", "Integrations", "My Integrations", "Settings", "Account Settings"],
      hidden: ["Member", "Workspace Settings"],
    },
    {
      name: "team workspace without a dashboard",
      isPersonalWorkspace: false,
      hasDashboard: false,
      shown: ["Home", "Integrations", "Settings"],
      hidden: ["Member", "Workspace Settings", "My Integrations", "Account Settings"],
    },
    {
      name: "team workspace with a dashboard",
      isPersonalWorkspace: false,
      hasDashboard: true,
      shown: ["Home", "Member", "Integrations", "Settings", "Workspace Settings"],
      hidden: ["My Integrations", "Account Settings"],
    },
  ])("$name", ({ isPersonalWorkspace, hasDashboard, shown, hidden }) => {
    renderMenu({ isPersonalWorkspace, hasDashboard });

    for (const label of shown) {
      expect(screen.getByText(label, { exact: true })).toBeInTheDocument();
    }
    for (const label of hidden) {
      expect(screen.queryByText(label, { exact: true })).not.toBeInTheDocument();
    }
  });
});
