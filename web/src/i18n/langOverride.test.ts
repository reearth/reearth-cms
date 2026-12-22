import { afterEach, describe, expect, test } from "vitest";

import { getLangOverride } from "./langOverride";

describe("getLangOverride", () => {
  afterEach(() => {
    window.history.replaceState(null, "", "/");
  });

  test.each<{ name: string; search: string; expected: string | undefined }>([
    { name: "a valid query forces the language", search: "?lang=ja", expected: "ja" },
    { name: "another valid query forces the language", search: "?lang=en", expected: "en" },
    { name: "an unknown query is ignored", search: "?lang=fr", expected: undefined },
    { name: "an empty query is ignored", search: "?lang=", expected: undefined },
    { name: "nothing is forced without the query", search: "", expected: undefined },
  ])("$name", ({ search, expected }) => {
    window.history.replaceState(null, "", `/${search}`);

    expect(getLangOverride()).toBe(expected);
  });

  test("nothing is saved for later loads", () => {
    window.history.replaceState(null, "", "/?lang=ja");
    getLangOverride();
    window.history.replaceState(null, "", "/");

    expect(getLangOverride()).toBeUndefined();
  });
});
