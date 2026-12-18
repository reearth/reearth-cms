import { describe, expect, test } from "vitest";

import { license_groups, license_options } from "./options";
import { getGroupedLicenseOptions, getLicenseContent } from "./utils";

describe("getGroupedLicenseOptions", () => {
  test("lists every license option exactly once across groups", () => {
    const groupedValues = getGroupedLicenseOptions().flatMap(group =>
      group.options.map(option => option.value),
    );

    expect(groupedValues).toHaveLength(license_options.length);
    expect(new Set(groupedValues)).toEqual(new Set(license_options.map(option => option.value)));
  });

  test("every group value refers to an existing license option", () => {
    const optionValues = new Set(license_options.map(option => option.value));

    license_groups
      .flatMap(group => group.values)
      .forEach(value => expect(optionValues).toContain(value));
  });
});

describe("getLicenseContent", () => {
  test.each(license_options.map(option => option.value))("has content for %s", value => {
    expect(getLicenseContent(value)).toBeTruthy();
  });

  test("returns null for an unknown license", () => {
    expect(getLicenseContent("unknown")).toBeNull();
  });
});
