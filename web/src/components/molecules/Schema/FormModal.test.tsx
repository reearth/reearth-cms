import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

import type { Model } from "@reearth-cms/components/molecules/Model/types";

import FormModal from "./FormModal";

const modelA = { id: "model-a", name: "Model A", description: "", key: "model-a" } as Model;
const modelB = { id: "model-b", name: "Model B", description: "", key: "model-b" } as Model;

// The modal validates 300ms after the last change. Fake timers let the tests decide exactly when
// that delay passes. They use fireEvent because userEvent waits on timers between actions, which
// never fire while timers are faked.
const VALIDATION_DELAY = 300;
const passTime = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
const change = (input: HTMLElement, value: string) =>
  fireEvent.change(input, { target: { value } });

describe("Schema form modal", () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  });

  afterEach(() => {
    vi.useRealTimers();
  });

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
    await passTime(0);
    expect(okButton()).toBeDisabled();

    change(screen.getByLabelText("Model name"), "Model A!");
    await passTime(VALIDATION_DELAY);
    expect(okButton()).toBeEnabled();

    change(screen.getByLabelText("Model name"), modelA.name);
    expect(okButton()).toBeDisabled();

    // An invalid key must not reuse the result of the earlier valid edit.
    change(screen.getByLabelText("Model key"), "ab");
    expect(okButton()).toBeDisabled();
    await passTime(VALIDATION_DELAY);
    expect(okButton()).toBeDisabled();
  });

  test("OK is disabled again when the modal's data changes while it is open", async () => {
    const { okButton, rerender, props } = renderModal(modelA);
    await passTime(0);

    change(screen.getByLabelText("Model name"), "Model A!");
    await passTime(VALIDATION_DELAY);
    expect(okButton()).toBeEnabled();

    rerender(<FormModal {...props} data={modelB} />);
    await passTime(0);
    expect(screen.getByLabelText<HTMLInputElement>("Model name").value).toBe(modelB.name);
    expect(okButton()).toBeDisabled();

    change(screen.getByLabelText("Model key"), "ab");
    expect(okButton()).toBeDisabled();
    await passTime(VALIDATION_DELAY);
    expect(okButton()).toBeDisabled();
  });
});
