/* eslint-disable @typescript-eslint/no-extraneous-class */
// Test ids and mock data shared by unit tests, components, and e2e tests.
// Keep this module free of DOM/testing-library imports — e2e (Playwright/Node)
// imports it, and @testing-library/react cannot load outside a browser-like env.
import type {
  GeoJSONGeometryCollection,
  GeoJSONLineString,
  GeoJSONMultiPoint,
  GeoJSONMultiPolygon,
  GeoJSONPoint,
  GeoJSONPolygon,
} from "zod-geojson";

import type { RcFile } from "@reearth-cms/components/atoms/Upload";
import { SchemaFieldType } from "@reearth-cms/components/molecules/Schema/types";

export abstract class Test {
  public static createMockRcFile(
    options: { name?: string; type?: string; uid?: string } = {},
  ): RcFile {
    const { name = "test-file.png", type = "image/png", uid = "-1" } = options;

    const file = new File(["file content"], name, { type });

    const rcFile = file as RcFile;
    rcFile.uid = uid;
    return rcFile;
  }

  public static readonly IMPORT = {
    TEST_MAX_CONTENT_RECORDS: 1,
  };

  public static readonly GEO_JSON_POINT: GeoJSONPoint = {
    type: "Point",
    coordinates: [139.6917, 35.6895],
  };

  public static readonly GEO_JSON_MULTI_POINT: GeoJSONMultiPoint = {
    type: "MultiPoint",
    coordinates: [
      [139.6917, 35.6895],
      [139.7673, 35.6812],
      [139.7514, 35.6938],
    ],
  };

  public static readonly GEO_JSON_LINE_STRING: GeoJSONLineString = {
    type: "LineString",
    coordinates: [
      [139.6917, 35.6895],
      [139.7673, 35.6812],
      [139.7514, 35.6938],
      [139.7026, 35.658],
    ],
  };

  public static readonly GEO_JSON_LINE_STRING_WITH_BBOX: GeoJSONLineString = {
    type: "LineString",
    coordinates: [
      [139.6917, 35.6895],
      [139.7673, 35.6812],
    ],
    bbox: [139.6917, 35.6812, 139.7673, 35.6895],
  };

  public static readonly GEO_JSON_POINT_WITH_ALTITUDE: GeoJSONPoint = {
    type: "Point",
    coordinates: [139.6917, 35.6895, 50],
  };

  public static readonly GEO_JSON_LINE_STRING_WITH_ALTITUDE: GeoJSONLineString = {
    type: "LineString",
    coordinates: [
      [139.6917, 35.6895, 10],
      [139.7673, 35.6812, 40],
    ],
  };

  public static readonly GEO_JSON_LINE_STRING_WITH_ALTITUDE_AND_BBOX: GeoJSONLineString = {
    type: "LineString",
    coordinates: [
      [139.6917, 35.6895, 10],
      [139.7673, 35.6812, 40],
    ],
    bbox: [139.6917, 35.6812, 10, 139.7673, 35.6895, 40],
  };

  public static readonly GEO_JSON_MULTI_LINE_STRING = {
    type: "MultiLineString",
    coordinates: [
      [
        [139.6917, 35.6895],
        [139.7673, 35.6812],
      ],
      [
        [139.7514, 35.6938],
        [139.7026, 35.658],
      ],
    ],
  };

  public static readonly GEO_JSON_POLYGON: GeoJSONPolygon = {
    type: "Polygon",
    coordinates: [
      [
        [139.6917, 35.6895],
        [139.7673, 35.6812],
        [139.7514, 35.6938],
        [139.7026, 35.658],
        [139.6917, 35.6895],
      ],
    ],
  };

  public static readonly GEO_JSON_POLYGON_WITH_HOLE: GeoJSONPolygon = {
    type: "Polygon",
    coordinates: [
      [
        [139.69, 35.65],
        [139.78, 35.65],
        [139.78, 35.71],
        [139.69, 35.71],
        [139.69, 35.65],
      ],
      [
        [139.72, 35.67],
        [139.75, 35.67],
        [139.75, 35.69],
        [139.72, 35.69],
        [139.72, 35.67],
      ],
    ],
  };

  public static readonly GEO_JSON_MULTI_POLYGON: GeoJSONMultiPolygon = {
    type: "MultiPolygon",
    coordinates: [
      [
        [
          [102.0, 2.0],
          [103.0, 2.0],
          [103.0, 3.0],
          [102.0, 3.0],
          [102.0, 2.0],
        ],
      ],
      [
        [
          [100.0, 0.0],
          [101.0, 0.0],
          [101.0, 1.0],
          [100.0, 1.0],
          [100.0, 0.0],
        ],
        [
          [100.2, 0.2],
          [100.8, 0.2],
          [100.8, 0.8],
          [100.2, 0.8],
          [100.2, 0.2],
        ],
      ],
    ],
  };

