import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";

import { SchemaFieldType } from "@reearth-cms/components/molecules/Schema/types";
import { t } from "@reearth-cms/i18n";
import { Test } from "@reearth-cms/test/utils";

import FieldList from "./FieldList";

type Props = React.ComponentProps<typeof FieldList>;

const user = userEvent.setup();

const buildProps = (overrides: Partial<Props> = {}): Props => ({
  currentTab: "fields",
  selectedSchemaType: "model",
  hasCreateRight: true,
  addField: vi.fn(),
  ...overrides,
});

const getFieldItem = (fieldType: SchemaFieldType): HTMLElement =>
  screen.getByTestId(Test.getDataTestIdFromSchemaFieldType(fieldType));

describe("FieldList", () => {
  test("shows the New tag on Geometry", () => {
    render(<FieldList {...buildProps()} />);

    const item = within(getFieldItem(SchemaFieldType.Geometry));
    expect(item.getByText(t("New", { context: "badge" }))).toBeInTheDocument();
  });

  test.each([SchemaFieldType.Text, SchemaFieldType.Geometry])("adds %s", async fieldType => {
    const addField = vi.fn();
    render(<FieldList {...buildProps({ addField })} />);

    await user.click(getFieldItem(fieldType));

    expect(addField).toHaveBeenCalledExactlyOnceWith(fieldType);
  });

  test("does not add a field without create right", async () => {
    const addField = vi.fn();
    render(<FieldList {...buildProps({ addField, hasCreateRight: false })} />);

    await user.click(getFieldItem(SchemaFieldType.Geometry));

    expect(addField).not.toHaveBeenCalled();
  });
});
