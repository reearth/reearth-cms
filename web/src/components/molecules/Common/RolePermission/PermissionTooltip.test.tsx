import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";

import Button from "@reearth-cms/components/atoms/Button";

import PermissionTooltip from "./PermissionTooltip";
import { PermissionAction } from "./types";

describe("PermissionTooltip", () => {
  test.each([
    [PermissionAction.CREATE_PROJECT, "Readers can't create projects. Ask an Owner or Maintainer."],
    [PermissionAction.CREATE_MODEL, "Readers can't create models. Ask an Owner or Maintainer."],
    [PermissionAction.CREATE_VIEW, "Only Owners and Maintainers can create views."],
    [PermissionAction.CREATE_API_KEY, "Only Owners and Maintainers can create API keys."],
    [PermissionAction.CONNECT_INTEGRATION, "Only Owners and Maintainers can connect integrations."],
  ])("explains %s on hover when not allowed", async (action, message) => {
    const user = userEvent.setup();
    render(
      <PermissionTooltip allowed={false} action={action}>
        <Button disabled>Action</Button>
      </PermissionTooltip>,
    );

    await user.hover(screen.getByRole("button", { name: "Action" }));

    expect(await screen.findByRole("tooltip")).toHaveTextContent(message);
  });

  test("shows no tooltip when allowed", async () => {
    const user = userEvent.setup();
    render(
      <PermissionTooltip allowed action={PermissionAction.CREATE_PROJECT}>
        <Button>Action</Button>
      </PermissionTooltip>,
    );

    await user.hover(screen.getByRole("button", { name: "Action" }));

    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();
  });
});
