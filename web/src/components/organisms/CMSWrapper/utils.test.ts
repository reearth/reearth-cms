import { renderHook } from "@testing-library/react";
import { describe, expect, test } from "vitest";

import { usePermissionMessage } from "@reearth-cms/components/molecules/Common/RolePermission/hooks";
import { PermissionAction } from "@reearth-cms/components/molecules/Common/RolePermission/types";
import type { Role } from "@reearth-cms/components/molecules/Member/types";

import { userRightsGet } from "./utils";

describe("userRightsGet", () => {
  test.each<[Role, boolean]>([
    ["OWNER", true],
    ["MAINTAINER", true],
    ["WRITER", false],
    ["READER", false],
  ])("project.publish for %s is %s", (role, expected) => {
    expect(userRightsGet(role).project.publish).toBe(expected);
  });

  test.each<[Role, boolean]>([
    ["OWNER", true],
    ["MAINTAINER", true],
    ["WRITER", false],
    ["READER", false],
  ])("apiKey.create for %s is %s", (role, expected) => {
    expect(userRightsGet(role).apiKey.create).toBe(expected);
  });
});

// PermissionTooltip decides from the role alone whether to explain a block, so its sentences must
// cover exactly the roles these rights block.
describe("usePermissionMessage matches userRightsGet", () => {
  const isAllowed = (action: PermissionAction, role: Role): boolean => {
    const rights = userRightsGet(role);
    switch (action) {
      case PermissionAction.CREATE_PROJECT:
        return rights.project.create;

      case PermissionAction.CREATE_MODEL:
        return rights.model.create;

      case PermissionAction.CREATE_VIEW:
        return rights.view.create;

      case PermissionAction.CREATE_API_KEY:
        return rights.apiKey.create;

      case PermissionAction.CONNECT_INTEGRATION:
        return rights.integrations.connect;
    }
  };

  test.each<[PermissionAction, Role]>([
    [PermissionAction.CREATE_PROJECT, "OWNER"],
    [PermissionAction.CREATE_PROJECT, "MAINTAINER"],
    [PermissionAction.CREATE_PROJECT, "WRITER"],
    [PermissionAction.CREATE_PROJECT, "READER"],
    [PermissionAction.CREATE_MODEL, "OWNER"],
    [PermissionAction.CREATE_MODEL, "MAINTAINER"],
    [PermissionAction.CREATE_MODEL, "WRITER"],
    [PermissionAction.CREATE_MODEL, "READER"],
    [PermissionAction.CREATE_VIEW, "OWNER"],
    [PermissionAction.CREATE_VIEW, "MAINTAINER"],
    [PermissionAction.CREATE_VIEW, "WRITER"],
    [PermissionAction.CREATE_VIEW, "READER"],
    [PermissionAction.CREATE_API_KEY, "OWNER"],
    [PermissionAction.CREATE_API_KEY, "MAINTAINER"],
    [PermissionAction.CREATE_API_KEY, "WRITER"],
    [PermissionAction.CREATE_API_KEY, "READER"],
    [PermissionAction.CONNECT_INTEGRATION, "OWNER"],
    [PermissionAction.CONNECT_INTEGRATION, "MAINTAINER"],
    [PermissionAction.CONNECT_INTEGRATION, "WRITER"],
    [PermissionAction.CONNECT_INTEGRATION, "READER"],
  ])("%s for %s", (action, role) => {
    const { result } = renderHook(() => usePermissionMessage(action, role));

    expect(result.current !== undefined).toBe(!isAllowed(action, role));
  });
});
