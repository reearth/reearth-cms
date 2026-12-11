import { readFileSync } from "fs";
import { join } from "path";

import type { FeatureCollection, GeoJSON } from "geojson";
import { describe, expect, test } from "vitest";

import type {
  EditorSupportedType,
  Field,
  ObjectSupportedType,
} from "@reearth-cms/components/molecules/Schema/types";
import { SchemaFieldType } from "@reearth-cms/components/molecules/Schema/types";
import { Test } from "@reearth-cms/test/utils";

import { Constant } from "./constant";
import type { ContentSourceFormat, ImportContentItem } from "./importContent";
import { ImportContentUtils } from "./importContent";
import { ObjectUtils } from "./object";

async function readFromJSONFile(
  staticFileDirectory: string,
  baseDirectory = "public",
): ReturnType<typeof ObjectUtils.parseJSON<ImportContentItem[]>> {
  const filePath = join(baseDirectory, staticFileDirectory);
  const fileContent = readFileSync(filePath, "utf-8");

  const validation = await ObjectUtils.parseJSON<ImportContentItem[]>(fileContent);

  return validation.isValid
    ? { isValid: validation.isValid, data: validation.data }
    : { isValid: validation.isValid, error: validation.error };
}

async function readFromCSVFile(
  staticFileDirectory: string,
  baseDirectory = "public",
): ReturnType<Awaited<typeof ImportContentUtils.convertCSVToJSON<ImportContentItem>>> {
  const filePath = join(baseDirectory, staticFileDirectory);
  const fileContent = readFileSync(filePath, "utf-8");

  return await ImportContentUtils.convertCSVToJSON<ImportContentItem>(fileContent);
}

async function readFromGeoJSONFile(
  staticFileDirectory: string,
  baseDirectory = "public",
): ReturnType<typeof ImportContentUtils.convertGeoJSONToJSON> {
  const filePath = join(baseDirectory, staticFileDirectory);
  const fileContent = readFileSync(filePath, "utf-8");

  const validation = await ObjectUtils.parseJSON<FeatureCollection>(fileContent);

  if (!validation.isValid) return { isValid: false, error: validation.error };

  return await ImportContentUtils.convertGeoJSONToJSON(validation.data);
}

// Round-trips a hand-built fixture through the real JSON import parser
// (ObjectUtils.parseJSON) instead of handing validateContent an already-shaped
// JS object, so tests exercise the actual import pipeline rather than only
// the Zod validator layer.
async function parseAsImportedJSON<T>(contentList: T): Promise<T> {
  const validation = await ObjectUtils.parseJSON<T>(JSON.stringify(contentList));

  if (!validation.isValid) throw new Error(`Test fixture is not valid JSON: ${validation.error}`);

  return validation.data;
}

const DEFAULT_COMMON_FIELD: Pick<Field, "id" | "description" | "title" | "isTitle" | "unique"> = {
  id: "",
  description: "",
  title: "",
  isTitle: false,
  unique: false,
};

