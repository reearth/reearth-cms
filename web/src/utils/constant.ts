import {
  ExportSchemaFieldType,
  SchemaFieldType,
} from "@reearth-cms/components/molecules/Schema/types";

const IGNORE_FIELD_TYPES_COMMON = new Set<SchemaFieldType>([
  SchemaFieldType.Asset,
  SchemaFieldType.Group,
  SchemaFieldType.Reference,
  SchemaFieldType.GeometryEditor,
]);

/* eslint-disable @typescript-eslint/no-extraneous-class */
export abstract class Constant {
  // for project alias
  public static readonly PROJECT_ALIAS = {
    MIN_LENGTH: 5,
    MAX_LENGTH: 32,
  };

  public static readonly PROJECT_DESCRIPTION = {
    MAX_LENGTH: 500,
  };

  public static readonly KEY = {
    MAX_LENGTH: 32,
  };

  public static readonly IMPORT = {
    MAX_CONTENT_RECORDS: 50_000,
    MAX_FILE_SIZE_IN_MB: 100,
    GET_JOB_DELAY_TIME_IN_MS: 500,

    // import ignore field types by file format
    IGNORE_FIELD_TYPES_COMMON,
    IGNORE_FIELD_TYPES_JSON: IGNORE_FIELD_TYPES_COMMON,
    IGNORE_FIELD_TYPES_GEO_JSON: new Set<SchemaFieldType>([
      ...Array.from(IGNORE_FIELD_TYPES_COMMON),
      SchemaFieldType.Geometry,
      SchemaFieldType.GeometryObject,
    ]),
    IGNORE_FIELD_TYPES_GEO_CSV: new Set<SchemaFieldType>([
      ...Array.from(IGNORE_FIELD_TYPES_COMMON),
      SchemaFieldType.Geometry,
      SchemaFieldType.GeometryObject,
    ]),

    FIELD_TYPE_MAPPING: {
      [ExportSchemaFieldType.Text]: SchemaFieldType.Text,
      [ExportSchemaFieldType.TextArea]: SchemaFieldType.TextArea,
      [ExportSchemaFieldType.Markdown]: SchemaFieldType.MarkdownText,
      [ExportSchemaFieldType.Asset]: SchemaFieldType.Asset,
      [ExportSchemaFieldType.Datetime]: SchemaFieldType.Date,
      [ExportSchemaFieldType.Bool]: SchemaFieldType.Bool,
      [ExportSchemaFieldType.Select]: SchemaFieldType.Select,
      [ExportSchemaFieldType.Integer]: SchemaFieldType.Integer,
      [ExportSchemaFieldType.Number]: SchemaFieldType.Number,
      [ExportSchemaFieldType.URL]: SchemaFieldType.URL,
      [ExportSchemaFieldType.GeometryObject]: SchemaFieldType.GeometryObject,
      [ExportSchemaFieldType.GeometryEditor]: SchemaFieldType.GeometryEditor,
      [ExportSchemaFieldType.Geometry]: SchemaFieldType.Geometry,
    },
  };

  public static readonly PUBLIC_FILE = {
    IMPORT_CONTENT_CSV: "/templates/import-content-template.csv",
    IMPORT_CONTENT_JSON: "/templates/import-content-template.json",
    IMPORT_CONTENT_GEO_JSON: "/templates/import-content-template.geojson",
    IMPORT_SCHEMA_JSON: "/templates/import-schema-template.json",
  };

  public static readonly LOCAL_STORAGE_KEY = {
    // Both geometry editors read it, so "Do not show this again" applies to either.
    DISABLE_GEOMETRY_WARNING: "disableGeometryWarning",
  };

  public static readonly IS_DEV: boolean =
    !process.env.NODE_ENV || process.env.NODE_ENV === "development";

  public static readonly PUBLIC_API_DOCS = {
    ja: "https://docs.reearth.io/ja/developer/cms/public-api-reference/",
    en: "https://docs.reearth.io/en/developer/cms/public-api-reference/",
  };

  public static readonly INTEGRATIONS_API_DOCS = {
    ja: "https://docs.reearth.io/ja/developer/cms/integration-api-reference/",
    en: "https://docs.reearth.io/en/developer/cms/integration-api-reference/",
  };

  public static readonly DOCUMENTATION = {
    CMS_USER_GUIDE: {
      ja: "https://docs.reearth.io/ja/cms/",
      en: "https://docs.reearth.io/en/cms/",
    },
    DEVELOPER_DOCS: {
      ja: "https://docs.reearth.io/ja/developer/cms/overview/",
      en: "https://docs.reearth.io/en/developer/cms/overview/",
    },
  };

  public static readonly FEEDBACK_URL =
    "https://eukarya.notion.site/9ab16e0fb1658205a79101c502280061";

  public static readonly SOCIAL_URLS = {
    DISCORD: "https://discord.com/invite/XJhYkQQDAu",
  };

  public static readonly MAP_ENGINE_URLS = {
    NAVARA: "https://navara.world/",
  };

  public static readonly DATA_SERVICE_URLS = {
    TERRAIN: "https://terrain.reearth.land/",
    BUILDINGS: "https://buildings.reearth.land/",
    PAPERS: "https://papers.reearth.land/",
  };
}
