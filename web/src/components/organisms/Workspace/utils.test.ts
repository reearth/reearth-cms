import { describe, expect, test } from "vitest";

import { ProjectListSearchParams } from "./utils";

const DEFAULTS = { keyword: "", sort: "updatedat", page: 1, pageSize: 10 };

describe("ProjectListSearchParams.parse", () => {
  test.each([
    ["", DEFAULTS],
    [
      "page=3&pageSize=20&sort=name&keyword=foo",
      { keyword: "foo", sort: "name", page: 3, pageSize: 20 },
    ],
    ["page=abc&sort=foo&pageSize=999", DEFAULTS],
    ["page=0&pageSize=2.5", DEFAULTS],
    ["page=-1&pageSize=100", { ...DEFAULTS, pageSize: 100 }],
    ["page=2&sort=foo", { ...DEFAULTS, page: 2 }],
  ])("parses %j", (query, expected) => {
    expect(ProjectListSearchParams.parse(new URLSearchParams(query))).toEqual(expected);
  });
});

describe("ProjectListSearchParams.merge", () => {
  test("sets non-default values and keeps unrelated params", () => {
    const merged = ProjectListSearchParams.merge(new URLSearchParams("foo=bar&page=2"), {
      sort: "name",
      pageSize: 20,
    });

    expect(merged.toString()).toBe("foo=bar&page=2&sort=name&pageSize=20");
  });

  test("drops values equal to their default", () => {
    const merged = ProjectListSearchParams.merge(
      new URLSearchParams("page=3&sort=name&keyword=foo"),
      { page: 1, sort: "updatedat", keyword: "" },
    );

    expect(merged.toString()).toBe("");
  });

  test("does not mutate the previous params", () => {
    const prev = new URLSearchParams("page=3");

    ProjectListSearchParams.merge(prev, { page: 4 });

    expect(prev.toString()).toBe("page=3");
  });
});
