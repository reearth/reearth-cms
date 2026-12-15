import { render, screen } from "@testing-library/react";
import { describe, expect, test, vi } from "vitest";

import type { Model } from "@reearth-cms/components/molecules/Model/types";
import type { Field } from "@reearth-cms/components/molecules/Schema/types";

import FieldCreationModalWithSteps from ".";

const referencedModel = {
  id: "model-b",
  name: "Model B",
  key: "model-b",
  schema: { id: "schema-b", fields: [] },
} as unknown as Model;

const twoWayReferenceField = {
  id: "ref-field",
  type: "Reference",
  title: "ref",
  key: "ref",
  description: "",
  required: false,
  unique: false,
  multiple: false,
  isTitle: false,
  typeProperty: {
    modelId: referencedModel.id,
    correspondingField: {
      id: "back-field",
      type: "Reference",
      title: "back",
      key: "back",
      description: "",
      required: false,
      unique: false,
      multiple: false,
      order: 0,
    },
  },
} as Field;

describe("Reference field modal", () => {
  const props = {
    models: [referencedModel],
    selectedType: "Reference" as const,
    isLoading: false,
    handleReferencedModelGet: vi.fn(),
    handleCorrespondingFieldKeyUnique: vi.fn(() => true),
    handleFieldKeyUnique: vi.fn(() => true),
    onClose: vi.fn(),
    onSubmit: vi.fn(() => Promise.resolve()),
    onUpdate: vi.fn(() => Promise.resolve()),
  };

  test("Reopening a two-way reference field keeps its corresponding field step", async () => {
    const { rerender } = render(
      <FieldCreationModalWithSteps {...props} selectedField={twoWayReferenceField} open />,
    );
    expect(screen.getByText("Corresponding field")).toBeInTheDocument();

    // Close the modal and let its afterClose reset run.
    rerender(
      <FieldCreationModalWithSteps {...props} selectedField={twoWayReferenceField} open={false} />,
    );
    await expect
      .poll(() => document.querySelector(".ant-modal-wrap")?.getAttribute("style") ?? "")
      .toContain("display: none");

    // Reopen with the same field object.
    rerender(<FieldCreationModalWithSteps {...props} selectedField={twoWayReferenceField} open />);
    await expect.poll(() => screen.queryByText("Corresponding field")).toBeInTheDocument();
  });
});