  public static readonly GEO_JSON_GEO_COLLECTION: GeoJSONGeometryCollection = {
    type: "GeometryCollection",
    geometries: [
      { type: "Point", coordinates: [100.0, 0.0] },
      {
        type: "LineString",
        coordinates: [
          [101.0, 0.0],
          [102.0, 1.0],
        ],
      },
    ],
  };

  public static getDataTestIdFromSchemaFieldType(fieldType: SchemaFieldType) {
    switch (fieldType) {
      case SchemaFieldType.Text:
        return DATA_TEST_ID.FieldList__Text;
      case SchemaFieldType.TextArea:
        return DATA_TEST_ID.FieldList__TextArea;
      case SchemaFieldType.MarkdownText:
        return DATA_TEST_ID.FieldList__MarkdownText;
      case SchemaFieldType.Asset:
        return DATA_TEST_ID.FieldList__Asset;
      case SchemaFieldType.Date:
        return DATA_TEST_ID.FieldList__Date;
      case SchemaFieldType.Bool:
        return DATA_TEST_ID.FieldList__Bool;
      case SchemaFieldType.Select:
        return DATA_TEST_ID.FieldList__Select;
      case SchemaFieldType.Tag:
        return DATA_TEST_ID.FieldList__Tag;
      case SchemaFieldType.Integer:
        return DATA_TEST_ID.FieldList__Integer;
      case SchemaFieldType.Number:
        return DATA_TEST_ID.FieldList__Number;
      case SchemaFieldType.Reference:
        return DATA_TEST_ID.FieldList__Reference;
      case SchemaFieldType.Checkbox:
        return DATA_TEST_ID.FieldList__Checkbox;
      case SchemaFieldType.URL:
        return DATA_TEST_ID.FieldList__URL;
      case SchemaFieldType.Group:
        return DATA_TEST_ID.FieldList__Group;
      case SchemaFieldType.GeometryObject:
        return DATA_TEST_ID.FieldList__GeometryObject;
      case SchemaFieldType.GeometryEditor:
        return DATA_TEST_ID.FieldList__GeometryEditor;
      case SchemaFieldType.Geometry:
        return DATA_TEST_ID.FieldList__Geometry;
    }
  }
}

// NOTE: use enum instead of object, easier for checking duplicate keys & values at the same time
// Naming convention: Component__Element (inspired by BEM with PascalCase)
export enum DATA_TEST_ID {
  // ModelCard
  ModelCard__MiscIcon = "ModelCard__MiscIcon",
  ModelCard__FileOperationIcon = "ModelCard__FileOperationIcon",

  ModelCard__MiscEdit = "ModelCard__MiscEdit",
  ModelCard__FileOperationImport = "ModelCard__FileOperationImport",
  ModelCard__FileOperationExport = "ModelCard__FileOperationExport",
  ModelCard__MiscDelete = "ModelCard__MiscDelete",

  ModelCard__MiscImportSchema = "ModelCard__MiscImportSchema",
  ModelCard__MiscImportContent = "ModelCard__MiscImportContent",

  ModelCard__FileOperationExportSchema = "ModelCard__FileOperationExportSchema",
  ModelCard__FileOperationExportContent = "ModelCard__FileOperationExportContent",
  ModelCard__FileOperationExportContentJSON = "ModelCard__FileOperationExportContentJSON",
  ModelCard__FileOperationExportContentCSV = "ModelCard__FileOperationExportContentCSV",
  ModelCard__FileOperationExportContentGeoJSON = "ModelCard__FileOperationExportContentGeoJSON",

  // Schema
  Schema__ImportSchemaButton = "Schema__ImportSchemaButton",
  Schema__DeprecatedFieldPopConfirm__UseReplacementButton = "Schema__DeprecatedFieldPopConfirm__UseReplacementButton",
  Schema__DeprecatedFieldPopConfirm__ContinueButton = "Schema__DeprecatedFieldPopConfirm__ContinueButton",

  // ModelFieldList
  ModelFieldList__ImportSchemaButton = "ModelFieldList__ImportSchemaButton",

  // FileSelectionStep
  FileSelectionStep__FileSelectLoadingWrapper = "FileSelectionStep__FileSelectLoadingWrapper",
  FileSelectionStep__FileSelect = "FileSelectionStep__FileSelect",

  // SchemaPreviewStep
  SchemaPreviewStep__Wrapper = "SchemaPreviewStep__Wrapper",
  SchemaPreviewStep__DeprecatedFieldsAlert = "SchemaPreviewStep__DeprecatedFieldsAlert",
  SchemaPreviewStep__PreviewFieldList = "SchemaPreviewStep__PreviewFieldList",
  SchemaPreviewStep__PreviewSkipCheckbox = "SchemaPreviewStep__PreviewSkipCheckbox",
  SchemaPreviewStep__PreviewSkipAllCheckbox = "SchemaPreviewStep__PreviewSkipAllCheckbox",

