import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";

import Button from "@reearth-cms/components/atoms/Button";
import type { Role } from "@reearth-cms/components/molecules/Member/types";

import PermissionTooltip from "./PermissionTooltip";
import { PermissionAction } from "./types";

describe("PermissionTooltip", () => {
  test.each<[PermissionAction, Role, string]>([
    [
      PermissionAction.CREATE_PROJECT,
      "READER",
      "Readers can't create projects. Ask an Owner or Maintainer.",
    ],
    [
      PermissionAction.CREATE_MODEL,
      "READER",
      "Readers can't create models. Ask an Owner or Maintainer.",
    ],
    [PermissionAction.CREATE_VIEW, "WRITER", "Only Owners and Maintainers can create views."],
    [PermissionAction.CREATE_VIEW, "READER", "Only Owners and Maintainers can create views."],
    [PermissionAction.CREATE_API_KEY, "WRITER", "Only Owners and Maintainers can create API keys."],
    [PermissionAction.CREATE_API_KEY, "READER", "Only Owners and Maintainers can create API keys."],
    [
      PermissionAction.CONNECT_INTEGRATION,
      "WRITER",
      "Only Owners and Maintainers can connect integrations.",
    ],
    [
      PermissionAction.CONNECT_INTEGRATION,
      "READER",
      "Only Owners and Maintainers can connect integrations.",
    ],
  ])("explains %s to a %s on hover", async (action, role, message) => {
    const user = userEvent.setup();
    render(
      <PermissionTooltip role={role} action={action}>
        <Button disabled>Action</Button>
      </PermissionTooltip>,
    );

    await user.hover(screen.getByRole("button", { name: "Action" }));

    expect(await screen.findByRole("tooltip")).toHaveTextContent(message);
  });

  test.each<[PermissionAction, Role | undefined]>([
    [PermissionAction.CREATE_PROJECT, "WRITER"],
    [PermissionAction.CREATE_MODEL, "WRITER"],
    [PermissionAction.CREATE_VIEW, "MAINTAINER"],
    [PermissionAction.CREATE_API_KEY, "OWNER"],
    [PermissionAction.CONNECT_INTEGRATION, undefined],
  ])("shows no tooltip for %s to a %s", async (action, role) => {
    const user = userEvent.setup();
    render(
      <PermissionTooltip role={role} action={action}>
        <Button>Action</Button>
      </PermissionTooltip>,
    );

    await user.hover(screen.getByRole("button", { name: "Action" }));

    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();
  });
});
