import { useRef, useCallback } from "react";

import Form from "@reearth-cms/components/atoms/Form";
import GeometryEditorV2 from "@reearth-cms/components/molecules/Common/Form/GeometryEditorV2";
import ResponsiveHeight from "@reearth-cms/components/molecules/Content/Form/fields/ResponsiveHeight";
import type { FieldProps } from "@reearth-cms/components/molecules/Schema/types";
import { useT } from "@reearth-cms/i18n";

import FieldTitle from "../../FieldTitle";
import { requiredValidator } from "../utils";

const GeometryField: React.FC<FieldProps> = ({
  field,
  itemGroupId,
  disabled,
  itemHeights,
  onItemHeightChange,
}) => {
  const t = useT();
  const invalid = useRef(false);

  const handleValidityChange = useCallback((valid: boolean) => {
    invalid.current = !valid;
  }, []);

  return (
    <Form.Item
      extra={field.description}
      rules={[
        {
          required: field.required,
          validator: requiredValidator,
          message: t("Please input field!"),
        },
        {
          validator: async () => {
            return invalid.current ? Promise.reject() : Promise.resolve();
          },
        },
      ]}
      name={itemGroupId ? [field.id, itemGroupId] : field.id}
      label={<FieldTitle title={field.title} isUnique={field.unique} isTitle={field.isTitle} />}>
      {field.multiple ? (
        <ResponsiveHeight itemHeights={itemHeights} onItemHeightChange={onItemHeightChange}>
          <GeometryEditorV2
            title={field.title}
            multiple
            disabled={disabled}
            onValidityChange={handleValidityChange}
          />
        </ResponsiveHeight>
      ) : (
        <GeometryEditorV2
          title={field.title}
          multiple={false}
          disabled={disabled}
          onValidityChange={handleValidityChange}
        />
      )}
    </Form.Item>
  );
};

export default GeometryField;
