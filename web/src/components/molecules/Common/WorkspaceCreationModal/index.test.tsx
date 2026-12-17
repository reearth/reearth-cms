import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";

import WorkspaceCreationModal from ".";

test("Workspace creation modal works successfully", async () => {
  const user = userEvent.setup();

  const onClose = () => {};
  const onSubmit = () => {
    return Promise.resolve();
  };

  render(<WorkspaceCreationModal open onClose={onClose} onSubmit={onSubmit} />);

  const input = screen.getByLabelText("Workspace Name");
  const saveButton = screen.getByRole("button", { name: "Create Workspace" });

  expect(saveButton).toHaveAttribute("disabled");
  expect(input).toBeValid();

  await user.type(input, "test");
  expect(saveButton).not.toHaveAttribute("disabled");
  await user.clear(input);
  expect(saveButton).toHaveAttribute("disabled");
  await expect.poll(() => input).toBeInvalid();
});

test("Workspace creation modal clears the form on cancel", async () => {
  const user = userEvent.setup();
  const onClose = vi.fn();

  render(<WorkspaceCreationModal open onClose={onClose} onSubmit={() => Promise.resolve()} />);

  const input = screen.getByLabelText("Workspace Name");
  const saveButton = screen.getByRole("button", { name: "Create Workspace" });

  await user.type(input, "test");
  await expect.poll(() => saveButton).not.toHaveAttribute("disabled");
  await user.click(screen.getByRole("button", { name: "Cancel" }));

  expect(onClose).toHaveBeenCalledTimes(1);
  // resetFields remounts the field, so query the input again
  expect(screen.getByLabelText("Workspace Name")).toHaveValue("");
  expect(saveButton).toHaveAttribute("disabled");
});
