import type { Field } from "@reearth-cms/components/molecules/Schema/types";
import { SchemaFieldType } from "@reearth-cms/components/molecules/Schema/types";

// eslint-disable-next-line @typescript-eslint/no-extraneous-class
export abstract class SchemaFieldUtils {
  public static readonly GEOMETRY_FIELD_TYPES: ReadonlySet<SchemaFieldType> =
    new Set<SchemaFieldType>([
      SchemaFieldType.Geometry,
      SchemaFieldType.GeometryObject,
      SchemaFieldType.GeometryEditor,
    ]);

  public static isGeometryType(type: SchemaFieldType): boolean {
    return SchemaFieldUtils.GEOMETRY_FIELD_TYPES.has(type);
  }

  public static countGeometryFields(fields: readonly Pick<Field, "type">[]): number {
    return fields.filter(field => SchemaFieldUtils.isGeometryType(field.type)).length;
  }
}
