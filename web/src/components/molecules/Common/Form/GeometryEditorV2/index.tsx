import { useCallback, useEffect, useMemo, useState } from "react";

import Notification from "@reearth-cms/components/atoms/Notification";
import { useT } from "@reearth-cms/i18n";
import { GeoUtils } from "@reearth-cms/utils/geoUtils";

import { collectionToText, readFieldValue } from "./core/fieldValue";
import type { FieldValue, StoredValue } from "./core/fieldValue";
import EditorModal from "./EditorModal";
import FieldPreview from "./FieldPreview";

// The Geometry field accepts every GeoJSON geometry type.
const ALLOWED_KINDS = GeoUtils.ALL_KINDS;

type Props = {
  /** Injected by antd Form.Item: a GeoJSON geometry, or a list of them when `multiple`. */
  value?: StoredValue;
  onChange?: (value: FieldValue) => void;
  title: string;
  multiple: boolean;
  disabled?: boolean;
  onValidityChange?: (valid: boolean) => void;
};

/**
 * Unified Geometry field: one compact map in the form, one full-screen editor for drawing,
 * coordinates, search and GeoJSON.
 */
const GeometryEditorV2: React.FC<Props> = ({
  value,
  onChange,
  title,
  multiple,
  disabled = false,
  onValidityChange,
}) => {
  const t = useT();
  const [open, setOpen] = useState(false);

  const read = useMemo(
    () => readFieldValue(value, multiple, { allowedKinds: ALLOWED_KINDS }),
    [multiple, value],
  );

  useEffect(() => onValidityChange?.(read.ok), [onValidityChange, read.ok]);

  const handleCopy = useCallback(() => {
    const text = read.ok ? collectionToText(read.collection, multiple) : read.text;
    void navigator.clipboard
      ?.writeText(text)
      .then(() => Notification.success({ message: t("Value copied!!") }));
  }, [multiple, read, t]);

  return (
    <>
      <FieldPreview
        collection={read.ok ? read.collection : { type: "FeatureCollection", features: [] }}
        issues={read.ok ? [] : read.issues}
        disabled={disabled}
        onOpen={() => setOpen(true)}
        onCopy={handleCopy}
        onClear={() => onChange?.(multiple ? [] : null)}
      />
      <EditorModal
        open={open}
        title={title}
        multiple={multiple}
        readOnly={disabled}
        allowedKinds={ALLOWED_KINDS}
        value={value}
        onApply={next => onChange?.(next)}
        onClose={() => setOpen(false)}
      />
    </>
  );
};

export default GeometryEditorV2;
