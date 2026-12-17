import { describe, expect, test } from "vitest";

import { SchemaFieldType } from "@reearth-cms/components/molecules/Schema/types";

import { SchemaFieldUtils } from "./schemaField";

describe("SchemaFieldUtils", () => {
  describe("isGeometryType", () => {
    const GEOMETRY_TYPES: SchemaFieldType[] = [SchemaFieldType.Geometry];

    test.each(Object.values(SchemaFieldType))("%s", type => {
      expect(SchemaFieldUtils.isGeometryType(type)).toBe(GEOMETRY_TYPES.includes(type));
    });
  });

  describe("countGeometryFields", () => {
    test.each<{ name: string; types: SchemaFieldType[]; expected: number }>([
      { name: "empty fields", types: [], expected: 0 },
      {
        name: "no geometry fields",
        types: [SchemaFieldType.Text, SchemaFieldType.Group],
        expected: 0,
      },
      {
        name: "geometry fields among others",
        types: [SchemaFieldType.Text, SchemaFieldType.Geometry, SchemaFieldType.Geometry],
        expected: 2,
      },
    ])("$name", ({ types, expected }) => {
      expect(SchemaFieldUtils.countGeometryFields(types.map(type => ({ type })))).toBe(expected);
    });
  });
});
