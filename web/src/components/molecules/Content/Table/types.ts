import type { StretchColumn } from "@reearth-cms/components/atoms/ProTable";
import type { ContentTableField } from "@reearth-cms/components/molecules/Content/types";
import type { SchemaFieldType, TypeProperty } from "@reearth-cms/components/molecules/Schema/types";
import type {
  BasicOperator,
  BoolOperator,
  NullableOperator,
  NumberOperator,
  TimeOperator,
  StringOperator,
  MultipleOperator,
  FieldType as ColumnType,
} from "@reearth-cms/components/molecules/View/types";
import type { Member } from "@reearth-cms/components/molecules/Workspace/types";
import type { AntdColor } from "@reearth-cms/utils/style";

export type ColorType =
  typeof AntdColor.GREY.GREY_0 | typeof AntdColor.GREEN.GREEN_5 | typeof AntdColor.ORANGE.ORANGE_5;
export type StateType = "DRAFT" | "PUBLIC" | "REVIEW";

export type DefaultFilterValueType = {
  operatorType: string;
  operator: Operator;
  value?: string;
};

export type FilterType = SchemaFieldType | "Person";

export type DropdownFilterType = {
  dataIndex: string | string[];
  title: string;
  type: FilterType;
  typeProperty: { values?: string[]; tags?: { color: string; id: string; name: string }[] };
  members: Member[];
  id: string;
  multiple: boolean;
  required: boolean;
  // Position of the condition in the view's filter this dropdown was built from. Unset for a filter
  // added in the toolbar that has not been applied yet.
  conditionIndex?: number;
};

export type Operator =
  | BasicOperator
  | BoolOperator
  | NullableOperator
  | NumberOperator
  | TimeOperator
  | StringOperator
  | MultipleOperator;

export type ExtendedColumns = StretchColumn<ContentTableField> & {
  type?: SchemaFieldType | "Person";
  fieldType: ColumnType | "EDIT_ICON" | "commentsCount";
  sortOrder?: "descend" | "ascend" | null;
  typeProperty?: TypeProperty;
  required?: boolean;
  multiple?: boolean;
};
