import { describe, expect, test } from "vitest";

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
