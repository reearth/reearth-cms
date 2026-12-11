import React, { useCallback, useRef } from "react";

import Form from "@reearth-cms/components/atoms/Form";
import GeometryEditorV2 from "@reearth-cms/components/molecules/Common/Form/GeometryEditorV2";
import { useT } from "@reearth-cms/i18n";

type Props = {
  multiple: boolean;
};

const GeometryField: React.FC<Props> = ({ multiple }) => {
  const t = useT();
  const invalid = useRef(false);

  const handleValidityChange = useCallback((valid: boolean) => {
    invalid.current = !valid;
  }, []);

  return (
    <Form.Item
      name="defaultValue"
      label={t("Set default value")}
      rules={[
        {
          validator: () => {
            return invalid.current ? Promise.reject() : Promise.resolve();
          },
        },
      ]}>
      <GeometryEditorV2
        title={t("Set default value")}
        multiple={multiple}
        onValidityChange={handleValidityChange}
      />
    </Form.Item>
  );
};

export default GeometryField;
