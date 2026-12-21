import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";

import { getLicenseContent } from "@reearth-cms/data/license";

import ProjectCreationModal from ".";

test("Project creation modal works successfully", async () => {
  const user = userEvent.setup();

  const onClose = () => {};
  const onSubmit = () => {
    return Promise.resolve();
  };
  const onProjectAliasCheck = () => {
    return Promise.resolve(true);
  };

  render(
    <ProjectCreationModal
      open
      onClose={onClose}
      onSubmit={onSubmit}
      onProjectAliasCheck={onProjectAliasCheck}
    />,
  );

  const nameInput = screen.getByLabelText("Project name");
  const aliasInput = screen.getByLabelText("Project alias");
  const saveButton = screen.getByRole("button", { name: "OK" });

  expect(saveButton).toHaveAttribute("disabled");
  expect(nameInput).toBeValid();
  expect(aliasInput).toBeValid();

  await user.type(nameInput, "test ");
  expect(aliasInput).toHaveValue("test-");
  await expect.poll(() => saveButton).not.toHaveAttribute("disabled");

  await user.clear(aliasInput);
  await expect.poll(() => aliasInput).toBeInvalid();
  await expect.poll(() => saveButton).toHaveAttribute("disabled");

  await user.type(aliasInput, "alias");
  expect(aliasInput).toBeValid();
  await expect.poll(() => saveButton).not.toHaveAttribute("disabled");

  await user.clear(nameInput);
  await expect.poll(() => nameInput).toBeInvalid();
  await expect.poll(() => saveButton).toHaveAttribute("disabled");

  await user.type(nameInput, "a");
  expect(aliasInput).toBeValid();
  await expect.poll(() => saveButton).not.toHaveAttribute("disabled");
});

// the shell-owned modal stays mounted while the workspace (and so the alias checker) changes
test("re-checks an alias when the alias checker changes", async () => {
  const user = userEvent.setup();
  const props = { open: true, onClose: () => {}, onSubmit: () => Promise.resolve() };
  const takenInWorkspaceA = vi.fn(() => Promise.resolve(false));
  const freeInWorkspaceB = vi.fn(() => Promise.resolve(true));

  const { rerender } = render(
    <ProjectCreationModal {...props} onProjectAliasCheck={takenInWorkspaceA} />,
  );
  const aliasInput = screen.getByLabelText("Project alias");

  await user.type(aliasInput, "my-alias");
  await expect.poll(() => takenInWorkspaceA).toHaveBeenCalledWith("my-alias");
  await expect.poll(() => aliasInput).toBeInvalid();

  rerender(<ProjectCreationModal {...props} onProjectAliasCheck={freeInWorkspaceB} />);
  await user.clear(aliasInput);
  await user.type(aliasInput, "my-alias");

  await expect.poll(() => freeInWorkspaceB).toHaveBeenCalledWith("my-alias");
  await expect.poll(() => aliasInput).toBeValid();
});

test("re-checks a cached alias when the modal is reopened", async () => {
  const user = userEvent.setup();
  const props = { onClose: () => {}, onSubmit: () => Promise.resolve() };
  const aliasCheck = vi.fn().mockResolvedValueOnce(false).mockResolvedValue(true);

  const { rerender } = render(
    <ProjectCreationModal {...props} open onProjectAliasCheck={aliasCheck} />,
  );
  const aliasInput = screen.getByLabelText("Project alias");

  await user.type(aliasInput, "my-alias");
  await expect.poll(() => aliasInput).toBeInvalid();

  rerender(<ProjectCreationModal {...props} open={false} onProjectAliasCheck={aliasCheck} />);
  rerender(<ProjectCreationModal {...props} open onProjectAliasCheck={aliasCheck} />);
  await user.clear(aliasInput);
  await user.type(aliasInput, "my-alias");

  await expect.poll(() => aliasCheck).toHaveBeenCalledTimes(2);
  await expect.poll(() => aliasInput).toBeValid();
});

test("rejects a description over the limit, counted in runes", async () => {
  const user = userEvent.setup();

  render(
    <ProjectCreationModal
      open
      onClose={() => {}}
      onSubmit={() => Promise.resolve()}
      onProjectAliasCheck={() => Promise.resolve(true)}
    />,
  );
  const descriptionInput = screen.getByLabelText("About");
  const saveButton = screen.getByRole("button", { name: "OK" });

  await user.type(screen.getByLabelText("Project name"), "test project");
  // each emoji is one rune but two UTF-16 code units
  await user.click(descriptionInput);
  await user.paste("👍".repeat(500));
  await expect.poll(() => saveButton).toBeEnabled();
  expect(descriptionInput).toBeValid();

  await user.paste("a");
  await expect.poll(() => descriptionInput).toBeInvalid();
  expect(saveButton).toBeDisabled();
});

describe("Project creation modal license", () => {
  const renderModal = () => {
    const onSubmit = vi.fn(() => Promise.resolve());
    render(
      <ProjectCreationModal
        open
        onClose={() => {}}
        onSubmit={onSubmit}
        onProjectAliasCheck={() => Promise.resolve(true)}
      />,
    );
    return { onSubmit };
  };

  const fillRequiredAndGetSaveButton = async (
    user: ReturnType<typeof userEvent.setup>,
  ): Promise<HTMLElement> => {
    await user.type(screen.getByLabelText("Project name"), "test project");
    const saveButton = screen.getByRole("button", { name: "OK" });
    await expect.poll(() => saveButton).not.toHaveAttribute("disabled");
    return saveButton;
  };

  const chooseLicense = async (
    user: ReturnType<typeof userEvent.setup>,
    label: string,
  ): Promise<void> => {
    await user.click(screen.getByLabelText("Project license"));
    await user.click(await screen.findByText(label, { selector: ".ant-select-item-option *" }));
  };

  test("shows the placeholder before a license is chosen", () => {
    renderModal();

    expect(screen.getByText("Select a license")).toBeInTheDocument();
  });

  test("submits an empty license when none is chosen", async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderModal();

    await user.click(await fillRequiredAndGetSaveButton(user));

    await expect
      .poll(() => onSubmit)
      .toHaveBeenCalledWith(expect.objectContaining({ license: "" }));
  });

  test("submits an empty license when No license is chosen", async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderModal();

    const saveButton = await fillRequiredAndGetSaveButton(user);
    await chooseLicense(user, "No license");
    await user.click(saveButton);

    await expect
      .poll(() => onSubmit)
      .toHaveBeenCalledWith(expect.objectContaining({ license: "" }));
  });

  test("submits the license content when a license is chosen", async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderModal();

    const saveButton = await fillRequiredAndGetSaveButton(user);
    await chooseLicense(user, "MIT License");
    await user.click(saveButton);

    await expect
      .poll(() => onSubmit)
      .toHaveBeenCalledWith(expect.objectContaining({ license: getLicenseContent("mit") }));
  });
});
