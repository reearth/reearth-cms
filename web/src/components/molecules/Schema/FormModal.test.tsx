import { render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";

import type { Model } from "@reearth-cms/components/molecules/Model/types";

import FormModal from "./FormModal";

const modelA = { id: "model-a", name: "Model A", description: "", key: "model-a" } as Model;
const modelB = { id: "model-b", name: "Model B", description: "", key: "model-b" } as Model;

const wait = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

describe("Schema form modal", () => {
  const user = userEvent.setup();

  const renderModal = (data: Model) => {
    const props = {
      open: true,
      onClose: vi.fn(),
      onUpdate: vi.fn(() => Promise.resolve()),
      onKeyCheck: vi.fn(() => Promise.resolve(true)),
      isModel: true,
    };
    const view = render(<FormModal {...props} data={data} />);
    const okButton = () => screen.getByRole("button", { name: "OK" });
    return { ...view, props, okButton };
  };

  test("OK stays disabled for an invalid key after a valid edit is reverted", async () => {
    const { okButton } = renderModal(modelA);
    const nameInput = screen.getByLabelText("Model name");
    const keyInput = screen.getByLabelText("Model key");

    expect(okButton()).toBeDisabled();

    await user.type(nameInput, "!");
    await expect.poll(() => okButton()).toBeEnabled();

    await user.type(nameInput, "{Backspace}");
    await expect.poll(() => okButton()).toBeDisabled();

    // An invalid key must not reuse the result of the earlier valid edit.
    await user.clear(keyInput);
    await user.type(keyInput, "ab");
    expect(okButton()).toBeDisabled();
    await wait(600);
    expect(okButton()).toBeDisabled();
  });

  test("OK is disabled again when the modal's data changes while it is open", async () => {
    const { okButton, rerender, props } = renderModal(modelA);
    const nameInput = screen.getByLabelText("Model name");

    await user.type(nameInput, "!");
    await expect.poll(() => okButton()).toBeEnabled();

    rerender(<FormModal {...props} data={modelB} />);
    await expect
      .poll(() => screen.getByLabelText<HTMLInputElement>("Model name").value)
      .toBe(modelB.name);
    expect(okButton()).toBeDisabled();

    const keyInput = screen.getByLabelText("Model key");
    await user.clear(keyInput);
    await user.type(keyInput, "ab");
    expect(okButton()).toBeDisabled();
    await wait(600);
    expect(okButton()).toBeDisabled();
  });
});
