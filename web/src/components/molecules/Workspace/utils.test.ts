import { describe, expect, test } from "vitest";

import type { Workspace } from "./types";
import { WorkspaceUtils } from "./utils";

const workspace: Workspace = {
  id: "w1",
  name: "Eukarya",
  members: [
    { userId: "u1", role: "WRITER", user: { id: "u1", name: "User 1" } },
    {
      id: "i1",
      integrationRole: "OWNER",
      invitedById: "u1",
      active: true,
    },
  ],
};

describe("WorkspaceUtils.findUserRole", () => {
  test("returns the role of the matching user member", () => {
    expect(WorkspaceUtils.findUserRole(workspace, "u1")).toBe("WRITER");
  });

  test.each([
    ["the user is not a member", "u2"],
    ["the id belongs to an integration", "i1"],
    ["there is no user id", undefined],
  ])("returns undefined when %s", (_, userId) => {
    expect(WorkspaceUtils.findUserRole(workspace, userId)).toBeUndefined();
  });

  test("returns undefined when the workspace has no members", () => {
    expect(WorkspaceUtils.findUserRole({ id: "w2", name: "Empty" }, "u1")).toBeUndefined();
  });
});