  // ImportSchemaModal
  ImportSchemaModal__ImportButton = "ImportSchemaModal__ImportButton",

  // Import content modal
  ContentImportModal__FileSelect = "ContentImportModal__FileSelect",
  ContentImportModal__LoadingWrapper = "ContentImportModal__LoadingWrapper",
  ContentImportModal__ErrorWrapper = "ContentImportModal__ErrorWrapper",
  ContentImportModal__ErrorIcon = "ContentImportModal__ErrorIcon",
  ContentImportModal__ErrorTitle = "ContentImportModal__ErrorTitle",
  ContentImportModal__ErrorDescription = "ContentImportModal__ErrorDescription",
  ContentImportModal__ErrorHint = "ContentImportModal__ErrorHint",

  // Uploader component
  Uploader__Wrapper = "Uploader__Wrapper",
  Uploader__UploadIcon = "Uploader__UploadIcon",
  Uploader__Card = "Uploader__Card",
  Uploader__CardHead = "Uploader__CardHead",
  Uploader__CardBody = "Uploader__CardBody",
  Uploader__CardTitle = "Uploader__CardTitle",
  Uploader__CardTitleSuffix = "Uploader__CardTitleSuffix",
  Uploader__CancelAllIcon = "Uploader__CancelAllIcon",
  Uploader__MinimizeIcon = "Uploader__MinimizeIcon",
  Uploader__CompleteIcon = "Uploader__CompleteIcon",

  // QueueItem
  QueueItem__Wrapper = "QueueItem__Wrapper",
  QueueItem__RetryIcon = "QueueItem__RetryIcon",
  QueueItem__CancelIcon = "QueueItem__CancelIcon",
  QueueItem__ErrorIcon = "QueueItem__ErrorIcon",
  QueueItem__ProgressBar = "QueueItem__ProgressBar",
  QueueItem__FileLink = "QueueItem__FileLink",
  QueueItem__ErrorMessage = "QueueItem__ErrorMessage",
  QueueItem__WarningIcon = "QueueItem__WarningIcon",
  QueueItem__WarningMessage = "QueueItem__WarningMessage",
  QueueItem__ViewDetailsLink = "QueueItem__ViewDetailsLink",
  QueueItem__ImportedCount = "QueueItem__ImportedCount",

  // ImportResultContent
  ImportResultContent__Summary = "ImportResultContent__Summary",
  ImportResultContent__Table = "ImportResultContent__Table",

  // WorkspaceHeader
  WorkspaceHeader__ProjectSortSelect = "WorkspaceHeader__ProjectSortSelect",

  // Header
  Header__Logo = "Header__Logo",
  Header__WorkspaceTrigger = "Header__WorkspaceTrigger",
  Header__WorkspaceMenu__CurrentWorkspace = "Header__WorkspaceMenu__CurrentWorkspace",
  Header__WorkspaceMenu__NewWorkspace = "Header__WorkspaceMenu__NewWorkspace",
  Header__WorkspaceMenu__WorkspaceSettings = "Header__WorkspaceMenu__WorkspaceSettings",
  Header__WorkspaceMenu__Members = "Header__WorkspaceMenu__Members",
  Header__DocumentationButton = "Header__DocumentationButton",
  Header__IntegrationButton = "Header__IntegrationButton",
  Header__IntegrationMenu__Integrations = "Header__IntegrationMenu__Integrations",
  Header__IntegrationMenu__MyIntegrations = "Header__IntegrationMenu__MyIntegrations",
  Header__SettingsButton = "Header__SettingsButton",
  Header__AccountTrigger = "Header__AccountTrigger",
  Header__AccountMenu__AccountSettings = "Header__AccountMenu__AccountSettings",
  Header__AccountMenu__ShareFeedback = "Header__AccountMenu__ShareFeedback",
  Header__AccountMenu__CookiePolicy = "Header__AccountMenu__CookiePolicy",
  Header__AccountMenu__Logout = "Header__AccountMenu__Logout",

  // WorkspaceCreationModal
  WorkspaceCreationModal__SubmitButton = "WorkspaceCreationModal__SubmitButton",

  // ProjectMenu
  ProjectMenu__ProjectSettings = "ProjectMenu__ProjectSettings",

  // GeneralForm (ProjectSettings)
  ProjectSettings__GeneralForm__NameInput = "ProjectSettings__GeneralForm__NameInput",
  ProjectSettings__GeneralForm__DescriptionInput = "ProjectSettings__GeneralForm__DescriptionInput",

