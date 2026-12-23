import { render, screen } from "@testing-library/react";
import { describe, expect, test } from "vitest";

import type { Role } from "@reearth-cms/components/molecules/Member/types";

import RoleNotice from "./RoleNotice";
import { RoleNoticeType } from "./types";

describe("RoleNotice", () => {
  test.each<[RoleNoticeType, Role, string]>([
    [
      RoleNoticeType.WORKSPACE_PROJECTS,
      "READER",
      "You're a Reader in this workspace. You can open projects but not edit them. Ask an Owner or Maintainer if you need to edit.",
    ],
    [
      RoleNoticeType.PROJECT_SETTINGS,
      "READER",
      "You're a Reader in this workspace. You can view these settings but not change them. Ask an Owner or Maintainer if you need to.",
    ],
    [
      RoleNoticeType.PROJECT_SETTINGS,
      "WRITER",
      "You're a Writer in this workspace. Only Owners and Maintainers can edit General and Request, or change project visibility.",
    ],
    [
      RoleNoticeType.MEMBERS,
      "READER",
      "You're a Reader in this workspace. Only Owners and Maintainers can invite people, change roles or remove people.",
    ],
    [
      RoleNoticeType.MEMBERS,
      "WRITER",
      "You're a Writer in this workspace. Only Owners and Maintainers can invite people, change roles or remove people.",
    ],
    [
      RoleNoticeType.WORKSPACE_SETTINGS,
      "READER",
      "You're a Reader in this workspace. Only Owners and Maintainers can change these settings.",
    ],
    [
      RoleNoticeType.WORKSPACE_SETTINGS,
      "WRITER",
      "You're a Writer in this workspace. Only Owners and Maintainers can change these settings.",
    ],
    [RoleNoticeType.ITEM_CREATED_BY_OTHERS, "WRITER", "You can only edit items you created."],
  ])("%s for %s shows the notice", (notice, role, message) => {
    render(<RoleNotice notice={notice} role={role} />);

    expect(screen.getByRole("alert")).toHaveTextContent(message);
  });

  test.each<[RoleNoticeType, Role]>([
    [RoleNoticeType.WORKSPACE_PROJECTS, "WRITER"],
    [RoleNoticeType.WORKSPACE_PROJECTS, "MAINTAINER"],
    [RoleNoticeType.PROJECT_SETTINGS, "MAINTAINER"],
    [RoleNoticeType.PROJECT_SETTINGS, "OWNER"],
    [RoleNoticeType.MEMBERS, "MAINTAINER"],
    [RoleNoticeType.MEMBERS, "OWNER"],
    [RoleNoticeType.WORKSPACE_SETTINGS, "MAINTAINER"],
    [RoleNoticeType.WORKSPACE_SETTINGS, "OWNER"],
  ])("%s for %s shows nothing", (notice, role) => {
    render(<RoleNotice notice={notice} role={role} />);

    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });
});