describe("Content import test", () => {
  describe("Validate import content files", () => {
    test.each<{ fileDir: string; format: ContentSourceFormat }>([
      { fileDir: Constant.PUBLIC_FILE.IMPORT_CONTENT_JSON, format: "JSON" },
      { fileDir: Constant.PUBLIC_FILE.IMPORT_CONTENT_CSV, format: "CSV" },
      { fileDir: Constant.PUBLIC_FILE.IMPORT_CONTENT_GEO_JSON, format: "GEOJSON" },
    ])("[Pass case] Check import content template file ($format)", async ({ fileDir, format }) => {
      const fields = [
        {
          type: SchemaFieldType.Text,
          key: "text-field-key",
          typeProperty: {},
        },
        {
          type: SchemaFieldType.TextArea,
          key: "textarea-field-key",
          typeProperty: {},
        },
        {
          type: SchemaFieldType.MarkdownText,
          key: "markdown-text-field-key",
          typeProperty: {},
        },
        {
          type: SchemaFieldType.Date,
          key: "date-field-key",
          typeProperty: {},
        },
        {
          type: SchemaFieldType.Bool,
          key: "boolean-field-key",
          typeProperty: {},
        },
        {
          type: SchemaFieldType.Select,
          key: "select-field-key",
          typeProperty: {
            values: ["red", "green", "blue"],
          },
        },
        {
          type: SchemaFieldType.Integer,
          key: "int-field-key",
          typeProperty: {},
        },
        {
          type: SchemaFieldType.Number,
          key: "number-field-key",
          typeProperty: {},
        },
        {
          type: SchemaFieldType.URL,
          key: "url-field-key",
          typeProperty: {},
        },
        {
          type: SchemaFieldType.Geometry,
          key: "geometry-key",
          typeProperty: {},
        },
      ].map(({ type, key, typeProperty }) => ({
        ...DEFAULT_COMMON_FIELD,
        type,
        key,
        required: true,
        multiple: false,
        typeProperty,
      }));

      let result: Awaited<ReturnType<typeof readFromJSONFile>> = {
        isValid: false,
        error: "test init",
      };

      switch (format) {
        case "JSON":
          result = await readFromJSONFile(fileDir);
          break;

        case "CSV":
          result = await readFromCSVFile(fileDir);
          break;

        case "GEOJSON":
          result = await readFromGeoJSONFile(fileDir);
          break;

        default:
      }

      expect(result.isValid).toBe(true);

      if (!result.isValid) return;

      const contentValidation = await ImportContentUtils.validateContent(
        result.data,
        fields,
        format,
      );
      expect(contentValidation.isValid).toBe(true);

      if (!contentValidation.isValid) {
        const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } = contentValidation.error;

        expect(exceedLimit).toBe(false);
        expect(typeMismatchFieldKeys.size).toEqual(0);
        expect(outOfRangeFieldKeys.size).toEqual(0);
      }
    });
  });

  describe("Test validateContentFromJSON method", () => {
    describe("Control variables: field key", () => {
      describe("[Pass case] Field key match", () => {
        const COMMON_SETUP = {
          key: "correct-key",
          required: true,
          multiple: false,
          typeProperty: {},
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Text, correctValue: "text" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea, correctValue: "text" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText, correctValue: "text" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Date,
              correctValue: new Date().toLocaleString(),
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool, correctValue: false },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer, correctValue: 1 },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Number, correctValue: 1.5 },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              correctValue: "https://correct.com/",
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Asset, correctValue: "asset-id-123" },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field key match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.correctValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] Select field key match", () => {
        const COMMON_SETUP = {
          key: "correct-key",
          required: true,
          multiple: false,
          typeProperty: {
            values: ["red", "green", "blue"],
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Select, correctValue: "blue" },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field key match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.correctValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] GeoObject field key match", () => {
        const COMMON_SETUP = {
          key: "correct-key",
          required: true,
          multiple: false,
          typeProperty: {
            objectSupportedTypes: ["POINT"] as ObjectSupportedType[],
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.GeometryObject,
              value: Test.GEO_JSON_POINT,
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field key match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.value,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] GeoEditor field key match", () => {
        const COMMON_SETUP = {
          key: "correct-key",
          required: true,
          multiple: false,
          typeProperty: {
            editorSupportedTypes: ["POINT"] as EditorSupportedType[],
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.GeometryEditor,
              value: Test.GEO_JSON_POINT,
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field key match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              typeProperty: setup.typeProperty,
              multiple: false,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.value,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Fail case] Field key mismatch", () => {
        const COMMON_SETUP = {
          key: "correct-key",
          wrongKey: "wrong-key",
          required: true,
          multiple: false,
          typeProperty: {},
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Text },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Date },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Number },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.URL },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Asset },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field key mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.wrongKey]: "hello world",
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Fail case] Select field key mismatch", () => {
        const COMMON_SETUP = {
          key: "correct-key",
          wrongKey: "wrong-key",
          required: true,
          multiple: false,
          typeProperty: {
            values: ["red", "green", "blue"],
          },
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Select, value: "blue" },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field key mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: false,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.wrongKey]: setup.value,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Fail case] GeoObject & GeoEditor field key mismatch", () => {
        const COMMON_SETUP = {
          key: "correct-key",
          wrongKey: "wrong-key",
          required: true,
          multiple: false,
          typeProperty: {
            objectSupportedTypes: ["POINT"] as ObjectSupportedType[],
          },
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.GeometryObject,
              value: Test.GEO_JSON_POINT,
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.GeometryEditor,
              value: Test.GEO_JSON_POINT,
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field key mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.wrongKey]: setup.value,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });
    });

    describe("Control variables: field value", () => {
      describe("[Pass case] Field value type match", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {},
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Text, correctValue: "text" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea, correctValue: "text" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText, correctValue: "text" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Date,
              correctValue: new Date().toLocaleString(),
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool, correctValue: false },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer, correctValue: 1 },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Number, correctValue: 2.5 },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              correctValue: "https://correct.com/",
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Asset, correctValue: "asset-id-123" },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field value type match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.correctValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] Select field value type match", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          type: SchemaFieldType.Select,
          typeProperty: {
            values: ["red", "green", "blue"],
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, correctValue: "red" },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field value type match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.correctValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] GeoObject field value type match", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          type: SchemaFieldType.GeometryObject,
          typeProperty: {
            objectSupportedTypes: ["POINT", "LINESTRING"] as ObjectSupportedType[],
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              correctValue: Test.GEO_JSON_POINT,
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field value type match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.correctValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] Geometry field value type match", () => {
        test.each<{ name: string; multiple: boolean; value: GeoJSON | GeoJSON[] }>([
          { name: "a point", multiple: false, value: Test.GEO_JSON_POINT },
          {
            name: "a point with altitude",
            multiple: false,
            value: Test.GEO_JSON_POINT_WITH_ALTITUDE,
          },
          {
            name: "a polygon with a hole",
            multiple: false,
            value: Test.GEO_JSON_POLYGON_WITH_HOLE,
          },
          { name: "a geometry collection", multiple: false, value: Test.GEO_JSON_GEO_COLLECTION },
          {
            name: "a list of mixed geometry types",
            multiple: true,
            value: [Test.GEO_JSON_POINT, Test.GEO_JSON_LINE_STRING, Test.GEO_JSON_MULTI_POLYGON],
          },
        ])("Geometry field accepts $name", async ({ multiple, value }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: SchemaFieldType.Geometry,
              key: "field-key",
              required: true,
              multiple,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON([{ "field-key": value }]),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(true);
        });

        test("Geometry field accepts a point at the edge of the valid range", async () => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: SchemaFieldType.Geometry,
              key: "field-key",
              required: true,
              multiple: false,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON([{ "field-key": { type: "Point", coordinates: [180, 90] } }]),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(true);
        });
      });

      describe("[Fail case] Geometry field value breaks a server rule", () => {
        test.each<{ name: string; value: unknown; message: string }>([
          {
            name: "swapped coordinates",
            value: { type: "Point", coordinates: [35.6895, 139.6917] },
            message: "Coordinates must be [longitude, latitude]",
          },
          {
            name: "a nested geometry collection",
            value: {
              type: "GeometryCollection",
              geometries: [{ type: "GeometryCollection", geometries: [Test.GEO_JSON_POINT] }],
            },
            message: "A GeometryCollection can't contain another GeometryCollection",
          },
          {
            name: "an empty geometry",
            value: { type: "MultiPoint", coordinates: [] },
            message: "A geometry can't be empty",
          },
          {
            name: "a value over the size limit",
            value: {
              type: "LineString",
              coordinates: Array.from({ length: 1_000 }, (_, i) => [139.123456 + i / 1e6, 35.1]),
            },
            message: "This geometry is too large",
          },
        ])("Geometry field rejects $name", async ({ value, message }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: SchemaFieldType.Geometry,
              key: "field-key",
              required: true,
              multiple: false,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON([{ "field-key": value }]),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation).toMatchObject({
            isValid: false,
            error: {
              zodIssues: expect.arrayContaining([
                expect.objectContaining({ message: expect.stringContaining(message) }),
              ]),
            },
          });
        });

        test("Geometry field reports a shape error once, without the server-rule check", async () => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: SchemaFieldType.Geometry,
              key: "field-key",
              required: true,
              multiple: false,
            },
          ];
          const unclosedRing = {
            type: "Polygon",
            coordinates: [
              [
                [139.69, 35.68],
                [139.7, 35.68],
                [139.7, 35.69],
                [139.69, 35.69],
              ],
            ],
          };

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON([{ "field-key": unclosedRing }]),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation).toMatchObject({
            isValid: false,
            error: {
              zodIssues: [
                expect.objectContaining({ message: expect.stringContaining("Invalid polygon") }),
              ],
            },
          });
        });
      });

      describe("[Pass case] GeoEditor field value type match", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          type: SchemaFieldType.GeometryEditor,
          typeProperty: {
            editorSupportedTypes: ["POINT"] as EditorSupportedType[],
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              correctValue: Test.GEO_JSON_POINT,
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field value type match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.correctValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] Text field coerces numbers and booleans to string", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {},
        };

        test.each([
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Text, value: 1 } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Text, value: true } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Text, value: false } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea, value: 42 } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea, value: true } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText, value: 0 } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText, value: false } },
        ])(
          "$setup.type field accepts number/boolean value ($setup.value) by coercing to string",
          async ({ setup }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: setup.key,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [{ [setup.key]: setup.value }];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(true);
          },
        );
      });

      describe("[Pass case] Bool/Integer/Number fields accept quoted values from JSON (incident regression)", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {},
        };

        test.each([
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool, value: "true" } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool, value: "false" } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer, value: "42" } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer, value: "0" } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer, value: "-7" } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Number, value: "1.5" } },
          { setup: { ...COMMON_SETUP, type: SchemaFieldType.Number, value: "-1.5" } },
        ])(
          "$setup.type field accepts quoted value ($setup.value) by coercing to the real type",
          async ({ setup }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: setup.key,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [{ [setup.key]: setup.value }];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(true);
          },
        );

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Bool,
              multiple: true,
              value: ["true", "false"],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Integer,
              multiple: true,
              value: ["1", "-2"],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Number,
              multiple: true,
              value: ["1.5", "-2.5"],
            },
          },
        ])(
          "$setup.type multiple field accepts quoted values ($setup.value) by coercing each item to the real type",
          async ({ setup }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: setup.key,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [{ [setup.key]: setup.value }];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(true);
          },
        );
      });

      describe("[Pass case] Select/Asset/URL are unaffected by scalar-looking string values (incident regression)", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
        };

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Select,
              typeProperty: { values: ["1", "2", "3"] },
              value: "1",
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Asset,
              typeProperty: {},
              value: "123456",
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              typeProperty: {},
              value: "https://123.com/",
            },
          },
        ])(
          "$setup.type field accepts a digit-looking string value ($setup.value) as a plain string",
          async ({ setup }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: setup.key,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [{ [setup.key]: setup.value }];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(true);

            if (!contentValidation.isValid) return;

            expect(contentValidation.data[0][setup.key]).toBe(setup.value);
          },
        );

        test("'Date' field accepts a digit-looking string value as a Date, not a plain string", async () => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: SchemaFieldType.Date,
              key: COMMON_SETUP.key,
              required: COMMON_SETUP.required,
              multiple: COMMON_SETUP.multiple,
              typeProperty: {},
            },
          ];

          const value = "2025-12-01T00:00:00+09:00";
          const contentList = [{ [COMMON_SETUP.key]: value }];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(true);

          if (!contentValidation.isValid) return;

          expect(contentValidation.data[0][COMMON_SETUP.key]).toEqual(new Date(value));
        });
      });

      describe("[Fail case] GeometryObject/GeometryEditor reject double-encoded geometry strings (incident regression)", () => {
        const doubleEncodedPoint = JSON.stringify({
          type: "Point",
          coordinates: [139.6917, 35.6895],
        });

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: {
              key: "field-key",
              required: true,
              multiple: false,
              type: SchemaFieldType.GeometryObject,
              typeProperty: { objectSupportedTypes: ["POINT"] as ObjectSupportedType[] },
              value: doubleEncodedPoint,
            },
          },
          {
            setup: {
              key: "field-key",
              required: true,
              multiple: false,
              type: SchemaFieldType.GeometryEditor,
              typeProperty: { editorSupportedTypes: ["POINT"] as EditorSupportedType[] },
              value: doubleEncodedPoint,
            },
          },
        ])(
          "$setup.type field rejects a quoted/double-encoded geometry string as a type mismatch",
          async ({ setup }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: setup.key,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [{ [setup.key]: setup.value }];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(EXPECTED_RESULT.isValid);

            if (contentValidation.isValid) return;

            const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
              contentValidation.error;

            expect(exceedLimit).toBe(EXPECTED_RESULT.exceedLimit);
            expect(typeMismatchFieldKeys.size).toEqual(EXPECTED_RESULT.typeMismatchFieldKeysCount);
            expect(outOfRangeFieldKeys.size).toEqual(EXPECTED_RESULT.outOfRangeFieldKeysCount);
          },
        );
      });

      describe("[Fail case] Field value type mismatch", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {},
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Text, wrongValue: [] },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea, wrongValue: {} },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText, wrongValue: [] },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Date, wrongValue: "hello" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool, wrongValue: "text" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer, wrongValue: false },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Number, wrongValue: "text" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.URL, wrongValue: 123 },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Asset, wrongValue: 123 },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field value type mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: {},
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.wrongValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Fail case] Select field value type mismatch", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          type: SchemaFieldType.Select,
          typeProperty: {
            values: ["red", "green", "blue"],
          },
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 0,
          outOfRangeFieldKeysCount: 1,
          isValid: false,
        };

        test.each([
          {
            setup: { ...COMMON_SETUP, wrongValue: "yellow" },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field value type mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: false,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.wrongValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Fail case] GeoObject field value type mismatch", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          type: SchemaFieldType.GeometryObject,
          typeProperty: {
            objectSupportedTypes: ["POINT"] as ObjectSupportedType[],
          },
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              wrongValue: "hello",
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field value type mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.wrongValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Fail case] Geometry field value type mismatch", () => {
        test.each<{ name: string; multiple: boolean; value: unknown }>([
          { name: "a string", multiple: false, value: "hello" },
          {
            name: "a Feature",
            multiple: false,
            value: { type: "Feature", geometry: Test.GEO_JSON_POINT, properties: {} },
          },
          {
            name: "a single geometry for a multiple field",
            multiple: true,
            value: Test.GEO_JSON_POINT,
          },
        ])("Geometry field rejects $name", async ({ multiple, value }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: SchemaFieldType.Geometry,
              key: "field-key",
              required: true,
              multiple,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON([{ "field-key": value }]),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(false);

          if (contentValidation.isValid) return;

          expect(contentValidation.error.typeMismatchFieldKeys.size).toBe(1);
          expect(contentValidation.error.outOfRangeFieldKeys.size).toBe(0);
        });
      });

      describe("[Fail case] GeoEditor field value type mismatch", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          type: SchemaFieldType.GeometryEditor,
          typeProperty: {
            editorSupportedTypes: ["POINT"] as EditorSupportedType[],
          },
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              wrongValue: "hello",
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field value type mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.wrongValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Pass case] Null value accepted for non-required fields", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: false,
          multiple: false,
          typeProperty: {},
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Text },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Date },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Number },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.URL },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Asset },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Select,
              typeProperty: { values: ["v1", "v2"] },
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])(
          "$setup.type field accepts null value when not required",
          async ({ setup, expectedResult }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: setup.key,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [{ [setup.key]: null }];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult);
          },
        );
      });

      describe("[Fail case] Null value rejected for required fields", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {},
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Text },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Date },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Number },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.URL },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Asset },
            expectedResult: EXPECTED_RESULT,
          },
        ])(
          "$setup.type field rejects null value when required",
          async ({ setup, expectedResult }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: setup.key,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [{ [setup.key]: null }];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult.isValid);

            if (contentValidation.isValid) return;

            const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
              contentValidation.error;

            expect(exceedLimit).toBe(expectedResult.exceedLimit);
            expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
            expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
          },
        );
      });

      describe("[Pass case] Null value accepted for non-required GeometryObject/GeometryEditor fields", () => {
        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              key: "field-key",
              required: false,
              multiple: false,
              type: SchemaFieldType.GeometryObject,
              typeProperty: {
                objectSupportedTypes: ["POINT"] as ObjectSupportedType[],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              key: "field-key",
              required: false,
              multiple: false,
              type: SchemaFieldType.GeometryEditor,
              typeProperty: {
                editorSupportedTypes: ["POINT"] as EditorSupportedType[],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])(
          "$setup.type field accepts null value when not required",
          async ({ setup, expectedResult }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: setup.key,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [{ [setup.key]: null }];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult);
          },
        );
      });

      describe("[Fail case] Null value rejected for required GeometryObject/GeometryEditor fields", () => {
        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: {
              key: "field-key",
              required: true,
              multiple: false,
              type: SchemaFieldType.GeometryObject,
              typeProperty: {
                objectSupportedTypes: ["POINT"] as ObjectSupportedType[],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              key: "field-key",
              required: true,
              multiple: false,
              type: SchemaFieldType.GeometryEditor,
              typeProperty: {
                editorSupportedTypes: ["POINT"] as EditorSupportedType[],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])(
          "$setup.type field rejects null value when required",
          async ({ setup, expectedResult }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: setup.key,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [{ [setup.key]: null }];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult.isValid);

            if (contentValidation.isValid) return;

            const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
              contentValidation.error;

            expect(exceedLimit).toBe(expectedResult.exceedLimit);
            expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
            expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
          },
        );
      });
    });

    describe("Control variables: multiple (false), required, with default value", () => {
      describe("[Pass case] Field default value type match", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {},
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Text, defaultValue: "hello" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea, defaultValue: "hello" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText, defaultValue: "hello" },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Date,
              defaultValue: new Date().toLocaleString(),
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool, defaultValue: false },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer, defaultValue: 1 },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Number, defaultValue: 1.5 },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              defaultValue: "http://default.com/",
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Asset,
              defaultValue: "default-asset-id",
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty:
                setup.type === SchemaFieldType.Asset
                  ? { assetDefaultValue: setup.defaultValue }
                  : { defaultValue: setup.defaultValue },
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.defaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] Select field default value type match", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {
            values: ["red", "green", "blue"],
            selectDefaultValue: "green",
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Select },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.typeProperty.selectDefaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] GeoObject field default value type match", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {
            objectSupportedTypes: ["POINT"] as ObjectSupportedType[],
            defaultValue: Test.GEO_JSON_POINT,
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryObject },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.typeProperty.defaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] GeoEditor field default value type match", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {
            editorSupportedTypes: ["POINT"] as EditorSupportedType[],
            defaultValue: Test.GEO_JSON_POINT,
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryEditor },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type match", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.typeProperty.defaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Fail case] Field default value type mismatch", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: false,
          typeProperty: {},
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Text,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: [] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.TextArea,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: {} as unknown as string },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.MarkdownText,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: [] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Date,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "hello" },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Bool,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "text" },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Integer,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "text" },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Number,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "text" },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: 123 },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Asset,
              typeProperty: {
                ...COMMON_SETUP.typeProperty,
                assetDefaultValue: 123 as unknown as string,
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const tp = setup.typeProperty as Record<string, unknown>;
          const contentList = [
            {
              [setup.key]: tp.defaultValue ?? tp.assetDefaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );
          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });
    });

    describe("Control variables: multiple (true), required, with default value", () => {
      describe("[Pass case] Field with default value type match", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          key: "field-key",
          required: false,
          multiple: true,
          typeProperty: {},
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Text,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: ["hello", "world"] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.TextArea,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: ["hello", "world"] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.MarkdownText,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: ["hello", "world"] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Date,
              typeProperty: {
                ...COMMON_SETUP.typeProperty,
                defaultValue: [new Date().toLocaleString(), new Date().toLocaleString()],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Bool,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: [true, false] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Integer,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: [1, 2] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Number,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: [1.5, 2.5] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              typeProperty: {
                ...COMMON_SETUP.typeProperty,
                defaultValue: ["https://hello.com/", "https://world.com/"],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Asset,
              typeProperty: {
                ...COMMON_SETUP.typeProperty,
                assetDefaultValue: ["id1", "id2"],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type match", async ({ setup, expectedResult }) => {
          const fields = [setup];

          const tp = setup.typeProperty as Record<string, unknown>;
          const contentList = [
            {
              [setup.key]: tp.defaultValue ?? tp.assetDefaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] Field with multiple default values type match", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          key: "field-key",
          required: true,
          multiple: true,
          typeProperty: {},
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Text,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: ["hello", "world"] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.TextArea,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: ["hello", "world"] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.MarkdownText,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: ["hello", "world"] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Date,
              typeProperty: {
                ...COMMON_SETUP.typeProperty,
                defaultValue: [new Date().toISOString()],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Bool,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: [true, false] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Integer,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: [1, 2] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Number,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: [1.5, 2.5] },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              typeProperty: {
                ...COMMON_SETUP.typeProperty,
                defaultValue: ["https://hello.com/", "https://world.com/"],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Asset,
              typeProperty: {
                ...COMMON_SETUP.typeProperty,
                assetDefaultValue: ["id1", "id2"],
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type match", async ({ setup, expectedResult }) => {
          const fields = [setup];

          const tp = setup.typeProperty as Record<string, unknown>;
          const contentList = [
            {
              [setup.key]: tp.defaultValue ?? tp.assetDefaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] Select field with multiple default values type match", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          key: "field-key",
          required: true,
          multiple: true,
          typeProperty: {
            values: ["red", "green", "blue"],
            selectDefaultValue: ["blue"],
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Select },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type match", async ({ setup, expectedResult }) => {
          const fields = [setup];

          const contentList = [
            {
              [setup.key]: setup.typeProperty.selectDefaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] GeoObject field with multiple default values type match", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          key: "field-key",
          required: true,
          multiple: true,
          typeProperty: {
            objectSupportedTypes: ["POINT"] as ObjectSupportedType[],
            defaultValue: [Test.GEO_JSON_POINT],
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryObject },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type match", async ({ setup, expectedResult }) => {
          const fields = [setup];

          const contentList = [
            {
              [setup.key]: setup.typeProperty.defaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });

      describe("[Pass case] GeoEditor field with multiple default values type match", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          key: "field-key",
          required: true,
          multiple: true,
          typeProperty: {
            editorSupportedTypes: ["POINT"] as EditorSupportedType[],
            defaultValue: [Test.GEO_JSON_POINT],
          },
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryEditor },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type match", async ({ setup, expectedResult }) => {
          const fields = [setup];

          const contentList = [
            {
              [setup.key]: setup.typeProperty.defaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult);
        });
      });
    });

    describe("Control variables: multiple (true), required (true), with default value", () => {
      describe("[Fail case] Field with default values type mismatch", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          key: "field-key",
          required: true,
          multiple: true,
          typeProperty: {},
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Text,
              typeProperty: {
                ...COMMON_SETUP,
                defaultValue: 123,
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.TextArea,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: 123 },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.MarkdownText,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: 123 },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Date,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "hello" },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Bool,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "true" },
            },
            expectedResult: EXPECTED_RESULT,
          },
          // TODO: select wrong default value type
          // {
          //   setup: { ...COMMON_SETUP, type: SchemaFieldType.Select },
          //   expectedResult: EXPECTED_RESULT,
          // },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Integer,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "1" },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Number,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "1.5" },
            },
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "hello" },
            },
            expectedResult: EXPECTED_RESULT,
          },
          // TODO: geo object wrong default value type
          // {
          //   setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryObject },
          //   expectedResult: EXPECTED_RESULT,
          // },
          // TODO: geo editor wrong default value type
          // {
          //   setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryEditor },
          //   expectedResult: EXPECTED_RESULT,
          // },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Asset,
              typeProperty: {
                ...COMMON_SETUP.typeProperty,
                assetDefaultValue: 123 as unknown as string,
              },
            },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type mismatch", async ({ setup, expectedResult }) => {
          const fields = [setup];

          const tp = setup.typeProperty as Record<string, unknown>;
          const contentList = [
            {
              [setup.key]: tp.defaultValue ?? tp.assetDefaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Fail case] Select field with default values type mismatch", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: true,
          typeProperty: {
            values: ["red", "green", "blue"],
            selectDefaultValue: "blue",
          },
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.Select },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.typeProperty.selectDefaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Fail case] GeoObject field with default values type mismatch", () => {
        const COMMON_SETUP = {
          key: "field-key",
          required: true,
          multiple: true,
          typeProperty: {
            objectSupportedTypes: ["POINT"] as ObjectSupportedType[],
            defaultValue: Test.GEO_JSON_POINT,
          },
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryObject },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type mismatch", async ({ setup, expectedResult }) => {
          const fields = [
            {
              ...DEFAULT_COMMON_FIELD,
              type: setup.type,
              key: setup.key,
              required: setup.required,
              multiple: setup.multiple,
              typeProperty: setup.typeProperty,
            },
          ];

          const contentList = [
            {
              [setup.key]: setup.typeProperty.defaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Fail case] GeoEditor field with default values type mismatch", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          key: "field-key",
          required: true,
          multiple: true,
          typeProperty: {
            editorSupportedTypes: ["POINT"] as EditorSupportedType[],
            defaultValue: Test.GEO_JSON_POINT,
          },
        };

        const EXPECTED_RESULT = {
          exceedLimit: false,
          typeMismatchFieldKeysCount: 1,
          outOfRangeFieldKeysCount: 0,
          isValid: false,
        };

        test.each([
          {
            setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryEditor },
            expectedResult: EXPECTED_RESULT,
          },
        ])("$setup.type field default value type mismatch", async ({ setup, expectedResult }) => {
          const fields = [setup];

          const contentList = [
            {
              [setup.key]: setup.typeProperty.defaultValue,
            },
          ];

          const contentValidation = await ImportContentUtils.validateContent(
            await parseAsImportedJSON(contentList),
            fields,
            "JSON",
            Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
          );

          expect(contentValidation.isValid).toBe(expectedResult.isValid);

          if (contentValidation.isValid) return;

          const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
            contentValidation.error;

          expect(exceedLimit).toBe(expectedResult.exceedLimit);
          expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
          expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
        });
      });

      describe("[Pass case] Field with default value type mismatch but valid array values", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          key: "field-key",
          required: true,
          multiple: true,
          typeProperty: {},
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Text,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: 123 },
              value: ["hello", "world"],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.TextArea,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: 123 },
              value: ["hello", "world"],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.MarkdownText,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: 123 },
              value: ["hello", "world"],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Date,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "hello" },
              value: ["2024-01-01", "2024-06-15"],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Bool,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "true" },
              value: [true, false],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Integer,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "1" },
              value: [1, 2],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Number,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "1.5" },
              value: [1.5, 2.5],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "hello" },
              value: ["https://example.com", "https://test.com"],
            },
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Asset,
              typeProperty: {
                ...COMMON_SETUP.typeProperty,
                assetDefaultValue: 123 as unknown as string,
              },
              value: ["id1", "id2"],
            },
          },
        ])(
          "$setup.type field accepts array values when default value type is mismatched",
          async ({ setup }) => {
            const fields = [setup];

            const contentList = [
              {
                [setup.key]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );

            expect(contentValidation.isValid).toBe(EXPECTED_RESULT);
          },
        );
      });
    });

    describe("In range test", () => {
      describe("Number fields", () => {
        describe("[Pass case] Control variables: multiple (false), required (true), value in range (min, max)", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "field-key",
            required: true,
            multiple: false,
            typeProperty: {},
          };

          const EXPECTED_RESULT = true;

          test.each([
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Integer,
                value: 2,
                typeProperty: { ...COMMON_SETUP.typeProperty, min: -5, max: 5 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Number,
                value: 2.5,
                typeProperty: { ...COMMON_SETUP.typeProperty, min: -5.5, max: 5.5 },
              },
              expectedResult: EXPECTED_RESULT,
            },
          ])("$setup.type field value in range", async ({ setup, expectedResult }) => {
            const fields = [setup];

            const contentList = [
              {
                [setup.key]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );

            expect(contentValidation.isValid).toBe(expectedResult);
          });
        });

        describe("[Fail case] Control variables: multiple (false), required (true), value out of range (min, max)", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "field-key",
            required: true,
            multiple: false,
            typeProperty: {},
          };

          const EXPECTED_RESULT = {
            exceedLimit: false,
            typeMismatchFieldKeysCount: 0,
            outOfRangeFieldKeysCount: 1,
            isValid: false,
          };

          test.each([
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Integer,
                value: 7,
                typeProperty: { ...COMMON_SETUP.typeProperty, min: -5, max: 5 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Number,
                value: 10.5,
                typeProperty: { ...COMMON_SETUP.typeProperty, min: -5.5, max: 5.5 },
              },
              expectedResult: EXPECTED_RESULT,
            },
          ])("$setup.type field value out of range", async ({ setup, expectedResult }) => {
            const fields = [setup];

            const contentList = [
              {
                [setup.key]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );

            expect(contentValidation.isValid).toBe(expectedResult.isValid);

            if (contentValidation.isValid) return;

            const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
              contentValidation.error;

            expect(exceedLimit).toBe(expectedResult.exceedLimit);
            expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
            expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
          });
        });
      });

      describe("Text fields", () => {
        describe("[Pass case] Control variables: multiple (false), required (true), value in range (maxLength)", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "field-key",
            required: true,
            multiple: false,
            typeProperty: {},
          };

          const EXPECTED_RESULT = true;

          test.each([
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Text,
                value: "hello",
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 10 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.TextArea,
                value: "hello",
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 10 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.MarkdownText,
                value: "hello",
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 10 },
              },
              expectedResult: EXPECTED_RESULT,
            },
          ])("$setup.type field value in range", async ({ setup, expectedResult }) => {
            const fields = [setup];

            const contentList = [
              {
                [setup.key]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );

            expect(contentValidation.isValid).toBe(expectedResult);
          });
        });

        describe("[Fail case] Control variables: multiple (false), required (true), value out of range (maxLength)", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "field-key",
            required: true,
            multiple: false,
            typeProperty: {},
          };

          const EXPECTED_RESULT = {
            exceedLimit: false,
            typeMismatchFieldKeysCount: 0,
            outOfRangeFieldKeysCount: 1,
            isValid: false,
          };

          test.each([
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Text,
                value: "hello world",
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 10 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.TextArea,
                value: "hello world",
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 10 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.MarkdownText,
                value: "hello world",
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 10 },
              },
              expectedResult: EXPECTED_RESULT,
            },
          ])("$setup.type field value out of range", async ({ setup, expectedResult }) => {
            const fields = [setup];

            const contentList = [
              {
                [setup.key]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );

            expect(contentValidation.isValid).toBe(expectedResult.isValid);

            if (contentValidation.isValid) return;

            const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
              contentValidation.error;

            expect(exceedLimit).toBe(expectedResult.exceedLimit);
            expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
            expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
          });
        });

        describe("[Fail case] Control variables: multiple (false), required (true), maxLength is 0 (falsy-zero edge case)", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "field-key",
            required: true,
            multiple: false,
            typeProperty: {},
          };

          const EXPECTED_RESULT = {
            exceedLimit: false,
            typeMismatchFieldKeysCount: 0,
            outOfRangeFieldKeysCount: 1,
            isValid: false,
          };

          test.each([
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Text,
                value: "a",
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 0 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.TextArea,
                value: "a",
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 0 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.MarkdownText,
                value: "a",
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 0 },
              },
              expectedResult: EXPECTED_RESULT,
            },
          ])(
            "$setup.type field value exceeds maxLength of 0",
            async ({ setup, expectedResult }) => {
              const fields = [setup];

              const contentList = [
                {
                  [setup.key]: setup.value,
                },
              ];

              const contentValidation = await ImportContentUtils.validateContent(
                await parseAsImportedJSON(contentList),
                fields,
                "JSON",
                Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
              );

              expect(contentValidation.isValid).toBe(expectedResult.isValid);

              if (contentValidation.isValid) return;

              const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
                contentValidation.error;

              expect(exceedLimit).toBe(expectedResult.exceedLimit);
              expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
              expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
            },
          );
        });

        describe("[Fail case] Control variables: multiple (true), required (true), maxLength is 0 (falsy-zero edge case)", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "field-key",
            required: true,
            multiple: true,
            typeProperty: {},
          };

          const EXPECTED_RESULT = {
            exceedLimit: false,
            typeMismatchFieldKeysCount: 0,
            outOfRangeFieldKeysCount: 1,
            isValid: false,
          };

          test.each([
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Text,
                value: ["a"],
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 0 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.TextArea,
                value: ["a"],
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 0 },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.MarkdownText,
                value: ["a"],
                typeProperty: { ...COMMON_SETUP.typeProperty, maxLength: 0 },
              },
              expectedResult: EXPECTED_RESULT,
            },
          ])(
            "$setup.type field multiple values exceed maxLength of 0",
            async ({ setup, expectedResult }) => {
              const fields = [setup];

              const contentList = [
                {
                  [setup.key]: setup.value,
                },
              ];

              const contentValidation = await ImportContentUtils.validateContent(
                await parseAsImportedJSON(contentList),
                fields,
                "JSON",
                Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
              );

              expect(contentValidation.isValid).toBe(expectedResult.isValid);

              if (contentValidation.isValid) return;

              const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
                contentValidation.error;

              expect(exceedLimit).toBe(expectedResult.exceedLimit);
              expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
              expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
            },
          );
        });
      });

      describe("Select field", () => {
        describe("[Pass case] Control variables: multiple (false), required (true), value in range (values)", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "field-key",
            required: true,
            multiple: false,
            typeProperty: {},
          };

          const EXPECTED_RESULT = true;

          test.each([
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Select,
                value: "green",
                typeProperty: { ...COMMON_SETUP.typeProperty, values: ["red", "green", "blue"] },
              },
              expectedResult: EXPECTED_RESULT,
            },
          ])("$setup.type field value in range", async ({ setup, expectedResult }) => {
            const fields = [setup];

            const contentList = [
              {
                [setup.key]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );

            expect(contentValidation.isValid).toBe(expectedResult);
          });
        });

        describe("[Fail case] Control variables: multiple (false), required (true), value out of range (values)", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "field-key",
            required: true,
            multiple: false,
            typeProperty: {
              values: ["red", "green", "blue"],
            },
          };

          const EXPECTED_RESULT = {
            exceedLimit: false,
            typeMismatchFieldKeysCount: 0,
            outOfRangeFieldKeysCount: 1,
            isValid: false,
          };

          test.each([
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Select,
                value: "yellow",
              },
              expectedResult: EXPECTED_RESULT,
            },
          ])("$setup.type field value in range", async ({ setup, expectedResult }) => {
            const fields = [setup];

            const contentList = [
              {
                [setup.key]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );

            expect(contentValidation.isValid).toBe(expectedResult.isValid);

            if (contentValidation.isValid) return;

            const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
              contentValidation.error;

            expect(exceedLimit).toBe(expectedResult.exceedLimit);
            expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
            expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
          });
        });
      });

      describe("Record count", () => {
        describe("[Pass case] Control variables: content list length", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "correct-key",
            required: true,
            multiple: false,
            typeProperty: {},
          };

          const EXPECTED_RESULT = true;

          test.each([
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.Text, value: "text" },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea, value: "text" },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText, value: "text" },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Date,
                value: "2025-12-01T00:00:00+09:00",
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool, value: true },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Select,
                value: "green",
                typeProperty: { ...COMMON_SETUP.typeProperty, values: ["red", "blue", "green"] },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer, value: 1 },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.Number, value: 1.5 },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.URL,
                value: "https://hello.com/",
              },
              expectedResult: EXPECTED_RESULT,
            },
            // {
            //   setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryObject },
            //   expectedResult: EXPECTED_RESULT,
            // },
            // {
            //   setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryEditor },
            //   expectedResult: EXPECTED_RESULT,
            // },
          ])("$setup.type field count is below max records", async ({ setup, expectedResult }) => {
            const fields = [setup];

            const contentList = [
              {
                [setup.key]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult);
          });
        });

        describe("[Fail case] Control variables: content list length", () => {
          const COMMON_SETUP = {
            ...DEFAULT_COMMON_FIELD,
            key: "correct-key",
            required: true,
            multiple: false,
            typeProperty: {},
          };

          const EXPECTED_RESULT = {
            exceedLimit: true,
            typeMismatchFieldKeysCount: 0,
            outOfRangeFieldKeysCount: 0,
            isValid: false,
          };

          test.each([
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.Text, value: "text" },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.TextArea, value: "text" },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.MarkdownText, value: "text" },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Date,
                value: "2025-12-01T00:00:00+09:00",
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.Bool, value: true },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.Select,
                value: "green",
                typeProperty: { ...COMMON_SETUP.typeProperty, values: ["red", "blue", "green"] },
              },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.Integer, value: 1 },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: { ...COMMON_SETUP, type: SchemaFieldType.Number, value: 1.5 },
              expectedResult: EXPECTED_RESULT,
            },
            {
              setup: {
                ...COMMON_SETUP,
                type: SchemaFieldType.URL,
                value: "https://hello.com/",
              },
              expectedResult: EXPECTED_RESULT,
            },
            // {
            //   setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryObject },
            //   expectedResult: EXPECTED_RESULT,
            // },
            // {
            //   setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryEditor },
            //   expectedResult: EXPECTED_RESULT,
            // },
          ])("$setup.type field count is above max records", async ({ setup, expectedResult }) => {
            const fields = [setup];

            const contentList = [
              {
                [setup.key]: setup.value,
              },
              {
                [setup.key]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult.isValid);

            if (contentValidation.isValid) return;

            const { exceedLimit, typeMismatchFieldKeys, outOfRangeFieldKeys } =
              contentValidation.error;

            expect(exceedLimit).toBe(expectedResult.exceedLimit);
            expect(typeMismatchFieldKeys.size).toEqual(expectedResult.typeMismatchFieldKeysCount);
            expect(outOfRangeFieldKeys.size).toEqual(expectedResult.outOfRangeFieldKeysCount);
          });
        });
      });
    });

    describe("Auto fill default value test", () => {
      describe("[Pass case] Control variables: field value with default value", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          required: false,
          multiple: false,
          typeProperty: {},
        };

        const TEST_SETUP = {
          key1: "key-1",
          key2: "key-2",
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Text,
              value: "hello",
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "default text" },
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.TextArea,
              value: "text",
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "default text" },
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.MarkdownText,
              value: "text",
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "default text" },
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          // {
          //   setup: {
          //     ...COMMON_SETUP,
          //     type: SchemaFieldType.Date,
          //     value: new Date("2026-01-01").toISOString(),
          //     defaultValue: new Date("2026-01-02").toISOString(),
          //   },
          //   expectedResult: EXPECTED_RESULT,
          // },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Bool,
              value: false,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: true },
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Integer,
              value: 1,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: 5 },
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Number,
              value: 1.5,
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: 5.5 },
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              value: "https://hello.com/",
              typeProperty: { ...COMMON_SETUP.typeProperty, defaultValue: "https://default.com/" },
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Asset,
              value: "id1",
              typeProperty: { ...COMMON_SETUP.typeProperty, assetDefaultValue: "default-id" },
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          // {
          //   setup: {
          //     ...COMMON_SETUP,
          //     type: SchemaFieldType.GeometryObject,
          //     value: Test.GEO_JSON_POINT,
          //     defaultValue: Test.GEO_JSON_POINT,
          //   },
          //   expectedResult: EXPECTED_RESULT,
          // },
          // {
          //   setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryEditor },
          //   expectedResult: EXPECTED_RESULT,
          //   value: Test.GEO_JSON_POINT,
          //   defaultValue: Test.GEO_JSON_POINT,
          // },
        ])(
          "$setup.type field auto fill with default value",
          async ({ setup, testSetup, expectedResult }) => {
            const fields = [
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: testSetup.key1,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
              {
                ...DEFAULT_COMMON_FIELD,
                type: setup.type,
                key: testSetup.key2,
                required: setup.required,
                multiple: setup.multiple,
                typeProperty: setup.typeProperty,
              },
            ];

            const contentList = [
              {
                [testSetup.key1]: setup.value,
                [testSetup.key2]: setup.value,
              },
            ];

            const expectContentList = [
              {
                [testSetup.key1]: setup.value,
                [testSetup.key2]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult);

            if (contentValidation.isValid)
              expect(contentValidation.data).toEqual(expectContentList);
          },
        );
      });

      describe("[Pass case] Control variables: field value without default value", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          required: false,
          multiple: false,
          typeProperty: {},
        };

        const TEST_SETUP = {
          key1: "key-1",
          key2: "key-2",
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Text,
              value: "hello",
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.TextArea,
              value: "text",
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.MarkdownText,
              value: "text",
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          // {
          //   setup: {
          //     ...COMMON_SETUP,
          //     type: SchemaFieldType.Date,
          //     value: "2025-12-01T00:00:00+09:00",
          //   },
          //   expectedResult: EXPECTED_RESULT,
          // },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Bool,
              value: false,
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Integer,
              value: 1,
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Number,
              value: 1.5,
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.URL,
              value: "https://hello.com/",
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Asset,
              value: "id1",
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
          // {
          //   setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryObject },
          //   expectedResult: EXPECTED_RESULT,
          // },
          // {
          //   setup: { ...COMMON_SETUP, type: SchemaFieldType.GeometryEditor },
          //   expectedResult: EXPECTED_RESULT,
          // },
        ])(
          "$setup.type field use value instead of default value",
          async ({ setup, testSetup, expectedResult }) => {
            const fields = [
              {
                ...setup,
                key: testSetup.key1,
              },
              {
                ...setup,
                key: testSetup.key2,
              },
            ];

            const contentList = [
              {
                [testSetup.key1]: setup.value,
                [testSetup.key2]: setup.value,
              },
            ];

            const expectContentList = [
              {
                [testSetup.key1]: setup.value,
                [testSetup.key2]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult);

            if (contentValidation.isValid)
              expect(contentValidation.data).toEqual(expectContentList);
          },
        );
      });

      describe("[Pass case] Control variables: field value with default value (select field)", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          required: false,
          multiple: false,
          typeProperty: {
            values: ["red", "blue", "green"],
            selectDefaultValue: "blue",
          },
        };

        const TEST_SETUP = {
          key1: "key-1",
          key2: "key-2",
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Select,
              value: "green",
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
        ])(
          "$setup.type field auto fill value with default value",
          async ({ setup, testSetup, expectedResult }) => {
            const fields = [
              {
                ...setup,
                key: testSetup.key1,
              },
              {
                ...setup,
                key: testSetup.key2,
              },
            ];

            const contentList = [
              {
                [testSetup.key1]: setup.value,
              },
            ];

            const expectContentList = [
              {
                [testSetup.key1]: setup.value,
                [testSetup.key2]: setup.typeProperty.selectDefaultValue,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult);

            if (contentValidation.isValid) {
              expect(contentValidation.data).toEqual(expectContentList);
            }
          },
        );
      });

      describe("[Pass case] Control variables: field value without default value (select field)", () => {
        const COMMON_SETUP = {
          ...DEFAULT_COMMON_FIELD,
          required: false,
          multiple: false,
          typeProperty: {
            values: ["red", "blue", "green"],
          },
        };

        const TEST_SETUP = {
          key1: "key-1",
          key2: "key-2",
        };

        const EXPECTED_RESULT = true;

        test.each([
          {
            setup: {
              ...COMMON_SETUP,
              type: SchemaFieldType.Select,
              value: "green",
            },
            testSetup: TEST_SETUP,
            expectedResult: EXPECTED_RESULT,
          },
        ])(
          "$setup.type field auto fill value without default value",
          async ({ setup, testSetup, expectedResult }) => {
            const fields = [
              {
                ...setup,
                key: testSetup.key1,
              },
              {
                ...setup,
                key: testSetup.key2,
              },
            ];

            const contentList = [
              {
                [testSetup.key1]: setup.value,
              },
            ];

            const expectContentList = [
              {
                [testSetup.key1]: setup.value,
              },
            ];

            const contentValidation = await ImportContentUtils.validateContent(
              await parseAsImportedJSON(contentList),
              fields,
              "JSON",
              Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
            );
            expect(contentValidation.isValid).toBe(expectedResult);

            if (contentValidation.isValid) {
              expect(contentValidation.data).toEqual(expectContentList);
            }
          },
        );
      });
    });

    describe("GeometryObject supportedTypes validation", () => {
      test("[Fail case] invalid supportedTypes causes typeMismatch", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.GeometryObject,
            key: "geo-key",
            required: true,
            multiple: false,
            typeProperty: {
              objectSupportedTypes: ["INVALID_TYPE"] as unknown as ObjectSupportedType[],
            },
          },
        ];

        const contentList = [
          {
            "geo-key": Test.GEO_JSON_POINT,
          },
        ];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.typeMismatchFieldKeys.size).toBeGreaterThanOrEqual(1);
        }
      });

      test("[Fail case] supported type out of range causes outOfRange", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.GeometryObject,
            key: "geo-key",
            required: true,
            multiple: false,
            typeProperty: {
              objectSupportedTypes: ["POLYGON"] as ObjectSupportedType[],
            },
          },
        ];

        const contentList = [
          {
            "geo-key": Test.GEO_JSON_POINT,
          },
        ];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.outOfRangeFieldKeys.has("geo-key")).toBe(true);
        }
      });
    });

    describe("GeometryEditor editorSupportedTypes validation", () => {
      test("[Fail case] invalid editorSupportedTypes causes typeMismatch", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.GeometryEditor,
            key: "geo-editor-key",
            required: true,
            multiple: false,
            typeProperty: {
              editorSupportedTypes: ["INVALID_TYPE"] as unknown as EditorSupportedType[],
            },
          },
        ];

        const contentList = [
          {
            "geo-editor-key": Test.GEO_JSON_POINT,
          },
        ];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.typeMismatchFieldKeys.size).toBeGreaterThanOrEqual(1);
        }
      });

      test("[Fail case] editor supported type out of range causes outOfRange", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.GeometryEditor,
            key: "geo-editor-key",
            required: true,
            multiple: false,
            typeProperty: {
              editorSupportedTypes: ["POLYGON"] as EditorSupportedType[],
            },
          },
        ];

        const contentList = [
          {
            "geo-editor-key": Test.GEO_JSON_POINT,
          },
        ];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.outOfRangeFieldKeys.has("geo-editor-key")).toBe(true);
        }
      });
    });

    describe("Error categorization paths", () => {
      test("too_big array (exceedLimit) is categorized correctly", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.Text,
            key: "text-key",
            required: false,
            multiple: false,
            typeProperty: {},
          },
        ];

        const contentList = [{ "text-key": "a" }, { "text-key": "b" }];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          1,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.exceedLimit).toBe(true);
        }
      });

      test("invalid_union for select out of range", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.Select,
            key: "select-key",
            required: true,
            multiple: false,
            typeProperty: {
              values: ["red", "green", "blue"],
            },
          },
        ];

        const contentList = [{ "select-key": "yellow" }];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.outOfRangeFieldKeys.has("select-key")).toBe(true);
        }
      });

      test("URL format error is categorized as typeMismatch", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.URL,
            key: "url-key",
            required: true,
            multiple: false,
            typeProperty: {},
          },
        ];

        const contentList = [{ "url-key": "not-a-url" }];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.typeMismatchFieldKeys.has("url-key")).toBe(true);
        }
      });

      test("multiple fields with different error types", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.Text,
            key: "text-key",
            required: true,
            multiple: false,
            typeProperty: { maxLength: 5 },
          },
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.Bool,
            key: "bool-key",
            required: true,
            multiple: false,
            typeProperty: {},
          },
        ];

        const contentList = [{ "text-key": "toolong", "bool-key": "not-a-bool" }];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.outOfRangeFieldKeys.has("text-key")).toBe(true);
          expect(contentValidation.error.typeMismatchFieldKeys.has("bool-key")).toBe(true);
        }
      });

      test("too_small number is categorized as outOfRange", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.Integer,
            key: "int-key",
            required: true,
            multiple: false,
            typeProperty: { min: 10 },
          },
        ];

        const contentList = [{ "int-key": 5 }];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.outOfRangeFieldKeys.has("int-key")).toBe(true);
        }
      });

      test("invalid_union missing key categorized as typeMismatch for Select", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.Select,
            key: "select-key",
            required: true,
            multiple: false,
            typeProperty: { values: ["a", "b", "c"] },
          },
        ];

        // key absent from content row
        const contentList = [{ "other-key": "a" }];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.typeMismatchFieldKeys.has("select-key")).toBe(true);
          expect(contentValidation.error.outOfRangeFieldKeys.has("select-key")).toBe(false);
        }
      });

      test("multiple errors on same field across rows", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.Integer,
            key: "int-key",
            required: true,
            multiple: false,
            typeProperty: { min: 0, max: 100 },
          },
        ];

        const contentList = [{ "int-key": -5 }, { "int-key": 200 }];

        // zod >=4.6 skips element validation once the array max check fails
        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          contentList.length,
        );

        expect(contentValidation.isValid).toBe(false);

        if (!contentValidation.isValid) {
          expect(contentValidation.error.outOfRangeFieldKeys.has("int-key")).toBe(true);
        }
      });

      test("unknown field type (no classifier) is silently ignored", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.Text,
            key: "text-key",
            required: true,
            multiple: false,
            typeProperty: {},
          },
        ];

        // content has a field not in the schema — validation passes because
        // z.object is not strict; the unknown field is simply ignored
        const contentList = [{ "text-key": "valid", "unknown-key": 12345 }];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(true);
      });
    });

    describe("sourceFormat variations", () => {
      test("CSV sourceFormat skips GeometryObject validation", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.GeometryObject,
            key: "geo-key",
            required: true,
            multiple: false,
            typeProperty: {
              objectSupportedTypes: ["POINT"] as ObjectSupportedType[],
            },
          },
        ];

        // Fixture is deliberately not routed through parseAsImportedJSON: this
        // test exercises the CSV sourceFormat path, which never goes through
        // ObjectUtils.parseJSON in production (CSV import uses Papa.parse).
        const contentList = [{ "geo-key": "some-string" }];

        const contentValidation = await ImportContentUtils.validateContent(
          contentList,
          fields,
          "CSV",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(true);
      });

      test("CSV sourceFormat skips GeometryEditor validation", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.GeometryEditor,
            key: "geo-editor-key",
            required: true,
            multiple: false,
            typeProperty: {
              editorSupportedTypes: ["POINT"] as EditorSupportedType[],
            },
          },
        ];

        // Fixture is deliberately not routed through parseAsImportedJSON: this
        // test exercises the CSV sourceFormat path, which never goes through
        // ObjectUtils.parseJSON in production (CSV import uses Papa.parse).
        const contentList = [{ "geo-editor-key": "some-string" }];

        const contentValidation = await ImportContentUtils.validateContent(
          contentList,
          fields,
          "CSV",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(true);
      });
    });

    describe("Edge cases", () => {
      test("empty content list is valid", async () => {
        const fields = [
          {
            ...DEFAULT_COMMON_FIELD,
            type: SchemaFieldType.Text,
            key: "text-key",
            required: true,
            multiple: false,
            typeProperty: {},
          },
        ];

        const contentList: Record<string, unknown>[] = [];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(true);
      });

      test("empty fields list is valid", async () => {
        const fields: Field[] = [];

        const contentList = [{ "some-key": "some-value" }];

        const contentValidation = await ImportContentUtils.validateContent(
          await parseAsImportedJSON(contentList),
          fields,
          "JSON",
          Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
        );

        expect(contentValidation.isValid).toBe(true);
      });
    });
  });

  describe("Test convertCSVToJSON method", () => {
    test("[Pass case] valid CSV string returns parsed data", async () => {
      const csvString = "name,age\nAlice,30\nBob,25";

      const result = await ImportContentUtils.convertCSVToJSON(csvString);

      expect(result.isValid).toBe(true);

      if (result.isValid) {
        expect(result.data).toEqual([
          { name: "Alice", age: 30 },
          { name: "Bob", age: 25 },
        ]);
      }
    });

    test("[Pass case] empty CSV with header only", async () => {
      const csvString = "name,age";

      const result = await ImportContentUtils.convertCSVToJSON(csvString);

      expect(result.isValid).toBe(true);

      if (result.isValid) {
        expect(result.data).toEqual([]);
      }
    });
  });

  describe("Test convertGeoJSONToJSON method", () => {
    test("[Pass case] valid FeatureCollection returns properties", async () => {
      const geoJSON: GeoJSON = {
        type: "FeatureCollection",
        features: [
          {
            type: "Feature",
            geometry: { type: "Point", coordinates: [0, 0] },
            properties: { name: "Test" },
          },
        ],
      };

      const result = await ImportContentUtils.convertGeoJSONToJSON(geoJSON);

      expect(result.isValid).toBe(true);

      if (result.isValid) {
        expect(result.data).toEqual([{ name: "Test" }]);
      }
    });

    test("[Fail case] non-FeatureCollection returns error", async () => {
      const geoJSON: GeoJSON = {
        type: "Point",
        coordinates: [0, 0],
      };

      const result = await ImportContentUtils.convertGeoJSONToJSON(geoJSON);

      expect(result.isValid).toBe(false);

      if (!result.isValid) {
        expect(result.error).toBe("Not feature collection");
      }
    });

    test("[Fail case] GeometryCollection is not a FeatureCollection", async () => {
      const geoJSON: GeoJSON = {
        type: "GeometryCollection",
        geometries: [{ type: "Point", coordinates: [0, 0] }],
      };

      const result = await ImportContentUtils.convertGeoJSONToJSON(geoJSON);

      expect(result.isValid).toBe(false);

      if (!result.isValid) {
        expect(result.error).toBe("Not feature collection");
      }
    });

    test("[Pass case] features with null properties are excluded", async () => {
      const geoJSON: GeoJSON = {
        type: "FeatureCollection",
        features: [
          {
            type: "Feature",
            geometry: { type: "Point", coordinates: [0, 0] },
            properties: { name: "Keep" },
          },
          {
            type: "Feature",
            geometry: { type: "Point", coordinates: [1, 1] },
            properties: null,
          },
        ],
      };

      const result = await ImportContentUtils.convertGeoJSONToJSON(geoJSON);

      expect(result.isValid).toBe(true);

      if (result.isValid) {
        expect(result.data).toEqual([{ name: "Keep" }]);
      }
    });
  });

  describe("Test getUIMetadata method", () => {
    test.each([
      { hasContentCreateRight: true, hasModelFields: true, expected: false },
      { hasContentCreateRight: true, hasModelFields: false, expected: true },
      { hasContentCreateRight: false, hasModelFields: true, expected: true },
      { hasContentCreateRight: false, hasModelFields: false, expected: true },
    ])(
      "hasContentCreateRight: $hasContentCreateRight, hasModelFields: $hasModelFields, expected: $expected",
      ({ hasContentCreateRight, hasModelFields, expected }) => {
        const result = ImportContentUtils.getUIMetadata({ hasContentCreateRight, hasModelFields });

        expect(result.shouldDisable).toEqual(expected);
      },
    );

    test("reader gets tooltip message", () => {
      const result = ImportContentUtils.getUIMetadata({
        hasContentCreateRight: false,
        hasModelFields: true,
      });

      expect(result.tooltipMessage).toBeDefined();
      expect(result.tooltipMessage).toContain("Reader");
    });

    test("no schema gets tooltip message", () => {
      const result = ImportContentUtils.getUIMetadata({
        hasContentCreateRight: true,
        hasModelFields: false,
      });

      expect(result.tooltipMessage).toBeDefined();
      expect(result.tooltipMessage).toContain("schema");
    });

    test("fully enabled returns undefined tooltip", () => {
      const result = ImportContentUtils.getUIMetadata({
        hasContentCreateRight: true,
        hasModelFields: true,
      });

      expect(result.tooltipMessage).toBeUndefined();
    });
  });

  describe("[Fail case] Inverted min/max range", () => {
    test("C1: Integer field with max <= min produces validation error", async () => {
      const fields = [
        {
          ...DEFAULT_COMMON_FIELD,
          type: SchemaFieldType.Integer,
          key: "int-field",
          required: true,
          multiple: false,
          typeProperty: { min: 100, max: 50 },
        },
      ];

      const contentList = [{ "int-field": 75 }];

      const result = await ImportContentUtils.validateContent(
        await parseAsImportedJSON(contentList),
        fields,
        "JSON",
        Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
      );
      expect(result.isValid).toBe(false);
      if (!result.isValid) {
        expect(result.error.zodIssues.length).toBeGreaterThan(0);
      }
    });

    test("C2: Number field with max <= min produces validation error", async () => {
      const fields = [
        {
          ...DEFAULT_COMMON_FIELD,
          type: SchemaFieldType.Number,
          key: "num-field",
          required: true,
          multiple: false,
          typeProperty: { min: 100.5, max: 50.5 },
        },
      ];

      const contentList = [{ "num-field": 75.0 }];

      const result = await ImportContentUtils.validateContent(
        await parseAsImportedJSON(contentList),
        fields,
        "JSON",
        Test.IMPORT.TEST_MAX_CONTENT_RECORDS,
      );
      expect(result.isValid).toBe(false);
      if (!result.isValid) {
        expect(result.error.zodIssues.length).toBeGreaterThan(0);
      }
    });

    test("C3: convertCSVToJSON with empty CSV string returns empty data", async () => {
      const result = await ImportContentUtils.convertCSVToJSON("");
      expect(result.isValid).toBe(true);
      if (result.isValid) {
        expect(result.data).toEqual([]);
      }
    });
  });
});