  // AppLauncher
  AppLauncher__Trigger = "AppLauncher__Trigger",
  AppLauncher__Dashboard = "AppLauncher__Dashboard",
  AppLauncher__Visualizer = "AppLauncher__Visualizer",
  AppLauncher__Cms = "AppLauncher__Cms",
  AppLauncher__Flow = "AppLauncher__Flow",
  AppLauncher__Navara = "AppLauncher__Navara",
  AppLauncher__Terrain = "AppLauncher__Terrain",
  AppLauncher__Buildings = "AppLauncher__Buildings",
  AppLauncher__Papers = "AppLauncher__Papers",
  AppLauncher__Home = "AppLauncher__Home",
  AppLauncher__Community = "AppLauncher__Community",

  // Versions
  Versions__RequestStatus = "Versions__RequestStatus",

  // Form (MyIntegrations)
  MyIntegrations__Settings__Form__TokenCopyButton = "MyIntegrations__Settings__Form__TokenCopyButton",
  MyIntegrations__Settings__Form__CodeExampleCopyButton = "MyIntegrations__Settings__Form__CodeExampleCopyButton",

  // Webhook (MyIntegrations)
  MyIntegrations__Webhook__Card__SettingsButton = "MyIntegrations__Webhook__Card__SettingsButton",
  MyIntegrations__Webhook__Card__DeleteButton = "MyIntegrations__Webhook__Card__DeleteButton",

  //  DangerZone (MyIntegrations)
  MyIntegrations__Settings__DangerZone__RemoveIntegrationButton = "MyIntegrations__Settings__DangerZone__RemoveIntegrationButton",
  MyIntegrations__Settings__DangerZone__ConfirmRemoveIntegrationButton = "MyIntegrations__Settings__DangerZone__ConfirmRemoveIntegrationButton",

  // DangerZone (ProjectSettings)
  ProjectSettings__DangerZone__DeleteProjectButton = "ProjectSettings__DangerZone__DeleteProjectButton",
  ProjectSettings__DangerZone__ConfirmDeleteProjectButton = "ProjectSettings__DangerZone__ConfirmDeleteProjectButton",

  // ModelFieldList
  ModelFieldList__ConfirmDeleteFieldButton = "ModelFieldList__ConfirmDeleteFieldButton",

  // FieldList
  FieldList__Text = "FieldList__Text",
  FieldList__TextArea = "FieldList__TextArea",
  FieldList__MarkdownText = "FieldList__MarkdownText",
  FieldList__Asset = "FieldList__Asset",
  FieldList__Date = "FieldList__Date",
  FieldList__Bool = "FieldList__Bool",
  FieldList__Select = "FieldList__Select",
  FieldList__Tag = "FieldList__Tag",
  FieldList__Integer = "FieldList__Integer",
  FieldList__Number = "FieldList__Number",
  FieldList__Reference = "FieldList__Reference",
  FieldList__Checkbox = "FieldList__Checkbox",
  FieldList__URL = "FieldList__URL",
  FieldList__Group = "FieldList__Group",
  FieldList__GeometryObject = "FieldList__GeometryObject",
  FieldList__Geometry = "FieldList__Geometry",
  FieldList__GeometryEditor = "FieldList__GeometryEditor",

  // GeometryEditorV2
  GeometryFieldPreview__AddButton = "GeometryFieldPreview__AddButton",
  GeometryFieldPreview__EditButton = "GeometryFieldPreview__EditButton",
  GeometryFieldPreview__ClearButton = "GeometryFieldPreview__ClearButton",
  GeometryFieldPreview__ClearConfirmButton = "GeometryFieldPreview__ClearConfirmButton",
  GeometryEditor__Root = "GeometryEditor__Root",
  GeometryEditor__SidePanelToggle = "GeometryEditor__SidePanelToggle",
  GeometryEditor__ApplyButton = "GeometryEditor__ApplyButton",
  GeometryEditor__CancelButton = "GeometryEditor__CancelButton",
  GeometryEditor__ToolPoint = "GeometryEditor__ToolPoint",
  GeometryEditor__Map = "GeometryEditor__Map",
  GeometryEditor__ShapeRow = "GeometryEditor__ShapeRow",
  GeometryEditor__GeoJsonToggle = "GeometryEditor__GeoJsonToggle",
  GeometryEditor__GeoJsonEditor = "GeometryEditor__GeoJsonEditor",
  GeometryEditor__GeoJsonCopyButton = "GeometryEditor__GeoJsonCopyButton",
  GeometryMiniMap__Map = "GeometryMiniMap__Map",

  // Content list page
  Content__List__ImportContentButton = "Content__List__ImportContentButton",
  Content__List__ItemFieldPopoverIcon = "Content__List__ItemFieldPopoverIcon",
  Content__List__ItemFieldPopoverContent = "Content__List__ItemFieldPopoverContent",

  // ApiDocs
  ApiDocs__ApiDocsWrapper = "ApiDocs__ApiDocsWrapper",
}
